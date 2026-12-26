package izmac

import (
	"fmt"
	"math"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ivanizag/iz68000"
	"github.com/ivanizag/izmac/appletalk"
	"github.com/ivanizag/izmac/component"
	"github.com/ivanizag/izmac/localtalk"
	"github.com/ivanizag/izmac/scsi"
	"github.com/ivanizag/izmac/storage"
)

// Mac represents all the components and state of the emulated machine
type Mac struct {
	Name string

	config       *Configuration
	cpu          *iz68000.State
	mm           *memoryManager
	rom          *storage.Rom
	video        *video
	via          *via
	rtc          *component.AppleRTC
	keyboard     *keyboard
	mouse        *mouse
	mousePointer *mousePointer
	scc          *component.SCC8530
	sound        *sound
	scsi         *scsi.Bus
	iwm          *iwm

	// diskSpeed is the motor of the 400K drive, nil with the 800K one
	diskSpeed *diskSpeed

	// clipboard is nil when the machine keeps its clipboard to itself
	clipboard *clipboard

	// printer is nil when there is nothing on either serial port
	printer *printer

	// ethernet is the network the EN/SC is on, nil without one
	ethernet ethernetNetwork

	// localTalk is the printer port joined to a LocalTalk network, nil
	// with AppleTalk off, and udp the transport to the LocalTalk of the
	// local network when that is the network
	localTalk *localTalkPort
	udp       *localtalk.UDP

	// fileServer is the AppleShare server of the shared folder, nil when
	// no folder is shared
	fileServer *appletalk.Listener

	commandChannel chan command

	cycles uint64

	// startTime is the time the machine started at, and cyclesBefore the
	// cycles run before the last reset: the machine's own time, which the
	// file server goes by, is the one from the other plus the cycles run
	startTime    time.Time
	cyclesBefore uint64
	settledFrame uint64

	// lineCycles counts towards the next scan line, the tick the whole
	// machine runs on
	lineCycles   uint64
	secondCycles uint64
	line         int
	frames       uint64

	/*
		cycleDurationNs is how long a cycle lasts, or zero to run as fast
		as the host can. It is kept as the bits of a float so that it can
		be changed by the emulation goroutine, which the speed toggle
		does, while a frontend reads it to put the speed on the window.
	*/
	cycleDurationNs atomic.Uint64

	// currentFreqMHz is what the emulation is reaching, written by the run
	// loop and read by a frontend putting it on the window, so it is kept
	// where both can reach it safely
	currentFreqMHz atomic.Uint64

	/*
		realTimeUntilNs is the wall clock, as Unix nanoseconds, that a click
		is holding the machine down to its own speed until, or zero when
		nothing is. A frontend sets it from its own goroutine and the run
		loop clears it once it has run out, which leaves the loop with a
		single atomic to read while the machine is running free.
	*/
	realTimeUntilNs atomic.Int64

	paused  atomic.Bool
	started bool

	// goesOn tells Run not to start the machine over, since LoadState has put
	// it where another was
	goesOn bool

	// readyToSwitchOff is set while the machine has been shut down and
	// waits for the power to go, for a frontend to read. See switchOff.go.
	readyToSwitchOff atomic.Bool

	// pastePending guards the clipboard hook in the instruction loop, which
	// has nothing to do until there is a paste waiting to be delivered
	pastePending bool

	// heldDiskettes are the diskettes named at startup that do not start
	// the machine, waiting to go in their drives once it has started, and
	// disketteHeld guards the hook in the instruction loop that puts them
	// there. See insertHeldDiskettes.
	heldDiskettes [driveCount]*storage.FloppyDisk
	disketteHeld  bool

	// stepHook is looked at by RunFrames before each instruction, see
	// SetStepHook
	stepHook func(pc uint32) bool

	cpuTrace     bool
	toolboxTrace bool
	sadMacTrace  bool
	halt         *haltDetector
}

