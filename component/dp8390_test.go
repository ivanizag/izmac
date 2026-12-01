package component

import (
	"bytes"
	"hash/crc32"
	"testing"
)

// frameLog keeps the frames the chip sends
type frameLog struct {
	frames [][]uint8
}

func (l *frameLog) SendFrame(frame []uint8) {
	l.frames = append(l.frames, frame)
}

var testStation = [6]uint8{0x00, 0x00, 0x94, 0x12, 0x34, 0x56}

/*
startedChip sets a chip up the way the Linux driver of the EN/SC does: the
transmit buffer on the pages 0 to $b, the receive ring on $c to $7f, the
station address, all the multicasts, and started out of loopback.
*/
func startedChip(t *testing.T) (*DP8390, *frameLog) {
	t.Helper()
	d := NewDP8390()
	log := &frameLog{}
	d.AttachSink(log)

	d.Write(dp8390CR, dp8390Stop|dp8390RemoteAbort)
	d.Write(dp8390DCR, 0x48)
	d.Write(dp8390RCR, dp8390AcceptBroadcast|dp8390AcceptMulticast)
	d.Write(dp8390TCR, 0x02)
	d.Write(dp8390PSTART, 0x0c)
	d.Write(dp8390PSTOP, 0x80)
	d.Write(dp8390BNRY, 0x7f)
	d.Write(dp8390ISR, 0xff)
	d.Write(dp8390CR, 1<<dp8390PageShift|dp8390Stop|dp8390RemoteAbort)
	d.Write(dp8390CURR, 0x0c)
	for i, b := range testStation {
		d.Write(dp8390PAR0+uint8(i), b)
	}
	for i := uint8(0); i < 8; i++ {
		d.Write(dp8390MAR0+i, 0xff)
	}
	d.Write(dp8390CR, dp8390Start|dp8390RemoteAbort)
	d.Write(dp8390TCR, 0x00)
	return d, log
}

// remoteWrite and remoteRead move bytes through the data port, the way a
// driver does
func remoteWrite(d *DP8390, address int, data []uint8) {
	d.Write(dp8390RBCR0, uint8(len(data)))
	d.Write(dp8390RBCR1, uint8(len(data)>>8))
	d.Write(dp8390RSAR0, uint8(address))
	d.Write(dp8390RSAR1, uint8(address>>8))
	d.Write(dp8390CR, dp8390RemoteWrite|dp8390Start)
	for _, b := range data {
		d.WriteData(b)
	}
}

func remoteRead(d *DP8390, address int, length int) []uint8 {
	d.Write(dp8390RBCR0, uint8(length))
	d.Write(dp8390RBCR1, uint8(length>>8))
	d.Write(dp8390RSAR0, uint8(address))
	d.Write(dp8390RSAR1, uint8(address>>8))
	d.Write(dp8390CR, dp8390RemoteRead|dp8390Start)
	data := make([]uint8, length)
	for i := range data {
		data[i] = d.ReadData()
	}
	return data
}

func frameTo(destination [6]uint8, length int) []uint8 {
	frame := make([]uint8, length)
	copy(frame, destination[:])
	copy(frame[6:], []uint8{0x52, 0x54, 0x00, 0x12, 0x34, 0x56})
	frame[12], frame[13] = 0x08, 0x00
	for i := 14; i < length; i++ {
		frame[i] = uint8(i)
	}
	return frame
}

// A driver finds the chip by stopping it and looking for the reset on the
// interrupt status, with the command register reading back what it wrote
func TestAStoppedChipSaysItHasReset(t *testing.T) {
	d := NewDP8390()
	d.Write(dp8390CR, dp8390Stop|dp8390RemoteAbort)

	if cr := d.Read(dp8390CR); cr&0x3f != dp8390Stop|dp8390RemoteAbort {
		t.Errorf("the command register reads $%02x", cr)
	}
	if d.Read(dp8390ISR)&dp8390Reset == 0 {
		t.Error("a stopped chip does not say it has reset")
	}

	// Writing the bit does not clear it; starting the chip does
	d.Write(dp8390ISR, 0xff)
	if d.Read(dp8390ISR)&dp8390Reset == 0 {
		t.Error("writing the interrupt status cleared the reset")
	}
	d.Write(dp8390CR, dp8390Start|dp8390RemoteAbort)
	if d.Read(dp8390ISR)&dp8390Reset != 0 {
		t.Error("starting the chip did not clear the reset")
	}
}

func TestTheStationAddressIsOnThePage1(t *testing.T) {
	d, _ := startedChip(t)

	d.Write(dp8390CR, 1<<dp8390PageShift|dp8390Start|dp8390RemoteAbort)
	for i, b := range testStation {
		if got := d.Read(dp8390PAR0 + uint8(i)); got != b {
			t.Errorf("PAR%v reads $%02x, wanted $%02x", i, got, b)
		}
	}
	if got := d.Read(dp8390CURR); got != 0x0c {
		t.Errorf("CURR reads $%02x, wanted $0c", got)
	}
}

