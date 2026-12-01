package component

import "hash/crc32"

/*
DP8390 is the National Semiconductor network interface controller, the chip
of the NE2000 and of the Asante EN/SC. It sits between a wire and a buffer
memory of its own: what arrives from the wire it writes to a ring of pages in
that memory, and what is to go out it reads from there. The processor never
sees the memory directly. It reaches it through the remote DMA, a port that
reads or writes the memory a byte at a time from an address and for a count
it programs first.

Sixteen registers in three pages, picked by the bits 6 and 7 of the command
register, which every page has at 0:

	page 0, read     CR CLDA0 CLDA1 BNRY TSR NCR FIFO ISR CRDA0 CRDA1 - - RSR CNTR0 CNTR1 CNTR2
	page 0, write    CR PSTART PSTOP BNRY TPSR TBCR0 TBCR1 ISR RSAR0 RSAR1 RBCR0 RBCR1 RCR TCR DCR IMR
	page 1, both     CR PAR0-5 CURR MAR0-7
	page 2, read     CR PSTART PSTOP - TPSR - - - - - - - RCR TCR DCR IMR

The buffer memory here is the 32Kb of the EN/SC, at the addresses 0 to $7fff,
which is the pages 0 to $7f.

What is left out is everything to do with the wire as a wire: collisions,
the counters of errors, the FIFO and the interrupt line. The EN/SC has no
interrupt line, and a frame handed to the host either goes or it does not.
*/
type DP8390 struct {
	memory [dp8390MemorySize]uint8

	command uint8

	pageStart uint8
	pageStop  uint8
	boundary  uint8
	current   uint8

	transmitPage  uint8
	transmitCount uint16
	transmitState uint8

	interruptStatus uint8
	interruptMask   uint8

	// remoteAddress and remoteCount are where the remote DMA is and how
	// much is left of it, which start as the RSAR and the RBCR
	remoteAddress uint16
	remoteCount   uint16

	receiveConfig  uint8
	receiveStatus  uint8
	transmitConfig uint8
	dataConfig     uint8

	station   [6]uint8
	multicast [8]uint8

	// fifo is what is left in the FIFO after a frame went round in one of
	// the loopback modes, which the FIFO register reads back a byte at a
	// time, and fifoNext is the next one it gives
	fifo     [dp8390FifoSize]uint8
	fifoNext int

	// byteWideMemory is a board whose buffer memory is eight bits wide,
	// see SetByteWideMemory
	byteWideMemory bool

	// sink is the wire, or nil for none, where a frame sent goes
	sink FrameSink
}

/*
FrameSink is what is on the other end of the wire. It is handed every frame
the chip sends, without the checksum, and the frame is its own to keep.
*/
type FrameSink interface {
	SendFrame(frame []uint8)
}

const (
	dp8390MemorySize = 32 * 1024
	dp8390PageSize   = 256

	// The registers, by page
	dp8390CR     = 0x00
	dp8390PSTART = 0x01
	dp8390PSTOP  = 0x02
	dp8390BNRY   = 0x03
	dp8390TPSR   = 0x04
	dp8390TSR    = 0x04
	dp8390TBCR0  = 0x05
	dp8390TBCR1  = 0x06
	dp8390FIFO   = 0x06
	dp8390ISR    = 0x07
	dp8390RSAR0  = 0x08
	dp8390CRDA0  = 0x08
	dp8390RSAR1  = 0x09
	dp8390CRDA1  = 0x09
	dp8390RBCR0  = 0x0a
	dp8390RBCR1  = 0x0b
	dp8390RCR    = 0x0c
	dp8390RSR    = 0x0c
	dp8390TCR    = 0x0d
	dp8390DCR    = 0x0e
	dp8390IMR    = 0x0f
	dp8390PAR0   = 0x01
	dp8390CURR   = 0x07
	dp8390MAR0   = 0x08

	// The command register
	dp8390Stop           uint8 = 1 << 0
	dp8390Start          uint8 = 1 << 1
	dp8390TransmitPacket uint8 = 1 << 2
	dp8390RemoteDmaMask  uint8 = 7 << 3
	dp8390RemoteRead     uint8 = 1 << 3
	dp8390RemoteWrite    uint8 = 2 << 3
	dp8390RemoteAbort    uint8 = 4 << 3
	dp8390PageShift            = 6
	dp8390PageMask       uint8 = 3 << 6

	// The interrupt status register
	dp8390PacketReceived    uint8 = 1 << 0
	dp8390PacketTransmitted uint8 = 1 << 1
	dp8390Overwrite         uint8 = 1 << 4
	dp8390RemoteDmaComplete uint8 = 1 << 6
	dp8390Reset             uint8 = 1 << 7

	// The receive configuration register
	dp8390AcceptRunts      uint8 = 1 << 1
	dp8390AcceptBroadcast  uint8 = 1 << 2
	dp8390AcceptMulticast  uint8 = 1 << 3
	dp8390Promiscuous      uint8 = 1 << 4
	dp8390ReceiveMonitor   uint8 = 1 << 5
	dp8390LoopbackMask     uint8 = 3 << 1
	dp8390ReceivedIntact   uint8 = 1 << 0
	dp8390ReceivedGroup    uint8 = 1 << 5
	dp8390TransmittedClean uint8 = 1 << 0

	// minimumFrame is the shortest frame on an Ethernet, without the
	// checksum, and checksumLength the four bytes of it the chip keeps
	// dp8390FifoSize is how deep the FIFO is
	dp8390FifoSize = 8

	// The data configuration register: a word wide data path, and the
	// transmit configuration's CRC inhibit
	dp8390WordWide uint8 = 1 << 0
	dp8390NoCRC    uint8 = 1 << 0

	minimumFrame   = 60
	checksumLength = 4
	headerLength   = 4
)