/*
scsiFirstDiskId is where the first disk sits on the bus and the rest follow
it upwards. The Macintosh keeps the id 7 for itself and 0 is the usual place
for the internal disk, so the disks given on the command line take 0, 1, 2
and so on up to 6.
*/
const scsiFirstDiskId = 0

const (
	// haltWindow is the span of addresses the loop the ROM ends on covers,
	// and haltCycles how long it has to run with nothing changing before
	// it is called a halt. Ten frames is far longer than any wait for an
	// interrupt and no time at all next to a loop that never ends.
	haltWindow = 0x40
	haltCycles = 10 * cyclesPerLine * linesPerFrame
)

// NewMac builds an emulated Macintosh Plus from a configuration. The default
// ROM is downloaded if it is the one wanted and it is not on the working
// directory, and so is a diskette to boot if nothing was named to boot from.
func NewMac(config *Configuration) (*Mac, error) {
	err := ensureRom(config, os.Stdout)
	if err != nil {
		return nil, err
	}

	err = config.ensureStartupDiskette(os.Stdout)
	if err != nil {
		return nil, err
	}

	r, err := storage.LoadRom(config.RomFile)
	if err != nil {
		return nil, err
	}
	if err := config.machineModel().checkRom(r); err != nil {
		return nil, err
	}

	// A SCSI driver that was named is read once and given to every bare
	// volume on the bus, which otherwise take izmac's own
	scsiDriver, err := config.scsiDriver()
	if err != nil {
		return nil, err
	}

	disks := make([]storage.BlockDisk, 0, len(config.DiskFiles))
	for _, filename := range config.DiskFiles {
		disk, err := config.openDisk(filename, scsiDriver)
		if err != nil {
			return nil, err
		}
		disks = append(disks, disk)
	}

	// The diskettes go in the drives in the order they were named, the
	// internal one first
	diskettes := make([]*storage.FloppyDisk, 0, len(config.Diskettes))
	for _, filename := range config.Diskettes {
		diskette, err := config.openDiskette(filename)
		if err != nil {
			return nil, err
		}
		diskettes = append(diskettes, diskette)
	}

	return newMac(config, r, disks, diskettes)
}