func TestTheRemoteDmaWritesAndReadsTheMemory(t *testing.T) {
	d, _ := startedChip(t)
	data := []uint8{1, 2, 3, 4, 5, 6, 7, 8}

	remoteWrite(d, 0x0123, data)
	if d.Read(dp8390ISR)&dp8390RemoteDmaComplete == 0 {
		t.Error("the end of the remote write was not reported")
	}
	d.Write(dp8390ISR, dp8390RemoteDmaComplete)

	if got := remoteRead(d, 0x0123, len(data)); !bytes.Equal(got, data) {
		t.Errorf("read back % x, wanted % x", got, data)
	}
	if d.RemoteRemaining() != 0 {
		t.Errorf("%v bytes still to go after the whole count", d.RemoteRemaining())
	}
}

func TestAFrameIsSentFromTheTransmitPages(t *testing.T) {
	d, log := startedChip(t)
	frame := frameTo([6]uint8{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, 60)

	remoteWrite(d, 0, frame)
	d.Write(dp8390TPSR, 0)
	d.Write(dp8390TBCR0, uint8(len(frame)))
	d.Write(dp8390TBCR1, 0)
	d.Write(dp8390CR, dp8390Start|dp8390TransmitPacket|dp8390RemoteAbort)

	if len(log.frames) != 1 || !bytes.Equal(log.frames[0], frame) {
		t.Fatalf("sent %v frames, wanted the one written", len(log.frames))
	}
	if d.Read(dp8390ISR)&dp8390PacketTransmitted == 0 {
		t.Error("the end of the transmission was not reported")
	}
	if d.Read(dp8390CR)&dp8390TransmitPacket != 0 {
		t.Error("the transmit bit stayed up")
	}
}

func TestNothingGoesOutInLoopback(t *testing.T) {
	d, log := startedChip(t)
	d.Write(dp8390TCR, 0x02)

	d.Write(dp8390TBCR0, 60)
	d.Write(dp8390CR, dp8390Start|dp8390TransmitPacket|dp8390RemoteAbort)
	if len(log.frames) != 0 {
		t.Error("a frame went out in loopback")
	}
}

/*
A frame received goes in the ring behind its header: the status, the page of
the next frame and the length with the checksum, and CURR moves on to that
next page. It reads back the way the Linux driver reads it.
*/
func TestAFrameIsReceivedIntoTheRing(t *testing.T) {
	d, _ := startedChip(t)
	frame := frameTo(testStation, 100)

	d.ReceiveFrame(frame)
	if d.Read(dp8390ISR)&dp8390PacketReceived == 0 {
		t.Fatal("the frame was not reported")
	}

	header := remoteRead(d, 0x0c00, headerLength)
	length := int(header[2]) | int(header[3])<<8
	if header[0]&dp8390ReceivedIntact == 0 || header[1] != 0x0d || length != 104 {
		t.Errorf("the header is % x, wanted status 1, next $0d and 104 bytes", header)
	}
	if got := remoteRead(d, 0x0c04, len(frame)); !bytes.Equal(got, frame) {
		t.Error("the frame did not read back as it arrived")
	}

	d.Write(dp8390CR, 1<<dp8390PageShift|dp8390Start|dp8390RemoteAbort)
	if curr := d.Read(dp8390CURR); curr != 0x0d {
		t.Errorf("CURR is $%02x, wanted $0d", curr)
	}
}

// A short frame is padded to the shortest an Ethernet carries
func TestAShortFrameIsPadded(t *testing.T) {
	d, _ := startedChip(t)
	d.ReceiveFrame(frameTo(testStation, 42))

	header := remoteRead(d, 0x0c00, headerLength)
	if length := int(header[2]) | int(header[3])<<8; length != minimumFrame+checksumLength {
		t.Errorf("a short frame took %v bytes, wanted %v", length, minimumFrame+checksumLength)
	}
}

// A frame that reaches the end of the ring goes on from its start, and the
// remote DMA wraps the same way when it is read back
func TestAFrameWrapsRoundTheRing(t *testing.T) {
	d, _ := startedChip(t)
	d.Write(dp8390CR, 1<<dp8390PageShift|dp8390Start|dp8390RemoteAbort)
	d.Write(dp8390CURR, 0x7f)
	d.Write(dp8390CR, dp8390Start|dp8390RemoteAbort)
	d.Write(dp8390BNRY, 0x7e)

	frame := frameTo(testStation, 600)
	d.ReceiveFrame(frame)

	header := remoteRead(d, 0x7f00, headerLength)
	if header[1] != 0x0e {
		t.Errorf("the next frame is on $%02x, wanted $0e after the wrap", header[1])
	}
	if got := remoteRead(d, 0x7f04, len(frame)); !bytes.Equal(got, frame) {
		t.Error("the frame did not read back in one piece across the wrap")
	}
}

func TestOnlyTheFramesForTheStationAreTaken(t *testing.T) {
	d, _ := startedChip(t)
	other := [6]uint8{0x00, 0x00, 0x94, 0x99, 0x99, 0x99}

	d.ReceiveFrame(frameTo(other, 60))
	if d.Read(dp8390ISR)&dp8390PacketReceived != 0 {
		t.Error("a frame for another station was taken")
	}

	d.ReceiveFrame(frameTo([6]uint8{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, 60))
	if d.Read(dp8390ISR)&dp8390PacketReceived == 0 {
		t.Error("a broadcast was not taken")
	}
}

// A ring with no room left says so and drops the frame rather than writing
// over what the driver has not read
func TestAFullRingDropsTheFrame(t *testing.T) {
	d, _ := startedChip(t)
	d.Write(dp8390BNRY, 0x0d)

	d.ReceiveFrame(frameTo(testStation, 600))
	if d.Read(dp8390ISR)&dp8390Overwrite == 0 {
		t.Error("a frame with no room for it was not reported")
	}
	if d.Read(dp8390ISR)&dp8390PacketReceived != 0 {
		t.Error("a frame with no room for it was taken")
	}
}

func TestAStoppedChipReceivesNothing(t *testing.T) {
	d, _ := startedChip(t)
	d.Write(dp8390CR, dp8390Stop|dp8390RemoteAbort)
	d.ReceiveFrame(frameTo(testStation, 60))
	if d.Read(dp8390ISR)&dp8390PacketReceived != 0 {
		t.Error("a stopped chip took a frame")
	}
}

/*
Asante's driver tests the chip before it lets MacTCP have it: a frame of the
adapter's address pattern and its own address, every byte of it followed by
$FF, written in byte mode and sent in word mode and external loopback. The
memory of the EN/SC is eight bits wide, so in word mode the frame is every
other byte, 60 bytes, and 64 with the CRC; the FIFO register then reads the
count of bytes received first, which is what the driver looks for.
*/
func TestAsantesLoopbackTestReadsTheCountFromTheFifo(t *testing.T) {
	d, log := startedChip(t)
	d.SetByteWideMemory(true)

	pattern := []uint8{0, 1, 2, 3, 4, 5, 0x00, 0x00, 0x94, 0x49, 0x5a, 0x4d}
	for b := uint8(0x0c); b < 0x3c; b++ {
		pattern = append(pattern, b)
	}
	var memory []uint8
	for _, b := range pattern {
		memory = append(memory, b, 0xff)
	}
	remoteWrite(d, 0, memory)

	d.Write(dp8390DCR, 0x43)
	d.Write(dp8390RCR, 0x1f)
	d.Write(dp8390TCR, 0x06)
	d.Write(dp8390TPSR, 0)
	d.Write(dp8390TBCR0, uint8(len(memory)))
	d.Write(dp8390TBCR1, 0)
	d.Write(dp8390CR, dp8390Start|dp8390TransmitPacket|dp8390RemoteAbort)

	if len(log.frames) != 0 {
		t.Error("a frame in loopback reached the network")
	}
	if d.Read(dp8390ISR)&dp8390PacketTransmitted == 0 {
		t.Error("the transmission in loopback was not reported")
	}
	count := []uint8{d.Read(dp8390FIFO), d.Read(dp8390FIFO), d.Read(dp8390FIFO)}
	if !bytes.Equal(count, []uint8{0x40, 0x00, 0x00}) {
		t.Errorf("the FIFO reads % x first, wanted the count 40 00 00", count)
	}
}

/*
The FIFO after a loopback, as the datasheet draws it for a frame of 64 bytes
with its CRC: the count low, high and high again at the locations 0 to 2,
and the last byte and the four of the CRC after them.
*/
func TestTheFifoHoldsTheEndOfTheFrameAndTheCount(t *testing.T) {
	d, _ := startedChip(t)
	frame := frameTo(testStation, 60)
	remoteWrite(d, 0, frame)

	d.Write(dp8390TCR, 0x02)
	d.Write(dp8390TBCR0, uint8(len(frame)))
	d.Write(dp8390CR, dp8390Start|dp8390TransmitPacket|dp8390RemoteAbort)

	checksum := crc32.ChecksumIEEE(frame)
	wanted := []uint8{64, 0, 0, frame[59], uint8(checksum), uint8(checksum >> 8),
		uint8(checksum >> 16), uint8(checksum >> 24)}
	got := make([]uint8, 8)
	for i := range got {
		got[i] = d.Read(dp8390FIFO)
	}
	if !bytes.Equal(got, wanted) {
		t.Errorf("the FIFO reads % x, wanted % x", got, wanted)
	}
}

// A board with memory as wide as the chip's data path sends every byte in
// word mode
func TestWordModeOnWideMemorySendsEveryByte(t *testing.T) {
	d, log := startedChip(t)
	frame := frameTo([6]uint8{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, 60)
	remoteWrite(d, 0, frame)

	d.Write(dp8390DCR, 0x49)
	d.Write(dp8390TBCR0, uint8(len(frame)))
	d.Write(dp8390CR, dp8390Start|dp8390TransmitPacket|dp8390RemoteAbort)
	if len(log.frames) != 1 || !bytes.Equal(log.frames[0], frame) {
		t.Error("the frame did not go out whole")
	}
}
