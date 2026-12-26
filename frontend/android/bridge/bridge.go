/*
Package bridge is the machine as the Android frontend sees it.

The application is Kotlin and reaches Go through gomobile, which only takes a
few types across: strings, numbers, booleans, slices of bytes and pointers to
structs of the same. What the izmac package offers in others, images, float
samples, lists and commands, is put in those here, and nothing else is: what a
touch means and what the screen looks like are the application's.

It has nothing of Android in it, so that it is built and tested with the rest
of izmac on any host.
*/
package bridge

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/audio"
)

const (
	// SampleRate is the rate ReadSound gives the samples at
	SampleRate = 48000

	// soundQueueSamples is how much of the sound of the machine is held, a
	// quarter of a second, as in macebiten
	soundQueueSamples = 22254 / 4

	bytesPerSample = 4
)

// home is the folder given to SetUp, as it was given
var home string

/*
SetUp is called once, before anything else.

The folder is where izmac keeps what it downloads and what it remembers, the
working directory of the other frontends. The time zone is the name of the one
the telephone is in: Go does not look for it on Android and takes UTC, which
would put the clock of the machine hours out.
*/
func SetUp(folder string, timeZone string) error {
	if err := os.Chdir(folder); err != nil {
		return err
	}
	home = folder

	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		// The clock is out and everything else works
		fmt.Printf("The time zone %q is not known: %v\n", timeZone, err)
		return nil
	}
	time.Local = zone
	return nil
}

// Machine is a running Macintosh
type Machine struct {
	mac *izmac.Mac

	stream  *audio.Stream
	samples []float32

	codes map[string]uint8
	keys  []*Key

	// singleSided tells that the drives take 400K diskettes and no others
	singleSided bool

	// hardDisks are the images on the SCSI bus, which stay there until the
	// machine is stopped
	hardDisks []string

	/*
		commands guards what is sent to the run loop of the machine, which
		nobody would take once it has ended: ended says it has, and stopped
		is closed as it returns.
	*/
	commands sync.Mutex
	ended    bool
	stopped  chan struct{}

	// stateFile is where it is left as it is suspended, to go on in another
	// run of the application, and startNote why it could not go on from there
	// if there was something
	stateFile   string
	startNote   string
	suspendedAt time.Time

	disketteLight, hardDiskLight light

	// switchedOffAt is when the machine was first seen shut down
	switchedOffAt time.Time
}

// switchOffDelay is how long the alert that says the machine can be switched
// off stays up before SwitchedOff says it was, as in macebiten
const switchOffDelay = 2 * time.Second

// lightTime is how long the light of a disk stays on after it is used
const lightTime = 100 * time.Millisecond

// light is the light of the disks of a kind
type light struct {
	accesses uint64
	until    time.Time
}

// isOn is asked on every frame, with the uses there have been by then
func (l *light) isOn(accesses uint64) bool {
	now := time.Now()
	if accesses != l.accesses {
		l.accesses = accesses
		l.until = now.Add(lightTime)
	}
	return now.Before(l.until)
}

// DisketteLight tells whether a diskette is in use
func (m *Machine) DisketteLight() bool {
	return m.disketteLight.isOn(m.mac.DisketteAccesses())
}

// HardDiskLight tells whether a hard disk is in use
func (m *Machine) HardDiskLight() bool {
	return m.hardDiskLight.isOn(m.mac.HardDiskAccesses())
}

// do runs something that sends to the run loop, unless it has ended
func (m *Machine) do(send func()) {
	m.commands.Lock()
	defer m.commands.Unlock()
	if !m.ended {
		send()
	}
}

// Stop ends the machine and waits for it to have written back its diskettes
// and finished the page in the printer. There is nothing to go on from then.
func (m *Machine) Stop() {
	m.do(func() {
		m.ended = true
		m.mac.SendCommand(izmac.CommandKill)
		<-m.stopped
		m.forgetState()
	})
}

// PutAside ends the machine as it is, for another to be on: it goes on from
// there when it is started again. With an error it is still on, suspended.
func (m *Machine) PutAside() error {
	if m.stateFile == "" {
		return errors.New("there is nowhere to leave it")
	}
	var err error
	m.do(func() {
		if err = m.mac.PutAside(m.stateFile); err == nil {
			m.ended = true
			<-m.stopped
		}
	})
	return err
}

func (m *Machine) forgetState() {
	if m.stateFile != "" {
		os.Remove(m.stateFile)
	}
}

// StartNote is why it could not go on from where it was left, and started from
// the beginning, or nothing
func (m *Machine) StartNote() string {
	return m.startNote
}

/*
Suspend stops the machine where it is and writes back its diskettes and its
state, before the application leaves the screen: Android ends what is in the
background whenever it wants the memory, and says nothing. If the state can not
be written there is none, rather than one from before.
*/
func (m *Machine) Suspend() error {
	var err error
	m.do(func() {
		m.mac.SendCommand(izmac.CommandPause)
		if m.suspendedAt.IsZero() {
			m.suspendedAt = time.Now()
		}
		if m.stateFile == "" {
			err = m.mac.SyncDiskettes()
		} else if err = m.mac.SyncState(m.stateFile); err != nil {
			m.forgetState()
			err = errors.Join(err, m.mac.SyncDiskettes())
		}
	})
	return err
}

// Resume lets a machine that was suspended go on, with its clock on time
func (m *Machine) Resume() {
	m.do(func() {
		if !m.suspendedAt.IsZero() {
			m.mac.SyncClock(time.Since(m.suspendedAt))
			m.suspendedAt = time.Time{}
		}
		m.mac.SendCommand(izmac.CommandStart)
	})
}