// newMac assembles the machine around an already loaded ROM. The tests use
// it to run code that no real ROM would contain.
func newMac(config *Configuration, r *storage.Rom, disks []storage.BlockDisk,
	diskettes []*storage.FloppyDisk) (*Mac, error) {
	model := config.machineModel()
	mm := newMemoryManager(config.ramSizeKb(), r.Data(), config.hasTracer("floppy"))
	mm.setModel(model)
	start := config.StartTime
	if start.IsZero() {
		start = time.Now()
	}

	v := newVideo(mm)
	c := component.NewAppleRTC(config.PramFile, config.WallClock, start)
	c.SetAppleTalk(config.AppleTalk != "")
	k := newKeyboard()
	k.model = model.keyboardModel
	if model.keyboardModel == keyboardM0110 {
		k.hold = 0 // see keyboard.go
	}
	mo := newMouse()
	so := newSound(mm)

	for i, d := range disks {
		mm.scsi.Attach(scsi.NewDisk(uint8(scsiFirstDiskId+i), d, config.hasTracer("scsi")))
	}

	m := &Mac{
		Name:           model.Name,
		config:         config,
		rom:            r,
		mm:             mm,
		video:          v,
		rtc:            c,
		startTime:      start,
		keyboard:       k,
		mouse:          mo,
		mousePointer:   newMousePointer(config.absoluteMouse),
		sound:          so,
		scsi:           mm.scsi,
		scc:            mm.scc,
		iwm:            mm.iwm,
		via:            newVia(mm, v, mm.iwm, c, k, mo, so),
		commandChannel: make(chan command, commandChannelSize),
		cpuTrace:       config.hasTracer("cpu"),
		toolboxTrace:   config.hasTracer("toolbox"),
		sadMacTrace:    config.hasTracer("sadmac"),
		halt:           newHaltDetector(haltWindow, haltCycles),
	}

	if model.drive400K {
		m.diskSpeed = newDiskSpeed()
	}

	m.setCycleDuration(config.cycleDurationNs)
	mm.via = m.via

	if config.Clipboard {
		m.clipboard = newClipboard()
	}

	p, err := newPrinter(config)
	if err != nil {
		return nil, err
	}
	if p != nil {
		m.printer = p
		mm.scc.AttachSink(p.channel, p)
	}

	if config.AppleTalk != "" {
		m.localTalk = newLocalTalkPort(mm.scc)

		network := config.LocalTalkNetwork
		if network == nil {
			network = localtalk.NewNetwork()
		}
		m.udp, err = m.localTalk.joinNetwork(network, config.AppleTalk)
		if err != nil {
			return nil, err
		}

		if config.Share != "" {
			m.fileServer = shareFolder(network, config.Share, config.ShareName, start)
		}
	}

	if config.Ethernet != "" {
		if err := m.attachEthernet(config); err != nil {
			return nil, err
		}
	}

	m.cpu = iz68000.NewM68000(mm)
	m.cpu.SetTrace(m.cpuTrace)

	for i, diskette := range diskettes {
		if i >= driveCount {
			return nil, fmt.Errorf("the machine has %v diskette drives, %v were given",
				driveCount, len(diskettes))
		}

		// A diskette that would only be ejected as the machine starts
		// waits for it to have started instead
		if !diskette.IsStartupDisk() {
			m.heldDiskettes[i] = diskette
			m.disketteHeld = true
			continue
		}
		if err := mm.iwm.drives[i].insert(diskette); err != nil {
			return nil, err
		}
	}

	return m, nil
}

/*
The event traps, which an application calls to ask for what the user did next.
The first one called is the machine having started, with the Finder running.
*/
const (
	trapGetNextEvent  = 0xa970
	trapWaitNextEvent = 0xa860

	// trapAutoPop is the bit 10 of a toolbox trap, which returns to the
	// caller of the caller
	trapAutoPop = 0x0400
)

/*
insertHeldDiskettes puts the diskettes named at startup that do not start the
machine in their drives, once it has started.

The ROM looks in the drives first when the machine starts, and ejects a
diskette with no boot blocks to go on to the next place to start from: a
diskette of documents or applications, and every volume izmac makes for loose
files. That is what the real machine did with one left in the drive, and it
is no use to anybody who named one on the command line to have it on the
desktop. So such a diskette is not put in the drive at the start but once an
application asks for its first event, which is the Finder running: it goes in
then as though it had been put in by hand, and the Finder mounts it.

This looks at every instruction, which costs, and only does while a diskette
is waiting, which is the few seconds the machine takes to start. With nothing
to start from at all the machine shows the flashing question mark and the
diskettes stay out, as they would have been ejected.
*/
func (m *Mac) insertHeldDiskettes(pc uint32) {
	// The software of 1984 calls its traps with the auto-pop bit set,
	// $ad70 for GetNextEvent, which is the same trap
	opcode := uint16(m.mm.Peek(pc))<<8 | uint16(m.mm.Peek(pc+1))
	opcode &^= trapAutoPop
	if opcode != trapGetNextEvent && opcode != trapWaitNextEvent {
		return
	}

	for i, diskette := range m.heldDiskettes {
		if diskette == nil {
			continue
		}
		if err := m.iwm.drives[i].insert(diskette); err != nil {
			fmt.Printf("Floppy: %v\n", err)
		}
		m.heldDiskettes[i] = nil
	}
	m.disketteHeld = false
}

// DiskDescription names an attached disk for a frontend to report
type DiskDescription struct {
	Id     int
	Name   string
	Blocks uint32
}