/*
NewDP8390 returns a chip as it powers up: stopped, which says it has reset on
its interrupt status.
*/
func NewDP8390() *DP8390 {
	d := &DP8390{}
	d.Reset()
	return d
}

/*
SetByteWideMemory says the buffer memory of the board is eight bits wide, as
the EN/SC's is. The chip still runs a word wide data path if it is told to,
and then each word it moves is a byte of the memory and a byte of nothing:
a frame sent in word mode is every other byte of what is in memory, half as
long as the count. Asante's driver tests the chip that way.
*/
func (d *DP8390) SetByteWideMemory(byteWide bool) {
	d.byteWideMemory = byteWide
}

// Reset is the reset line of the chip
func (d *DP8390) Reset() {
	sink := d.sink
	byteWide := d.byteWideMemory
	*d = DP8390{sink: sink, byteWideMemory: byteWide}
	d.command = dp8390Stop | dp8390RemoteAbort
	d.interruptStatus = dp8390Reset
}

// AttachSink puts something on the other end of the wire
func (d *DP8390) AttachSink(sink FrameSink) {
	d.sink = sink
}

// page is the register page the command register has picked
func (d *DP8390) page() uint8 {
	return (d.command & dp8390PageMask) >> dp8390PageShift
}

func (d *DP8390) stopped() bool {
	return d.command&dp8390Stop != 0
}

// Read returns a register of the page selected
func (d *DP8390) Read(register uint8) uint8 {
	register &= 0x0f
	if register == dp8390CR {
		return d.command
	}

	switch d.page() {
	case 0:
		return d.readPage0(register)
	case 1:
		return d.readPage1(register)
	case 2:
		return d.readPage2(register)
	}
	return 0xff
}

func (d *DP8390) readPage0(register uint8) uint8 {
	switch register {
	case dp8390BNRY:
		return d.boundary
	case dp8390TSR:
		return d.transmitState
	case dp8390FIFO:
		value := d.fifo[d.fifoNext]
		d.fifoNext = (d.fifoNext + 1) % dp8390FifoSize
		return value
	case dp8390ISR:
		return d.interruptStatus
	case dp8390CRDA0:
		return uint8(d.remoteAddress)
	case dp8390CRDA1:
		return uint8(d.remoteAddress >> 8)
	case dp8390RSR:
		return d.receiveStatus
	}
	return 0
}

func (d *DP8390) readPage1(register uint8) uint8 {
	switch {
	case register >= dp8390PAR0 && register < dp8390PAR0+6:
		return d.station[register-dp8390PAR0]
	case register == dp8390CURR:
		return d.current
	default:
		return d.multicast[register-dp8390MAR0]
	}
}

func (d *DP8390) readPage2(register uint8) uint8 {
	switch register {
	case dp8390PSTART:
		return d.pageStart
	case dp8390PSTOP:
		return d.pageStop
	case dp8390TPSR:
		return d.transmitPage
	case dp8390RCR:
		return d.receiveConfig
	case dp8390TCR:
		return d.transmitConfig
	case dp8390DCR:
		return d.dataConfig
	case dp8390IMR:
		return d.interruptMask
	}
	return 0
}

// Write sets a register of the page selected
func (d *DP8390) Write(register uint8, value uint8) {
	register &= 0x0f
	if register == dp8390CR {
		d.writeCommand(value)
		return
	}

	switch d.page() {
	case 0:
		d.writePage0(register, value)
	case 1:
		d.writePage1(register, value)
	}
	// The page 2 is for reading back, and writes to it are a test mode
}

