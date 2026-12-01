package scsi

import (
	"bytes"
	"testing"

	"github.com/ivanizag/izmac/component"
)

/*
The tests drive the adapter through the 5380 the way the Linux driver of
Nugget Linux does, register write for register write, so that what they check
is what that driver sees.
*/

const testEnscId = 6

var testEnscAddress = [6]uint8{0x00, 0x00, 0x94, 0x49, 0x5a, 0x4d}

// The 8390 registers the tests use, by their numbers on the chip
const (
	chipCR    = 0x00
	chipPSTRT = 0x01
	chipPSTOP = 0x02
	chipBNRY  = 0x03
	chipTPSR  = 0x04
	chipTBCR0 = 0x05
	chipTBCR1 = 0x06
	chipISR   = 0x07
	chipRSAR0 = 0x08
	chipRSAR1 = 0x09
	chipRBCR0 = 0x0a
	chipRBCR1 = 0x0b
	chipRCR   = 0x0c
	chipTCR   = 0x0d
	chipCURR  = 0x07
	chipPAR0  = 0x01
)

type sentFrames struct {
	frames [][]uint8
}

func (s *sentFrames) SendFrame(frame []uint8) {
	s.frames = append(s.frames, frame)
}

func newTestEnsc(t *testing.T) (*Bus, *Ensc, *sentFrames) {
	t.Helper()
	bus := NewBus()
	e := NewEnsc(testEnscId, testEnscAddress, false)
	sent := &sentFrames{}
	e.AttachSink(sent)
	bus.Attach(e)
	return bus, e, sent
}

func rd(s *Bus, reg uint32) uint8 {
	return s.Peek(scsiAddress(reg, false, false))
}

func wr(s *Bus, reg uint32, value uint8) {
	s.Poke(scsiAddress(reg, true, false), value)
}

// requested tells if the target is asking for a byte
func requested(s *Bus) bool {
	return rd(s, regBusStatus)&busStatusReq != 0
}

func busy(s *Bus) bool {
	return rd(s, regBusStatus)&busStatusBsy != 0
}

// arbSelect is the arbitration and the selection of arb_select
func arbSelect(t *testing.T, s *Bus, id uint8) {
	t.Helper()
	wr(s, regCurrentData, 0x80)
	wr(s, regMode, 0)
	wr(s, regMode, modeArbitrate)
	if rd(s, regInitiatorCmd)&icrArbitrationInProgress == 0 {
		t.Fatal("the arbitration did not start")
	}
	wr(s, regTargetCmd, 0)
	wr(s, regInitiatorCmd, icrAssertBsy|icrAssertSel)
	wr(s, regCurrentData, 0x80|1<<id)
	wr(s, regInitiatorCmd, icrAssertBsy|icrAssertSel|icrAssertData)
	wr(s, regMode, 0)
	wr(s, regBusStatus, 0)
	wr(s, regInitiatorCmd, icrAssertSel|icrAssertData)
	if !busy(s) {
		t.Fatalf("nothing answered the selection of the id %v", id)
	}
	wr(s, regInitiatorCmd, 0)
}

// byteOut is byte_out: the byte on the data bus and the acknowledge
func byteOut(t *testing.T, s *Bus, b uint8) {
	t.Helper()
	if !requested(s) {
		t.Fatal("no request for the byte")
	}
	wr(s, regCurrentData, b)
	wr(s, regInitiatorCmd, icrAssertData)
	wr(s, regInitiatorCmd, icrAssertData|icrAssertAck)
	if requested(s) {
		t.Fatal("the request stayed up after the acknowledge")
	}
	wr(s, regInitiatorCmd, 0)
}

func busRelease(s *Bus) {
	wr(s, regInitiatorCmd, 0)
	wr(s, regMode, 0)
	wr(s, regTargetCmd, 0)
	wr(s, regCurrentData, 0)
}

// writeReg and readReg are ensc_reg, the command and one byte of data
func writeReg(t *testing.T, s *Bus, r uint8, v uint8) {
	t.Helper()
	arbSelect(t, s, testEnscId)
	wr(s, regTargetCmd, 2)
	byteOut(t, s, enscWriteRegister|(15-r))
	wr(s, regTargetCmd, 0)
	wr(s, regCurrentData, v)
	wr(s, regInitiatorCmd, icrAssertData)
	wr(s, regInitiatorCmd, icrAssertData|icrAssertAck|icrAssertBsy)
	if requested(s) {
		t.Fatal("the request stayed up after the register write")
	}
	busRelease(s)
	if busy(s) {
		t.Fatal("the adapter held the bus after a register write")
	}
}