// ToggleSpeed goes between the speed of the real machine and as fast as the
// telephone can
func (m *Machine) ToggleSpeed() {
	m.do(func() { m.mac.SendCommand(izmac.CommandToggleSpeed) })
}

// IsFullSpeed tells whether it is running as fast as the telephone can
func (m *Machine) IsFullSpeed() bool {
	return m.mac.IsFullSpeed()
}

/*
SwitchedOff tells that the machine was shut down from its own menu, and that
the alert saying so has been up for long enough to be read. It is asked on
every frame.
*/
func (m *Machine) SwitchedOff() bool {
	if !m.mac.IsReadyToSwitchOff() {
		m.switchedOffAt = time.Time{}
		return false
	}
	if m.switchedOffAt.IsZero() {
		m.switchedOffAt = time.Now()
	}
	return time.Since(m.switchedOffAt) >= switchOffDelay
}

// Width is the width of the screen
func (m *Machine) Width() int {
	return m.mac.GetImage().Bounds().Dx()
}

// Height is the height of the screen
func (m *Machine) Height() int {
	return m.mac.GetImage().Bounds().Dy()
}

// ReadScreen fills a buffer with the screen, four bytes to a pixel: red,
// green, blue and alpha
func (m *Machine) ReadScreen(pixels []byte) {
	copy(pixels, m.mac.GetImage().Pix)
}

// PushSample takes a sample from the machine. It is the izmac.AudioSink.
func (m *Machine) PushSample(sample float32) {
	m.stream.Push(sample)
}

// ReadSound fills a buffer with the sound, one channel of float32 samples in
// little endian at SampleRate
func (m *Machine) ReadSound(buffer []byte) {
	wanted := len(buffer) / bytesPerSample
	if cap(m.samples) < wanted {
		m.samples = make([]float32, wanted)
	}
	m.samples = m.samples[:wanted]
	m.stream.Read(m.samples)

	for i, sample := range m.samples {
		bits := math.Float32bits(sample)
		buffer[i*bytesPerSample] = byte(bits)
		buffer[i*bytesPerSample+1] = byte(bits >> 8)
		buffer[i*bytesPerSample+2] = byte(bits >> 16)
		buffer[i*bytesPerSample+3] = byte(bits >> 24)
	}
}

/*
IsPlaced tells whether the pointer goes where it is put, with Point, or is
pushed, with Push. It is put, until the machine turns out to be running
something with a mouse driver of its own, as Linux does.
*/
func (m *Machine) IsPlaced() bool {
	return m.mac.IsAbsoluteMouse()
}

// Point puts the pointer on a pixel of the screen
func (m *Machine) Point(x int, y int) {
	m.mac.SetMousePosition(x, y)
}

// Push moves the pointer by some pixels
func (m *Machine) Push(dx int, dy int) {
	m.mac.MoveMouse(dx, dy)
}

// Button presses the button of the mouse and lets it go
func (m *Machine) Button(pressed bool) {
	m.mac.SetMouseButton(pressed)
}

// PutKey presses or lets go of a key, by its name in izmac.KeyCodes, and
// tells whether there is such a key
func (m *Machine) PutKey(name string, down bool) bool {
	code, known := m.codes[name]
	if known {
		m.mac.PutKey(code, down)
	}
	return known
}

// Paste puts a text on the clipboard of the machine
func (m *Machine) Paste(text string) {
	m.do(func() { m.mac.PasteText(text) })
}

// TakeCopied is the text copied on the machine since it was last asked, or
// nothing
func (m *Machine) TakeCopied() string {
	text, _ := m.mac.TakeCopiedText()
	return text
}

// TakeNote is what there is to say of a paste that did not work, or nothing
func (m *Machine) TakeNote() string {
	note, _ := m.mac.TakeClipboardNote()
	return note
}

// Diskette is the path of the diskette in the internal drive, the 0, or in the
// external one, the 1, and nothing for an empty drive
func (m *Machine) Diskette(drive int) string {
	return absolute(m.mac.GetDiskette(drive).Image)
}

/*
absolute is the whole path of an image: the one izmac downloads by itself is
named from the working directory, and the application knows it by its path. The
folder is taken as the application wrote it rather than asked for back, since
on Android it goes through a link and the system answers with where that leads.
*/
func absolute(filename string) string {
	if filename == "" || filepath.IsAbs(filename) {
		return filename
	}
	return filepath.Join(home, filename)
}

// Uses tells whether an image is on the bus or in a drive, so that it is not
// put in twice nor deleted from under the machine
func (m *Machine) Uses(filename string) bool {
	filename = absolute(filename)
	for _, disk := range m.hardDisks {
		if absolute(disk) == filename {
			return true
		}
	}
	for drive := range izmac.DriveCount {
		if m.Diskette(drive) == filename {
			return true
		}
	}
	return false
}

/*
Insert puts a diskette in a drive, which has to be free: the drives of a
Macintosh have no button to eject with, so one that is taken is not emptied for
it.
*/
func (m *Machine) Insert(drive int, filename string) error {
	if drive < 0 || drive >= izmac.DriveCount {
		return fmt.Errorf("there is no drive %v", drive)
	}
	if m.Uses(filename) {
		return errors.New("that diskette is in a drive already")
	}
	if m.Diskette(drive) != "" {
		return errors.New("there is a diskette in that drive: eject it first")
	}

	// It is opened here as well, since what goes wrong in the run loop is
	// told to nobody
	if err := checkDiskette(filename, m.singleSided); err != nil {
		return err
	}
	m.do(func() {
		m.mac.SendDisketteCommand(izmac.CommandInsertDiskette, drive, filename)
	})
	return nil
}

// Eject takes the diskette out of a drive
func (m *Machine) Eject(drive int) {
	m.do(func() { m.mac.SendDisketteCommand(izmac.CommandEjectDiskette, drive, "") })
}