/*
writeCommand starts and stops the chip, sends a frame and programs the remote
DMA. Stop resets the chip and says so on the interrupt status, which is how a
driver finds one: it stops it and looks.
*/
func (d *DP8390) writeCommand(value uint8) {
	d.command = value &^ dp8390TransmitPacket

	switch {
	case value&dp8390Stop != 0:
		d.interruptStatus |= dp8390Reset
	case value&dp8390Start != 0:
		d.interruptStatus &^= dp8390Reset
	}

	if value&dp8390TransmitPacket != 0 && !d.stopped() {
		d.transmit()
	}
}

func (d *DP8390) writePage0(register uint8, value uint8) {
	switch register {
	case dp8390PSTART:
		d.pageStart = value
	case dp8390PSTOP:
		d.pageStop = value
	case dp8390BNRY:
		d.boundary = value
	case dp8390TPSR:
		d.transmitPage = value
	case dp8390TBCR0:
		d.transmitCount = d.transmitCount&0xff00 | uint16(value)
	case dp8390TBCR1:
		d.transmitCount = d.transmitCount&0x00ff | uint16(value)<<8
	case dp8390ISR:
		// A one clears the bit, and the reset stays until the chip starts
		d.interruptStatus &^= value &^ dp8390Reset
	case dp8390RSAR0:
		d.remoteAddress = d.remoteAddress&0xff00 | uint16(value)
	case dp8390RSAR1:
		d.remoteAddress = d.remoteAddress&0x00ff | uint16(value)<<8
	case dp8390RBCR0:
		d.remoteCount = d.remoteCount&0xff00 | uint16(value)
	case dp8390RBCR1:
		d.remoteCount = d.remoteCount&0x00ff | uint16(value)<<8
	case dp8390RCR:
		d.receiveConfig = value
	case dp8390TCR:
		d.transmitConfig = value
	case dp8390DCR:
		d.dataConfig = value
	case dp8390IMR:
		d.interruptMask = value
	}
}

func (d *DP8390) writePage1(register uint8, value uint8) {
	switch {
	case register >= dp8390PAR0 && register < dp8390PAR0+6:
		d.station[register-dp8390PAR0] = value
	case register == dp8390CURR:
		d.current = value
	default:
		d.multicast[register-dp8390MAR0] = value
	}
}

/*
RemoteRemaining is how many bytes the remote DMA has left to move. A device
in front of the chip, such as the SCSI side of the EN/SC, streams the data
port for as long as it is not zero.
*/
func (d *DP8390) RemoteRemaining() int {
	return int(d.remoteCount)
}

// ReadData is a read of the data port: the next byte of a remote read
func (d *DP8390) ReadData() uint8 {
	if d.remoteCount == 0 {
		return 0
	}
	value := d.memory[d.remoteAddress%dp8390MemorySize]
	d.advanceRemote()
	return value
}

// WriteData is a write of the data port: the next byte of a remote write
func (d *DP8390) WriteData(value uint8) {
	if d.remoteCount == 0 {
		return
	}
	d.memory[d.remoteAddress%dp8390MemorySize] = value
	d.advanceRemote()
}

/*
advanceRemote moves the remote DMA on a byte. It wraps from the end of the
receive ring to its start, as the chip does, so that a frame that goes round
the ring reads back in one piece. The interrupt status says when the count
runs out.
*/
func (d *DP8390) advanceRemote() {
	d.remoteAddress++
	if d.pageStop != 0 && d.remoteAddress == uint16(d.pageStop)<<8 {
		d.remoteAddress = uint16(d.pageStart) << 8
	}
	d.remoteCount--
	if d.remoteCount == 0 {
		d.interruptStatus |= dp8390RemoteDmaComplete
		d.command = d.command&^dp8390RemoteDmaMask | dp8390RemoteAbort
	}
}

/*
transmit sends the frame the transmit page and count describe. In one of the
loopback modes it goes no further than the chip, and comes back into the FIFO
instead; either way it is done at once, there being no collisions to wait out.
*/
func (d *DP8390) transmit() {
	start := int(d.transmitPage) * dp8390PageSize
	length := int(d.transmitCount)
	step := 1
	if d.byteWideMemory && d.dataConfig&dp8390WordWide != 0 {
		step = 2
	}
	frame := make([]uint8, 0, length/step)
	for i := 0; i < length; i += step {
		frame = append(frame, d.memory[(start+i)%dp8390MemorySize])
	}

	if d.transmitConfig&dp8390LoopbackMask != 0 {
		d.loopBack(frame)
	} else if d.sink != nil {
		d.sink.SendFrame(frame)
	}

	d.transmitState = dp8390TransmittedClean
	d.interruptStatus |= dp8390PacketTransmitted
}

