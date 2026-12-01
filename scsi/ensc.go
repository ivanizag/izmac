package scsi

import (
	"fmt"

	"github.com/ivanizag/izmac/component"
)

/*
Ensc is the Asante EN/SC, an Ethernet adapter for the SCSI port: a DP8390
with 32Kb of buffer memory behind a target-only SCSI interface. There is no
interrupt line, so the driver polls it, and what it knows of the adapter it
learns from Asante's own driver for the Macintosh, as the Linux driver of
Nugget Linux tells it:

  - The adapter is found by a standard READ(6) of the block 0, which it
    answers with its identity and its Ethernet address in place of data.
    Where in the block each is comes from Asante's own driver, which is the
    one written against the real adapter.
  - Everything else is a single byte in the command phase and then the data,
    with no status and no message: the adapter lets go of the bus by itself.
  - $C0 | r writes the register r of the 8390 with the one byte that follows,
    and $D0 | r reads it. On the wire the register is inverted, 15 less the
    register number of the 8390.
  - $E8 streams the data port of the 8390 in, and $E0 streams it out, for as
    long as the remote DMA programmed before it has bytes left. The driver
    moves them by pseudo DMA, a byte at each request.

Frames from the network arrive on another goroutine. They are queued here and
handed to the chip when a transaction starts, which is on the goroutine of the
emulation and the moment the driver is about to look at the chip anyway.
*/
type Ensc struct {
	id   uint8
	chip *component.DP8390

	// address is the Ethernet address the identity block reports
	address [6]uint8

	phase phase

	// opcode is the command byte, and command the descriptor block of a
	// standard command being gathered
	opcode        uint8
	command       []uint8
	commandLength int

	// data is the buffer of a standard command or a register read
	data  []uint8
	index int

	// streaming says the data phase runs off the remote DMA of the chip
	// rather than off the buffer
	streaming bool

	status  uint8
	message uint8

	senseKey uint8

	incoming chan []uint8

	trace bool
}

const (
	// The single byte commands, with the register on the low nibble
	enscWriteRegister uint8 = 0xc0
	enscReadRegister  uint8 = 0xd0
	enscWriteData     uint8 = 0xe0
	enscReadData      uint8 = 0xe8

	// enscIncoming is how many frames can wait for the driver to look
	enscIncoming = 64

	// The identity block: where the Ethernet address, the vendor and the
	// model are, and how long it is
	enscIdentityLength = 512
	enscAddressOffset  = 0x100
	enscVendorOffset   = 0x150
	enscModelOffset    = 0x17f
	enscVendor         = "Asante Technologies, Inc."
	enscModel          = "ENSC-02"
)

// AsanteOui is the part of an Ethernet address that is Asante's
var AsanteOui = [3]uint8{0x00, 0x00, 0x94}

// NewEnsc returns an adapter at an id of the bus, with an Ethernet address
func NewEnsc(id uint8, address [6]uint8, trace bool) *Ensc {
	chip := component.NewDP8390()
	chip.SetByteWideMemory(true)
	e := &Ensc{
		id:       id,
		chip:     chip,
		address:  address,
		phase:    phaseBusFree,
		incoming: make(chan []uint8, enscIncoming),
		trace:    trace,
	}
	return e
}

// AttachSink puts the network on the other end of the adapter's wire. It is
// handed the frames sent, on the goroutine of the emulation.
func (e *Ensc) AttachSink(sink component.FrameSink) {
	e.chip.AttachSink(sink)
}

/*
DeliverFrame hands the adapter a frame from the network. It can be called
from any goroutine and never waits: a frame that finds the queue full is
dropped, as a busy adapter drops it.
*/
func (e *Ensc) DeliverFrame(frame []uint8) {
	select {
	case e.incoming <- frame:
	default:
	}
}

// Address is the Ethernet address of the adapter
func (e *Ensc) Address() [6]uint8 {
	return e.address
}

func (e *Ensc) targetId() uint8 {
	return e.id
}

func (e *Ensc) currentPhase() phase {
	return e.phase
}

// busReset lets go of the bus. The chip keeps its settings, which the driver
// goes on using after it has reset a bus that got stuck.
func (e *Ensc) busReset() {
	e.phase = phaseBusFree
	e.streaming = false
	e.data = nil
}

func (e *Ensc) startSelection() {
	e.receiveWaiting()

	e.phase = phaseCommand
	e.opcode = 0
	e.command = e.command[:0]
	e.commandLength = 0
	e.data = nil
	e.index = 0
	e.streaming = false
	e.status = statusGood
	e.message = 0
}

// receiveWaiting hands the chip the frames that have arrived
func (e *Ensc) receiveWaiting() {
	for {
		select {
		case frame := <-e.incoming:
			e.chip.ReceiveFrame(frame)
		default:
			return
		}
	}
}

// isSingleByte tells if an operation code is one of the adapter's own, which
// are a single byte long
func isSingleByte(opcode uint8) bool {
	return opcode >= enscWriteRegister
}

// chipRegister is the register of the 8390 a command names, which is on the
// wire inverted
func chipRegister(opcode uint8) uint8 {
	return 15 - opcode&0x0f
}

func (e *Ensc) putByte(value uint8) {
	switch e.phase {
	case phaseCommand:
		if len(e.command) == 0 && isSingleByte(value) {
			e.startSingleByte(value)
			return
		}
		e.command = append(e.command, value)
		if e.commandLength == 0 {
			e.commandLength = commandLengthOf(value)
		}
		if len(e.command) >= e.commandLength {
			e.execute()
		}

	case phaseDataOut:
		switch {
		case e.streaming:
			e.chip.WriteData(value)
			if e.chip.RemoteRemaining() == 0 {
				e.phase = phaseBusFree
			}
		case e.opcode&0xf0 == enscWriteRegister:
			e.chip.Write(chipRegister(e.opcode), value)
			e.phase = phaseBusFree
		default:
			// The data of a standard command, taken and ignored
			e.index++
			if e.index >= len(e.data) {
				e.phase = phaseStatus
			}
		}
	}
}