// GetDisks describes the disks on the bus
func (m *Mac) GetDisks() []DiskDescription {
	attached := m.scsi.Attached()

	described := make([]DiskDescription, 0, len(attached))
	for _, a := range attached {
		described = append(described, DiskDescription{
			Id:     a.Id,
			Name:   a.Name,
			Blocks: a.Blocks,
		})
	}
	return described
}

// DisketteDescription is what is in a diskette drive, for a frontend to
// report and to build its menu from
type DisketteDescription struct {
	// Drive is DriveInternal or DriveExternal
	Drive int
	// Name is how the drive is known, "internal" or "external"
	Name string
	// Image is the diskette in it, empty when the drive is
	Image string
	// ReadOnly tells whether the diskette is locked
	ReadOnly bool
}

// The diskette drives of the machine, the one inside and the one on the port
// at the back
const (
	DriveInternal = driveInternal
	DriveExternal = driveExternal

	// DriveCount is how many of them there are
	DriveCount = driveCount
)

/*
GetDiskettes describes both drives, empty or not. It is safe to call from a
frontend while the machine runs: what it reports is published by the
emulation as it changes rather than being read out from under it.
*/
func (m *Mac) GetDiskettes() []DisketteDescription {
	described := make([]DisketteDescription, 0, driveCount)

	for drive := range m.iwm.drives {
		described = append(described, m.GetDiskette(drive))
	}

	return described
}

// GetDiskette describes one drive, which is what a menu line asks about as it
// is drawn. It is safe to call while the machine runs, as GetDiskettes is.
func (m *Mac) GetDiskette(drive int) DisketteDescription {
	if drive < 0 || drive >= driveCount {
		return DisketteDescription{Drive: drive}
	}

	d := m.iwm.drives[drive]
	image, readOnly := d.mounted()

	return DisketteDescription{
		Drive:    drive,
		Name:     d.name,
		Image:    image,
		ReadOnly: readOnly,
	}
}

/*
InsertDiskette puts an image in one of the drives. It is how the machine is
set up before it runs; once it is running a frontend goes through
SendInsertDiskette instead, so that the drive is not changed under the
emulation.

The image can be in an archive, as on the command line. An archive holding
several diskettes puts the first in the drive and says which were left out.
*/
func (m *Mac) InsertDiskette(drive int, filename string) error {
	if drive < 0 || drive >= driveCount {
		return fmt.Errorf("the machine has no diskette drive %v", drive)
	}

	images, err := m.config.prepare(filename)
	if err != nil {
		return err
	}

	chosen := -1
	for i, image := range images {
		if image.kind == storage.KindFloppy {
			chosen = i
			break
		}
	}
	if chosen < 0 {
		return fmt.Errorf("%v holds no diskette. A hard disk goes on the "+
			"SCSI bus, which is set up when the machine starts: name it "+
			"on the command line", filename)
	}

	// The configuration is left as it was: the image goes in the drive
	// and nowhere else, and is gone when the drive lets go of it
	m.config.report(images[chosen])
	for i, image := range images {
		if i != chosen && image.kind == storage.KindFloppy {
			m.config.leftOut(image, "only one goes in a drive at a time")
		}
	}

	disk, err := images[chosen].openDiskette()
	if err != nil {
		return err
	}

	return m.iwm.drives[drive].insert(disk)
}

/*
DisketteAccesses counts the bytes read and written by the diskette drives, and
HardDiskAccesses the commands on the blocks of the hard disks and what is moved
by them. They only go up, and a frontend looking at them now and then knows by
that when to light a disk in use. They are safe to call while the machine runs.
*/
func (m *Mac) DisketteAccesses() uint64 {
	n := uint64(0)
	for _, drive := range m.iwm.drives {
		n += drive.accesses.Load()
	}
	return n
}

// HardDiskAccesses is as DisketteAccesses, of the hard disks
func (m *Mac) HardDiskAccesses() uint64 {
	return m.scsi.DiskAccesses()
}