func readReg(t *testing.T, s *Bus, r uint8) uint8 {
	t.Helper()
	arbSelect(t, s, testEnscId)
	wr(s, regTargetCmd, 2)
	byteOut(t, s, enscReadRegister|(15-r))
	wr(s, regTargetCmd, 1)
	if !requested(s) {
		t.Fatal("no request for the register value")
	}
	v := rd(s, regCurrentData)
	wr(s, regInitiatorCmd, icrAssertAck)
	wr(s, regInitiatorCmd, 0)
	busRelease(s)
	if busy(s) {
		t.Fatal("the adapter held the bus after a register read")
	}
	return v
}

// block is ensc_block: the data port streamed by pseudo DMA, a byte for each
// DMA request
func block(t *testing.T, s *Bus, data []uint8, out bool) {
	t.Helper()
	arbSelect(t, s, testEnscId)
	wr(s, regTargetCmd, 2)
	if out {
		byteOut(t, s, enscWriteData)
		wr(s, regTargetCmd, 0)
		wr(s, regMode, 2)
		wr(s, regInitiatorCmd, icrAssertData)
		wr(s, regBusAndStatus, 0)
	} else {
		byteOut(t, s, enscReadData)
		wr(s, regTargetCmd, 1)
		wr(s, regMode, 2)
		wr(s, 7, 0)
	}
	for i := range data {
		if rd(s, regBusAndStatus)&basDmaRequest == 0 {
			t.Fatalf("no DMA request for the byte %v of %v", i, len(data))
		}
		if out {
			s.Poke(scsiAddress(regCurrentData, true, true), data[i])
		} else {
			data[i] = s.Peek(scsiAddress(regCurrentData, false, true))
		}
	}
	wr(s, regMode, 0)
	wr(s, regInitiatorCmd, 0)
	if busy(s) {
		t.Fatal("the adapter held the bus after the block")
	}
	busRelease(s)
}

func readMem(t *testing.T, s *Bus, at int, n int) []uint8 {
	t.Helper()
	writeReg(t, s, chipRBCR0, uint8(n))
	writeReg(t, s, chipRBCR1, uint8(n>>8))
	writeReg(t, s, chipRSAR0, uint8(at))
	writeReg(t, s, chipRSAR1, uint8(at>>8))
	writeReg(t, s, chipCR, 0x08|0x02)
	data := make([]uint8, n)
	block(t, s, data, false)
	return data
}

func writeMem(t *testing.T, s *Bus, at int, data []uint8) {
	t.Helper()
	writeReg(t, s, chipRBCR0, uint8(len(data)))
	writeReg(t, s, chipRBCR1, uint8(len(data)>>8))
	writeReg(t, s, chipRSAR0, uint8(at))
	writeReg(t, s, chipRSAR1, uint8(at>>8))
	writeReg(t, s, chipCR, 0x10|0x02)
	block(t, s, data, true)
}

// chipInit is ensc_chip_init
func chipInit(t *testing.T, s *Bus) {
	t.Helper()
	writeReg(t, s, chipCR, 0x21)
	writeReg(t, s, 0x0e, 0x48)
	writeReg(t, s, chipRCR, 0x0c)
	writeReg(t, s, chipTCR, 0x02)
	writeReg(t, s, chipPSTRT, 0x0c)
	writeReg(t, s, chipPSTOP, 0x80)
	writeReg(t, s, chipBNRY, 0x7f)
	writeReg(t, s, chipISR, 0xff)
	writeReg(t, s, chipCR, 0x61)
	writeReg(t, s, chipCURR, 0x0c)
	for i, b := range testEnscAddress {
		writeReg(t, s, chipPAR0+uint8(i), b)
	}
	writeReg(t, s, chipCR, 0x22)
	writeReg(t, s, chipTCR, 0x00)
}

/*
The adapter is found with a standard READ(6) of the block 0, which comes back
with its identity as Asante's driver compares it with _CmpString: the vendor
at $150, the model at $17F and the Ethernet address at $100. The length of
the model in front of it is for the Linux driver, which reads it as a Pascal
string.
*/
func TestTheAdapterIsFoundByItsIdentity(t *testing.T) {
	bus, _, _ := newTestEnsc(t)

	selectTarget(bus, testEnscId)
	for _, b := range []uint8{cmdRead6, 0, 0, 0, 1, 0} {
		bus.Poke(scsiAddress(regCurrentData, true, false), b)
		bus.Poke(scsiAddress(regInitiatorCmd, true, false), icrAssertAck)
		bus.Poke(scsiAddress(regInitiatorCmd, true, false), 0)
	}
	var data []uint8
	status := uint8(0xff)
	for bus.currentPhase() != phaseBusFree {
		switch bus.currentPhase() {
		case phaseDataIn:
			data = append(data, bus.Peek(scsiAddress(regInputData, false, true)))
		case phaseStatus:
			status = bus.Peek(scsiAddress(regInputData, false, true))
		case phaseMessageIn:
			bus.Peek(scsiAddress(regInputData, false, true))
		default:
			t.Fatalf("the read went to the phase %v", bus.currentPhase())
		}
	}

	if status != statusGood || len(data) != 512 {
		t.Fatalf("the read gave the status %v and %v bytes", status, len(data))
	}
	if vendor := string(data[0x150:0x169]); vendor != "Asante Technologies, Inc." {
		t.Errorf("the vendor reads %q", vendor)
	}
	if model := string(data[0x17f:0x186]); model != "ENSC-02" || data[0x17e] != 7 {
		t.Errorf("the model reads %q after the length %v", model, data[0x17e])
	}
	if !bytes.Equal(data[0x100:0x106], testEnscAddress[:]) {
		t.Errorf("the address reads % x", data[0x100:0x106])
	}
}