func (e *Ensc) getByte() uint8 {
	switch e.phase {
	case phaseDataIn:
		if e.streaming {
			value := e.chip.ReadData()
			if e.chip.RemoteRemaining() == 0 {
				e.phase = phaseBusFree
			}
			return value
		}

		var value uint8
		if e.index < len(e.data) {
			value = e.data[e.index]
			e.index++
		}
		if e.index >= len(e.data) {
			e.phase = e.afterData()
		}
		return value

	case phaseStatus:
		e.phase = phaseMessageIn
		return e.status

	case phaseMessageIn:
		e.phase = phaseBusFree
		return e.message
	}
	return 0
}

func (e *Ensc) peekByte() uint8 {
	switch e.phase {
	case phaseDataIn:
		if e.streaming {
			return 0
		}
		if e.index < len(e.data) {
			return e.data[e.index]
		}
	case phaseStatus:
		return e.status
	case phaseMessageIn:
		return e.message
	}
	return 0
}

// afterData is where a data in phase goes once the buffer has been taken:
// the status of a standard command, or nothing after a register read
func (e *Ensc) afterData() phase {
	if isSingleByte(e.opcode) {
		return phaseBusFree
	}
	return phaseStatus
}

/*
startSingleByte runs one of the adapter's own commands. A register read takes
the value as the command arrives, and a stream goes on for as long as the
remote DMA of the chip has bytes left; one with none lets go of the bus at
once.
*/
func (e *Ensc) startSingleByte(opcode uint8) {
	e.opcode = opcode

	if e.trace {
		fmt.Printf("SCSI %v: EN/SC $%02x\n", e.id, opcode)
	}

	switch {
	case opcode == enscReadData:
		e.streaming = true
		e.phase = phaseDataIn
	case opcode == enscWriteData:
		e.streaming = true
		e.phase = phaseDataOut
	case opcode&0xf0 == enscReadRegister:
		e.data = []uint8{e.chip.Read(chipRegister(opcode))}
		e.index = 0
		e.phase = phaseDataIn
		return
	case opcode&0xf0 == enscWriteRegister:
		e.phase = phaseDataOut
		return
	default:
		e.phase = phaseBusFree
		return
	}

	if e.chip.RemoteRemaining() == 0 {
		e.phase = phaseBusFree
	}
}

/*
execute runs a standard command. The identity is what a read of any block
returns, which is what Asante's drivers and the Linux one look for; the rest
is what a SCSI device has to answer for the ROM and the SCSI Manager to leave
it alone, which they do when the block 0 has no driver map on it.
*/
func (e *Ensc) execute() {
	e.opcode = e.command[0]

	if e.trace {
		fmt.Printf("SCSI %v: EN/SC %v\n", e.id, describeCommand(e.command))
	}

	switch e.opcode {
	case cmdTestUnitReady:
		e.finish(statusGood)
	case cmdRequestSense:
		e.send(e.senseData())
	case cmdInquiry:
		e.send(e.inquiryData(int(e.command[4])))
	case cmdRead6, cmdRead10:
		e.send(e.identity())
	default:
		e.senseKey = senseIllegalRequest
		e.finish(statusCheckCondition)
	}
}

func (e *Ensc) send(data []uint8) {
	e.data = data
	e.index = 0
	e.status = statusGood
	e.phase = phaseDataIn
}

func (e *Ensc) finish(status uint8) {
	e.status = status
	e.data = nil
	e.phase = phaseStatus
}

/*
identity is the block the drivers find the adapter by, laid out as Asante's
driver reads it: the Ethernet address at $100, the vendor at $150 and the
model at $17F, each compared with _CmpString and so with nothing in front of
it to say how long it is.

The driver of Nugget Linux reads the vendor as a Pascal string, its text at
$151, and looks for it anywhere in the block when it is not there, moving its
other offsets by as much. The length of the model in front of it at $17E is
for that driver, which reads the model as a Pascal string too; Asante's
compares only the text. It reads the Ethernet address a byte early as well,
from $FF, which is zero here, so that it ends up with one of its own that is
still a valid address.
*/
func (e *Ensc) identity() []uint8 {
	block := make([]uint8, enscIdentityLength)
	copy(block[enscAddressOffset:], e.address[:])
	copy(block[enscVendorOffset:], enscVendor)
	block[enscModelOffset-1] = uint8(len(enscModel))
	copy(block[enscModelOffset:], enscModel)
	return block
}

func (e *Ensc) senseData() []uint8 {
	data := make([]uint8, 18)
	data[0] = 0x70
	data[2] = e.senseKey
	data[7] = 10
	e.senseKey = senseNoSense
	return data
}

// inquiryData says it is a processor device, which is what the SCSI Manager
// and the disk drivers take as nothing of theirs
func (e *Ensc) inquiryData(allocation int) []uint8 {
	data := make([]uint8, 36)
	data[0] = 0x03 // Processor device
	data[2] = 0x01
	data[3] = 0x01
	data[4] = 31

	copy(data[8:], []uint8("ASANTE  "))
	copy(data[16:], []uint8("EN/SC           "))
	copy(data[32:], []uint8("5.2 "))

	if allocation > 0 && allocation < len(data) {
		data = data[:allocation]
	}
	return data
}