// EjectDiskette takes the diskette out of a drive, writing back anything the
// machine had left on it
func (m *Mac) EjectDiskette(drive int) error {
	if drive < 0 || drive >= driveCount {
		return fmt.Errorf("the machine has no diskette drive %v", drive)
	}

	return m.iwm.drives[drive].eject()
}

/*
FlushDiskettes writes back whatever the machine has changed and not yet been
asked to store, which happens when it is closed down with a disk still in a
drive. The emulation does it by itself as a motor stops, so this is the
unusual path rather than the usual one.
*/
func (m *Mac) FlushDiskettes() error {
	return m.iwm.flush()
}

/*
softwareReset restarts the machine when the RESET instruction asserts the reset
line, which is how the Finder of the first Systems restarts it, and how Shut
Down ends on them.

The Finder of System 2.0 has no Shut Down Manager to call. Its Shut Down puts
the disks away, ejects the diskettes from both drives and executes RESET, and
on a real Macintosh Plus that is the end of it: the machine starts again, finds
no disk, and waits for one with the flashing question mark. That code was read
off the Finder of the MacPaint diskette, in memory after it had run. The
machine waiting for a disk is not taken for it switched off: the window stays
up, for a disk to be put in or for it to be closed by hand.

On a 68000 the RESET instruction only asserts the reset line, for the chips on
the board, and carries on with the next instruction; the processor itself is
not reset. That the Macintosh restarts all the same is something of the board,
and Mini vMac makes the same call in the same place: on the machines up to the
Plus, a RESET instruction resets the whole machine. Without that the Finder
carries on after its Shut Down as though nothing had happened, and the first
thing it reads is on the diskette it has just ejected. The ROM never executes
RESET itself, so a machine starting up does not come back here.

iz68000 tells the board through the ResetLine interface the memory manager
implements. That call comes from inside the instruction, and starting the
machine again resets the processor as well, so the memory manager only takes
note and the run loop calls this once the instruction has returned.
*/
func (m *Mac) softwareReset() {
	m.reset()
}

// PutKey queues a key transition for the keyboard. The code is the raw one
// the hardware sends, from KeyCodes().
// SerialReceive puts bytes on the wire into the modem port, or the printer
// port, for a program that polls the serial controller to read
func (m *Mac) SerialReceive(modem bool, data []uint8) {
	channel := component.ChannelB
	if modem {
		channel = component.ChannelA
	}
	m.scc.Receive(channel, data)
}

func (m *Mac) PutKey(code uint8, down bool) {
	m.keyboard.putKey(code, down)
}

// KeyboardFull tells whether the keyboard has no room for another key, which
// PutKey would drop: the machine has not taken the ones before yet
func (m *Mac) KeyboardFull() bool {
	return m.keyboard.full()
}

// KeyCodes returns the raw transition codes of the United States keyboard,
// keyed by a name a frontend can map its own keys to
func KeyCodes() map[string]uint8 {
	return keyCodes()
}

// HasKeypad tells whether the keyboard of the machine is the M0110A of the
// Plus, with its keypad and arrows, rather than the M0110 of the others
func (m *Mac) HasKeypad() bool {
	return m.keyboard.model == keyboardModel
}

// MoveMouse adds to the movement waiting to be reported, in pixels, positive
// to the right and down
func (m *Mac) MoveMouse(dx int, dy int) {
	m.mouse.move(dx, dy)
}

/*
SetMousePosition puts the pointer of the machine where the host has its own,
in the pixels of the 512 by 342 screen. A position off the screen is brought
back to its edge.

The mouse of the Macintosh reports movement and never a position, so this
goes around it and writes the low memory the ROM keeps the pointer in, which
mousePointer.go explains. A machine whose mouse is being pushed rather than placed
ignores what is put here, so a frontend can keep telling it where the host
points and leave the choice between the two to IsAbsoluteMouse.
*/
func (m *Mac) SetMousePosition(x int, y int) {
	m.mousePointer.put(x, y)
}