// The registers go on the wire inverted, and a stopped 8390 says it has
// reset, which is how the driver knows it is talking to one
func TestTheRegistersOfThe8390AreReached(t *testing.T) {
	bus, e, _ := newTestEnsc(t)

	writeReg(t, bus, chipCR, 0x21)
	if cr := readReg(t, bus, chipCR); cr&0x3f != 0x21 {
		t.Errorf("CR reads $%02x, wanted $21", cr)
	}
	if isr := readReg(t, bus, chipISR); isr&0x80 == 0 {
		t.Errorf("ISR reads $%02x without the reset", isr)
	}

	writeReg(t, bus, chipPSTRT, 0x0c)
	e.chip.Write(chipCR, 0x80|0x21) // page 2, to read it back
	if got := e.chip.Read(chipPSTRT); got != 0x0c {
		t.Errorf("PSTART is $%02x after writing $0c", got)
	}
}

func TestTheDataPortStreamsTheMemory(t *testing.T) {
	bus, _, _ := newTestEnsc(t)
	chipInit(t, bus)

	data := make([]uint8, 300)
	for i := range data {
		data[i] = uint8(i * 7)
	}
	writeMem(t, bus, 0x0200, data)
	if got := readMem(t, bus, 0x0200, len(data)); !bytes.Equal(got, data) {
		t.Error("the memory did not read back what was written")
	}
}

// A frame is sent the way ensc_transmit sends it, and reaches the sink
func TestAFrameIsSent(t *testing.T) {
	bus, _, sent := newTestEnsc(t)
	chipInit(t, bus)

	frame := make([]uint8, 60)
	for i := range frame {
		frame[i] = uint8(i)
	}
	writeMem(t, bus, 0, frame)
	writeReg(t, bus, chipTPSR, 0)
	writeReg(t, bus, chipTBCR0, uint8(len(frame)))
	writeReg(t, bus, chipTBCR1, 0)
	writeReg(t, bus, chipCR, 0x22|0x04)

	if len(sent.frames) != 1 || !bytes.Equal(sent.frames[0], frame) {
		t.Fatalf("%v frames sent, wanted the one written", len(sent.frames))
	}
	if isr := readReg(t, bus, chipISR); isr&0x02 == 0 {
		t.Errorf("ISR reads $%02x without the transmission", isr)
	}
}

/*
A frame from the network waits until the driver next speaks to the adapter,
and is then in the ring where ensc_receive looks for it: CURR moved on, and a
header and the frame at the page it was.
*/
func TestAFrameDeliveredIsInTheRingAtTheNextTransaction(t *testing.T) {
	bus, e, _ := newTestEnsc(t)
	chipInit(t, bus)

	frame := make([]uint8, 100)
	copy(frame, testEnscAddress[:])
	for i := 6; i < len(frame); i++ {
		frame[i] = uint8(i)
	}
	e.DeliverFrame(frame)

	if isr := readReg(t, bus, chipISR); isr&0x01 == 0 {
		t.Fatalf("ISR reads $%02x without the frame", isr)
	}
	writeReg(t, bus, chipCR, 0x62)
	curr := readReg(t, bus, chipCURR)
	writeReg(t, bus, chipCR, 0x22)
	if curr != 0x0d {
		t.Errorf("CURR is $%02x, wanted $0d", curr)
	}

	header := readMem(t, bus, 0x0c00, 4)
	if length := int(header[2]) | int(header[3])<<8; header[1] != 0x0d || length != 104 {
		t.Errorf("the header reads % x", header)
	}
	if got := readMem(t, bus, 0x0c04, len(frame)); !bytes.Equal(got, frame) {
		t.Error("the frame did not read back as it was delivered")
	}
}

// Frames beyond what the queue holds are dropped rather than waited for
func TestDeliveringNeverWaits(t *testing.T) {
	_, e, _ := newTestEnsc(t)
	for i := 0; i < enscIncoming*2; i++ {
		e.DeliverFrame(make([]uint8, 60))
	}
}

// The adapter is not a disk, and is not described as one
func TestTheAdapterIsNotListedAsADisk(t *testing.T) {
	bus, _, _ := newTestEnsc(t)
	if attached := bus.Attached(); len(attached) != 0 {
		t.Errorf("the bus describes %v disks", len(attached))
	}
}

var _ component.FrameSink = (*sentFrames)(nil)
