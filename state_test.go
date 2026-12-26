package izmac

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ivanizag/izmac/scrap"
	"github.com/ivanizag/izmac/storage"
)

// stateMachine is a machine and what the tests look at of its disks
type stateMachine struct {
	*Mac
	disks []storage.BlockDisk
}

// stateMac is a Plus with all there is on it: two hard disks, one of them in
// memory, two diskettes, the printer, both networks and the clipboard, running
// a program that counts in the memory
func stateMac(t *testing.T, folder string, change func(c *Configuration)) *stateMachine {
	t.Helper()
	data := make([]uint8, storage.RomSize)
	copy(data, []uint8{
		0x00, 0x60, 0x04, 0x00, 0x00, 0x00, 0x00, 0x08,
		0x52, 0x80, // ADDQ.L #1,D0
		0x60, 0xfc, // BRA back to it
	})
	file := func(name string, size int, boots bool) string {
		name = filepath.Join(folder, name)
		if _, err := os.Stat(name); err != nil {
			content := make([]uint8, size)
			if boots {
				content[0], content[1] = 'L', 'K'
			}
			if err := os.WriteFile(name, content, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return name
	}

	config := NewConfiguration()
	config.RomFile = "<test>"
	config.PramFile = filepath.Join(folder, "pram.bin")
	config.PrinterFile = filepath.Join(folder, "page")
	config.Printer = PrinterImageWriter
	config.PrinterPort = PrinterPortModem
	config.AppleTalk = AppleTalkLocal
	config.Ethernet = EthernetNAT
	config.Clipboard = true
	if change != nil {
		change(config)
	}

	hard, err := storage.NewBlockDisk(file("hard.img", 100*storage.BlockSize, false), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	memory, err := storage.NewBlockDiskData("memory", make([]uint8, 100*storage.BlockSize), nil)
	if err != nil {
		t.Fatal(err)
	}
	boot, err := storage.NewFloppyDisk(file("boot.dsk", 400*1024, true), false)
	if err != nil {
		t.Fatal(err)
	}
	documents, err := storage.NewFloppyDiskData("documents", make([]uint8, 800*1024))
	if err != nil {
		t.Fatal(err)
	}
	disks := []storage.BlockDisk{hard, memory}
	m := ensureNewMac(t, config, storage.RomFromData(data), disks,
		[]*storage.FloppyDisk{boot, documents})
	t.Cleanup(func() { m.Close() })
	return &stateMachine{m, disks}
}

func savedState(t *testing.T, m *Mac) []uint8 {
	t.Helper()
	var out bytes.Buffer
	if err := m.SaveState(&out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// stateFields is the state without the moment it was saved
func stateFields(t *testing.T, m *Mac) []uint8 {
	t.Helper()
	var out bytes.Buffer
	s := &stateWalker{w: &out}
	if s.walk(m); s.err != nil {
		t.Fatal(s.err)
	}
	return out.Bytes()
}

// scsiSend puts bytes on the SCSI bus for the disk that has it
func scsiSend(m *stateMachine, data []uint8) {
	for _, b := range data {
		m.scsi.Poke(0x580201, b)
	}
}

// scsiWrite starts a write to a block of a disk, with 200 bytes of it sent
func scsiWrite(m *stateMachine, id int, block uint8) {
	m.scsi.Poke(0x580001, 1<<id)
	m.scsi.Poke(0x580011, 0x05) // Select, with the data on the bus
	m.scsi.Poke(0x580011, 0)
	scsiSend(m, []uint8{0x0a, 0, 0, block, 1, 0})
	scsiSend(m, bytes.Repeat([]uint8{7}, 200))
}

// A machine put where another was goes on as it does
func TestAStateGoesOn(t *testing.T) {
	folder := t.TempDir()
	a := stateMac(t, folder, nil)
	a.RunFrames(5)
	a.mm.ram[100000] = 0x5a
	a.iwm.drives[driveInternal].setMotor(true)
	for _, c := range []uint8("Hello\r\n\x1bG0002\xff") {
		a.printer.Transmit(c)
	}
	scsiWrite(a, 1, 9)
	a.localTalk.offered = []uint8{1, 2, 3}
	a.RunFrames(1)

	state := savedState(t, a.Mac)
	b := stateMac(t, folder, nil)
	if _, err := b.LoadState(bytes.NewReader(state)); err != nil {
		t.Fatal(err)
	}
	if b.mm.ram[100000] != 0x5a || b.cpu.GetD(0) == 0 || b.scsi.SelectedId() != 1 {
		t.Error("the state is not there")
	}
	if !bytes.Equal(stateFields(t, a.Mac), stateFields(t, b.Mac)) {
		t.Error("the machine is not where the other was")
	}

	// The write goes to its block on both, which only is on the disk after
	for _, m := range []*stateMachine{a, b} {
		scsiSend(m, bytes.Repeat([]uint8{8}, storage.BlockSize-200))
		m.RunFrames(20)
		block, err := m.disks[1].Read(9)
		if err != nil || block[0] != 7 || block[storage.BlockSize-1] != 8 {
			t.Errorf("the write did not go on: %v %v", block[:4], err)
		}
	}
	if !bytes.Equal(stateFields(t, a.Mac), stateFields(t, b.Mac)) {
		t.Error("the machine does not go on as the other")
	}
	if image := b.GetDiskette(DriveInternal).Image; image != filepath.Join(folder, "boot.dsk") {
		t.Errorf("the frontend is told of %q in the drive", image)
	}
}

func TestAStateIsRefused(t *testing.T) {
	folder := t.TempDir()
	a := stateMac(t, folder, nil)
	a.RunFrames(2)
	state := savedState(t, a.Mac)

	refused := func(what string, m *stateMachine, state []uint8, want error) {
		t.Helper()
		if _, err := m.LoadState(bytes.NewReader(state)); !errors.Is(err, want) {
			t.Errorf("%v: %v", what, err)
		}
	}
	refused("another memory", stateMac(t, folder, func(c *Configuration) { c.RamSizeKb = 4096 }), state, ErrStateMachine)
	refused("no printer", stateMac(t, folder, func(c *Configuration) { c.Printer = PrinterNone }), state, ErrStateMachine)
	refused("no Ethernet", stateMac(t, folder, func(c *Configuration) { c.Ethernet = "" }), state, ErrStateMachine)
	refused("cut short", stateMac(t, folder, nil), state[:len(state)/2], ErrStateDamaged)
	// In the checksum, as a bit changed in the rest may say the same
	broken := bytes.Clone(state)
	broken[len(broken)-7] ^= 0x10
	refused("a checksum that is not its own", stateMac(t, folder, nil), broken, ErrStateDamaged)
	refused("no state", stateMac(t, folder, nil), []uint8("hello"), ErrStateDamaged)

	// The clipboard and the speed can be others
	other := stateMac(t, folder, func(c *Configuration) { c.Clipboard = false; c.Speed = "full" })
	if _, err := other.LoadState(bytes.NewReader(state)); err != nil {
		t.Error(err)
	}

	// As the machine that was saved goes on and writes to its disk
	time.Sleep(20 * time.Millisecond)
	if err := a.disks[0].Write(3, make([]uint8, storage.BlockSize)); err != nil {
		t.Fatal(err)
	}
	refused("a hard disk written to", stateMac(t, folder, nil), state, ErrStateDisks)
	state = savedState(t, a.Mac)
	boot := filepath.Join(folder, "boot.dsk")
	content, _ := os.ReadFile(boot)
	content[5000] = 1
	os.WriteFile(boot, content, 0o600)
	refused("a diskette written to", stateMac(t, folder, nil), state, ErrStateDisks)
	os.Remove(boot)
	b := stateMac(t, folder, nil)
	os.Remove(boot)
	refused("a diskette missing", b, state, ErrStateDisks)
}

// The diskettes are the ones that were in the drives, and not the first ones
func TestAStateHasItsDiskettes(t *testing.T) {
	folder := t.TempDir()
	other := filepath.Join(folder, "other.dsk")
	if err := os.WriteFile(other, make([]uint8, 800*1024), 0o600); err != nil {
		t.Fatal(err)
	}
	a := stateMac(t, folder, nil)
	a.RunFrames(1)
	if a.heldDiskettes[driveExternal] == nil {
		t.Fatal("the diskette of documents does not wait for the machine to start")
	}
	b := stateMac(t, folder, nil)
	if _, err := b.LoadState(bytes.NewReader(savedState(t, a.Mac))); err != nil {
		t.Fatal(err)
	}
	if b.heldDiskettes[driveExternal] == nil || !b.disketteHeld {
		t.Error("the diskette no longer waits for the machine to start")
	}

	if err := errors.Join(a.EjectDiskette(DriveInternal), a.InsertDiskette(DriveInternal, other)); err != nil {
		t.Fatal(err)
	}
	a.iwm.drives[driveInternal].disk.Tags()[7] = 9
	b = stateMac(t, folder, nil)
	if _, err := b.LoadState(bytes.NewReader(savedState(t, a.Mac))); err != nil {
		t.Fatal(err)
	}
	if got := b.GetDiskette(DriveInternal).Image; got != other {
		t.Errorf("the diskette is %q", got)
	}
	if tags := b.iwm.drives[driveInternal].disk.Tags(); tags[7] != 9 {
		t.Error("the tags the machine wrote are gone, and the file has no place for them")
	}
	a.EjectDiskette(DriveInternal)
	b = stateMac(t, folder, nil)
	if _, err := b.LoadState(bytes.NewReader(savedState(t, a.Mac))); err != nil {
		t.Fatal(err)
	}
	if got := b.GetDiskette(DriveInternal).Image; got != "" {
		t.Errorf("the drive has %q, and was empty", got)
	}
}

// A paste going through the machine ends before it is saved, since its
// registers are put aside meanwhile
func TestAPasteEndsBeforeTheState(t *testing.T) {
	m := newTestMac(t)
	m.clipboard = newClipboard()
	m.RunFrames(1)
	injection, err := scrap.NewInjection("hello")
	if err != nil {
		t.Fatal(err)
	}
	var saved bytes.Buffer
	if err := m.cpu.Save(&saved); err != nil {
		t.Fatal(err)
	}
	c := m.clipboard
	c.pending, c.saved, c.running, m.pastePending = injection, saved.Bytes(), true, true
	m.mm.setOverlay(false)
	c.pending.Plant(m.mm, 0x8000)
	m.cpu.SetPC(c.pending.ReturnPC())
	savedState(t, m)
	if c.running || m.pastePending {
		t.Error("the paste is still there")
	}
}

// The time stopped is counted, by the clock and by the System, which has read
// it only as it started
func TestTheClockIsAdvanced(t *testing.T) {
	m := newTestMac(t)
	m.RunFrames(1)
	m.mm.setOverlay(false)
	for address, value := range map[uint32]uint32{romBaseGlobal: romBase, viaGlobal: globalVIA,
		sccRdGlobal: globalSCCRd, sccWrGlobal: globalSCCWr, iwmGlobal: globalIWM, lowTime: 1000} {
		m.mm.pokeLong(address, value)
	}
	before := m.machineTime()
	m.AdvanceClock(90*time.Second + 300*time.Millisecond)
	if got := m.mm.peekLong(lowTime); got != 1090 {
		t.Errorf("the System is at %v", got)
	}
	if got := m.machineTime().Sub(before); got < 90*time.Second {
		t.Errorf("the machine has gone %v", got)
	}
	m.AdvanceClock(-time.Hour)
	if got := m.mm.peekLong(lowTime); got != 1090 {
		t.Errorf("the System has gone back to %v", got)
	}
}

// A frontend saves the machine while Run has it, and another Run goes on from
// there without starting it over
func TestRunGoesOnFromAState(t *testing.T) {
	folder := t.TempDir()
	filename := filepath.Join(folder, "state.bin")
	run := func(m *stateMachine) chan struct{} {
		done := make(chan struct{})
		go func() { m.Run(); close(done) }()
		return done
	}
	a := stateMac(t, folder, nil)
	done := run(a)
	time.Sleep(50 * time.Millisecond)
	a.SendCommand(CommandPause)
	if err := a.SyncState(filename); err != nil {
		t.Fatal(err)
	}
	a.SyncClock(time.Hour)
	a.SendCommand(CommandKill)
	<-done

	b := stateMac(t, folder, nil)
	if err := b.LoadStateFile(filename); err != nil {
		t.Fatal(err)
	}
	counted := b.cpu.GetD(0)
	done = run(b)
	time.Sleep(30 * time.Millisecond)
	b.SendCommand(CommandKill)
	<-done
	if counted == 0 || b.cpu.GetD(0) <= counted {
		t.Errorf("it counted to %v, and then to %v", counted, b.cpu.GetD(0))
	}
	if left, _ := filepath.Glob(filename + ".*"); len(left) != 0 {
		t.Errorf("it left %v", left)
	}
}

// What a frontend lights the disks by
func TestTheDisksAreSeenInUse(t *testing.T) {
	m := stateMac(t, t.TempDir(), nil)
	m.RunFrames(2)
	if m.DisketteAccesses() != 0 || m.HardDiskAccesses() != 0 {
		t.Error("the disks are in use from the start")
	}
	scsiWrite(m, 0, 1)
	if m.HardDiskAccesses() == 0 {
		t.Error("a write to a hard disk is not seen")
	}
	drive := m.iwm.drives[driveInternal]
	drive.setMotor(true)
	m.RunFrames(1)
	if m.DisketteAccesses() != 0 {
		t.Error("a diskette that only turns is taken for one in use")
	}
	drive.readByte()
	if m.DisketteAccesses() != 1 {
		t.Error("a byte off a diskette is not seen")
	}
}

// One put aside ends without the page it was printing, which comes out of the
// one that goes on
func TestAMachineIsPutAside(t *testing.T) {
	folder := t.TempDir()
	filename := filepath.Join(folder, "state.bin")
	pages := func() int {
		found, _ := filepath.Glob(filepath.Join(folder, "page_*"))
		return len(found)
	}
	a := stateMac(t, folder, nil)
	for _, c := range []uint8("Hello") {
		a.printer.Transmit(c)
	}
	done := make(chan struct{})
	go func() { a.Run(); close(done) }()
	if err := a.PutAside(filepath.Join(folder, "nowhere", "state.bin")); err == nil {
		t.Error("it was put nowhere")
	}
	if err := a.PutAside(filename); err != nil {
		t.Fatal(err)
	}
	<-done
	if pages() != 0 {
		t.Error("the page came out")
	}

	b := stateMac(t, folder, nil)
	if err := b.LoadStateFile(filename); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if pages() != 1 {
		t.Errorf("%v pages came out, wanted 1", pages())
	}
}