/*
IsAbsoluteMouse tells whether the pointer of the machine is put where the
host's is, rather than pushed by the movement of it. It is what a frontend
asks before deciding whether it has a pointer to capture.
*/
func (m *Mac) IsAbsoluteMouse() bool {
	return m.mousePointer.isAbsolute()
}

/*
SetMouseButton reports the state of the only button the machine has.

A click is also what puts the machine back on its own clock for a moment. The
ROM tells a double click from two single ones by the ticks between them, and a
tick comes from the vertical blanking, which is counted in emulated cycles:
running free, the fifth of a second a person leaves between two clicks is
hundreds of ticks to the machine and the second click lands long after the
window the first one opened. Slowing down around the click puts the two back
within the same distance of each other that they are on the host.
*/
func (m *Mac) SetMouseButton(pressed bool) {
	if m.mouse.setButton(pressed) {
		m.holdRealTime()
	}
}

/*
SCCRecoveryViolations tells how many times the software has reached the
serial chip less than the 2.2 microseconds after its access before that the
chip wants on the Plus and the models before it, which nothing makes it wait
for: on a real machine those accesses may go wrong (component/scc8530.go)
*/
func (m *Mac) SCCRecoveryViolations() uint64 {
	return m.scc.RecoveryViolations()
}

// GetCycles returns the cycles run since the reset
func (m *Mac) GetCycles() uint64 {
	return m.cycles
}

// GetFrames returns the frames elapsed since the reset
func (m *Mac) GetFrames() uint64 {
	return m.frames
}

// GetCurrentFreqMHz returns the speed the emulation is running at
func (m *Mac) GetCurrentFreqMHz() float64 {
	return math.Float64frombits(m.currentFreqMHz.Load())
}

// GetPC returns the program counter, to report where a run ended
func (m *Mac) GetPC() uint32 {
	return m.cpu.GetPC()
}

// WatchWrites reports on the standard output every write to a range of the
// RAM, with the instruction that made it. It is how a low memory global that
// should have been filled and was not is tracked down.
func (m *Mac) WatchWrites(from uint32, to uint32) {
	m.mm.setWatch(from, to, func(address uint32, value uint8) {
		fmt.Printf("%09d  $%06x <- $%02x  from $%06x\n",
			m.cycles, address, value, m.cpu.GetPC())
	})
}

// Disasm returns a listing of the instructions from an address, the way a
// debugger would show them
func (m *Mac) Disasm(from uint32, instructions int) string {
	var sb strings.Builder

	pc := from
	for i := 0; i < instructions; i++ {
		line, next := m.cpu.DisasmInstruction(pc)
		sb.WriteString(line)
		sb.WriteByte('\n')
		pc = next
	}

	return sb.String()
}

// DumpRegisters returns the processor registers, to report where a run ended
func (m *Mac) DumpRegisters() string {
	var sb strings.Builder

	for i := 0; i < 8; i++ {
		fmt.Fprintf(&sb, "D%v %08x  A%v %08x\n",
			i, m.cpu.GetD(i), i, m.cpu.GetA(i))
	}
	fmt.Fprintf(&sb, "PC %08x  SR %04x\n", m.cpu.GetPC(), m.cpu.GetSR())

	return sb.String()
}

// setCycleDuration and cycleDuration keep the speed where both goroutines can
// reach it safely
func (m *Mac) setCycleDuration(ns float64) {
	m.cycleDurationNs.Store(math.Float64bits(ns))
}

func (m *Mac) cycleDuration() float64 {
	return math.Float64frombits(m.cycleDurationNs.Load())
}