/*
loopBack leaves in the FIFO what a frame received in loopback leaves there,
which is how a driver checks the chip without a network. The datasheet has
it: the frame goes into the FIFO from its location 0, round and round, so
that the last eight bytes are left; after them the chip writes the count of
bytes received, the low byte and then the high one twice. The FIFO register
reads from the location 0 on. The count takes in the CRC the transmitter
appends unless the transmit configuration says not to.
*/
func (d *DP8390) loopBack(frame []uint8) {
	received := frame
	if d.transmitConfig&dp8390NoCRC == 0 {
		checksum := crc32.ChecksumIEEE(frame)
		received = append(append([]uint8(nil), frame...), uint8(checksum),
			uint8(checksum>>8), uint8(checksum>>16), uint8(checksum>>24))
	}

	length := len(received)
	for i, b := range received {
		d.fifo[i%dp8390FifoSize] = b
	}
	d.fifo[length%dp8390FifoSize] = uint8(length)
	d.fifo[(length+1)%dp8390FifoSize] = uint8(length >> 8)
	d.fifo[(length+2)%dp8390FifoSize] = uint8(length >> 8)
	d.fifoNext = 0
}

/*
ReceiveFrame takes a frame off the wire, without its checksum. It is written
to the ring if the chip is started, not looping back, and the frame is for it,
and dropped otherwise. A ring with no room for it says so on the interrupt
status, as an overwrite warning, and drops it too.

In the ring each frame starts on a page of its own, behind a header of four
bytes: the receive status, the page of the next frame, and the length,
checksum included, low byte first. CURR is where the next frame will go, and
BNRY is the last page the driver has finished with; the chip never writes on
that page.
*/
func (d *DP8390) ReceiveFrame(frame []uint8) {
	if d.stopped() || d.command&dp8390Start == 0 {
		return
	}
	if d.transmitConfig&dp8390LoopbackMask != 0 {
		return
	}
	if d.pageStart >= d.pageStop || d.current < d.pageStart || d.current >= d.pageStop {
		return
	}
	if !d.accepts(frame) {
		return
	}

	if len(frame) < minimumFrame {
		padded := make([]uint8, minimumFrame)
		copy(padded, frame)
		frame = padded
	}

	length := len(frame) + checksumLength
	pages := (headerLength + length + dp8390PageSize - 1) / dp8390PageSize
	ring := int(d.pageStop) - int(d.pageStart)

	free := (int(d.boundary) - int(d.current) + ring) % ring
	if pages > free {
		d.interruptStatus |= dp8390Overwrite
		return
	}

	next := int(d.current) + pages
	if next >= int(d.pageStop) {
		next -= ring
	}

	status := dp8390ReceivedIntact
	if frame[0]&1 != 0 {
		status |= dp8390ReceivedGroup
	}

	checksum := crc32.ChecksumIEEE(frame)
	body := make([]uint8, 0, headerLength+length)
	body = append(body, status, uint8(next), uint8(length), uint8(length>>8))
	body = append(body, frame...)
	body = append(body, uint8(checksum), uint8(checksum>>8),
		uint8(checksum>>16), uint8(checksum>>24))

	address := int(d.current) * dp8390PageSize
	for _, b := range body {
		d.memory[address%dp8390MemorySize] = b
		address++
		if address == int(d.pageStop)*dp8390PageSize {
			address = int(d.pageStart) * dp8390PageSize
		}
	}

	d.current = uint8(next)
	d.receiveStatus = status
	d.interruptStatus |= dp8390PacketReceived
}

/*
accepts tells if a frame is for this chip: sent to its station address, to
everyone and the broadcasts are taken, or to a group whose bit is set in the
multicast filter and the multicasts are taken. A chip in promiscuous mode
takes them all.
*/
func (d *DP8390) accepts(frame []uint8) bool {
	if len(frame) < 6 {
		return false
	}
	if d.receiveConfig&dp8390Promiscuous != 0 {
		return true
	}

	destination := frame[:6]
	if destination[0]&1 == 0 {
		for i, b := range d.station {
			if destination[i] != b {
				return false
			}
		}
		return true
	}

	broadcast := true
	for _, b := range destination {
		if b != 0xff {
			broadcast = false
		}
	}
	if broadcast {
		return d.receiveConfig&dp8390AcceptBroadcast != 0
	}

	if d.receiveConfig&dp8390AcceptMulticast == 0 {
		return false
	}

	// The filter is indexed by the top six bits of the checksum of the
	// destination address
	bit := crc32Ethernet(destination) >> 26
	return d.multicast[bit>>3]&(1<<(bit&7)) != 0
}

/*
crc32Ethernet is the checksum of the Ethernet as the chip computes it for the
multicast filter: the polynomial of the IEEE one, run most significant bit
first, without the final inversion.
*/
func crc32Ethernet(data []uint8) uint32 {
	crc := uint32(0xffffffff)
	for _, b := range data {
		for i := 0; i < 8; i++ {
			carry := (crc>>31)^uint32(b&1) != 0
			crc <<= 1
			b >>= 1
			if carry {
				crc ^= 0x04c11db7
			}
		}
	}
	return crc
}