/*
realTimeHold is how long a click keeps the machine on its own clock. What has
to fit inside it is the gap a person leaves between the two clicks of a double
one, measured against the DoubleTime low memory global: eight ticks, an
eighth of a second, as the machine comes out of the box and about half a
second at the slowest the control panel goes. A second leaves room for the
slowest setting and is short enough that the machine is running free again
before anyone waiting on it notices.
*/
const realTimeHold = time.Second

// holdRealTime asks the run loop to pace the machine at its own clock for a
// while, whatever speed it was told to run at
func (m *Mac) holdRealTime() {
	m.realTimeUntilNs.Store(time.Now().Add(realTimeHold).UnixNano())
}

/*
pacedCycleDuration is how long a cycle has to take right now: the duration
configured, or the one of the real clock while a click is holding the machine
back.

The hold only ever slows the machine down. One asked to run below its own
clock, to watch something happen, is left where it was put.
*/
func (m *Mac) pacedCycleDuration() float64 {
	ns := m.cycleDuration()

	until := m.realTimeUntilNs.Load()
	if until == 0 {
		return ns
	}

	if time.Now().UnixNano() >= until {
		/*
			The hold has run out. Compared before it is swapped so that a
			click arriving between the load and here is not dropped along
			with it: the swap fails, and the deadline that click wrote
			stands.
		*/
		m.realTimeUntilNs.CompareAndSwap(until, 0)
		return ns
	}

	if realNs := cycleDurationOf(CPUClockMhz); ns == 0 || ns < realNs {
		return realNs
	}
	return ns
}

// clockMhz returns the clock the emulation is throttled to, or the one of
// the real machine when it is running free
func (m *Mac) clockMhz() float64 {
	ns := m.cycleDuration()
	if ns == 0 {
		return CPUClockMhz
	}
	return 1000.0 / ns
}

// IsFullSpeed tells if the emulation runs as fast as the host can go
func (m *Mac) IsFullSpeed() bool {
	return m.cycleDuration() == 0
}

// IsPaused returns true when the emulation is stopped
func (m *Mac) IsPaused() bool {
	return m.paused.Load()
}

// IsProfiling returns true when the CPU profiler is requested
func (m *Mac) IsProfiling() bool {
	return m.config.Profile
}

/*
Summary describes the machine as it was configured, one line at a time: the
ROM it came up on, what reached the SCSI bus and what could not be used. The
frontends differ in where they put it and not in what it says, so the lines
are made here and printed there.
*/
func (m *Mac) Summary() []string {
	lines := []string{m.rom.String()}
	if m.config.machineModel().Option != ModelPlus {
		lines = append(lines, fmt.Sprintf("%v, %vK of RAM", m.Name, m.config.ramSizeKb()))
	}

	// The revisions of the Plus ROM differ in their SCSI driver, which is
	// what makes one of them the one to use. The 64K ROM has no SCSI.
	if !m.rom.Version().Small && !isPreferredRom(m.rom) {
		version := m.rom.Version()
		lines = append(lines, fmt.Sprintf(
			"Warning: %v is not the revision izmac targets, %v",
			version.Nickname, version.Notes))
	}

	for _, disk := range m.GetDisks() {
		lines = append(lines, fmt.Sprintf("SCSI %v: %v, %v blocks",
			disk.Id, disk.Name, disk.Blocks))
	}

	if m.printer != nil {
		lines = append(lines, m.printer.String())
	}

	for _, diskette := range m.GetDiskettes() {
		if held := m.heldDiskettes[diskette.Drive]; held != nil {
			lines = append(lines, fmt.Sprintf("Floppy %v: %v, once the machine has started",
				diskette.Name, held.Name()))
			continue
		}
		if diskette.Image == "" {
			lines = append(lines, fmt.Sprintf("Floppy %v: empty", diskette.Name))
			continue
		}

		locked := ""
		if diskette.ReadOnly {
			locked = ", locked"
		}
		lines = append(lines, fmt.Sprintf("Floppy %v: %v%v",
			diskette.Name, diskette.Image, locked))
	}

	return lines
}
