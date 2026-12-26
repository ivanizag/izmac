package bridge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/audio"
)

// setUp goes to a folder of the test with the ROM of the Plus where izmac
// looks for it, and returns the images of the repository by name
func setUp(t *testing.T) func(name string) string {
	t.Helper()

	images, err := filepath.Abs("../../../test_images")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	t.Chdir(folder)

	local := time.Local
	t.Cleanup(func() { time.Local = local })
	if err := SetUp(folder, "Europe/Madrid"); err != nil {
		t.Fatal(err)
	}
	if time.Local.String() != "Europe/Madrid" {
		t.Errorf("the time zone is %v", time.Local)
	}

	if err := ImportROM(filepath.Join(images, "macplus.rom"), izmac.ModelPlus); err != nil {
		t.Fatal(err)
	}

	// A copy each time, as the machine writes to them
	return func(name string) string {
		names, err := ImportDisks(filepath.Join(images, name), folder)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(folder, strings.Split(names, "\n")[0])
	}
}

func start(t *testing.T, disks ...string) *Machine {
	t.Helper()
	setup := NewSetup()
	setup.Diskettes = strings.Join(disks, "\n")
	m, err := setup.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Stop)
	return m
}

// waitFor gives the machine, on its own goroutine, time to get somewhere
func waitFor(t *testing.T, what string, reached func() bool) {
	t.Helper()
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); {
		if reached() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("waited for %v and it never came", what)
}

func TestTheMachineStartsStopsAndGoesOn(t *testing.T) {
	image := setUp(t)
	disk := image("macpaint.dsk")
	m := start(t, disk)
	m.ToggleSpeed()

	if m.Width() != 512 || m.Height() != 342 {
		t.Fatalf("the screen is %v by %v", m.Width(), m.Height())
	}

	// Black and white both on the screen, which is more than a machine that
	// never got anywhere draws
	pixels := make([]byte, m.Width()*m.Height()*4)
	waitFor(t, "a picture", func() bool {
		m.ReadScreen(pixels)
		black := 0
		for i := 0; i < len(pixels); i += 4 {
			if pixels[i] == 0 {
				black++
			}
		}
		return black > 0 && black < len(pixels)/4
	})

	if !m.Uses(disk) {
		t.Error("the diskette it started from is not in use")
	}

	if err := m.Suspend(); err != nil {
		t.Fatal(err)
	}
	cycles := m.mac.GetCycles()
	time.Sleep(50 * time.Millisecond)
	if m.mac.GetCycles() != cycles {
		t.Error("the machine goes on while it is suspended")
	}
	m.Resume()
	waitFor(t, "the machine to go on", func() bool { return m.mac.GetCycles() != cycles })

	// Nothing is left to answer once it has stopped, and nothing waits for it
	m.Stop()
	m.Stop()
	m.ToggleSpeed()
	m.Paste("text")
	if err := m.Suspend(); err != nil {
		t.Error(err)
	}
}

func TestADisketteGoesInAFreeDriveOnce(t *testing.T) {
	image := setUp(t)
	first, second, third := image("macpaint.dsk"), image("macwrite.dsk"), image("multiplan.dsk")
	m := start(t, first)

	if err := m.Insert(1, second); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the diskette", func() bool { return m.Diskette(1) == second })

	if err := m.Insert(1, second); err == nil {
		t.Error("the same diskette went in twice")
	}
	if err := m.Insert(0, third); err == nil {
		t.Error("a diskette went in a drive that has one")
	}
	if err := m.Insert(2, third); err == nil {
		t.Error("a diskette went in a third drive")
	}

	m.Eject(1)
	waitFor(t, "the drive to be empty", func() bool { return m.Diskette(1) == "" })
	if m.Uses(second) {
		t.Error("a diskette taken out is still in use")
	}
}

// The diskette izmac starts from when it is given none is named from the
// working directory, and the application asks for it by the path it knows, which
// on Android goes through a link
func TestTheDisketteIzmacBringsIsKnownByItsPath(t *testing.T) {
	image := setUp(t)
	if err := os.Rename(image("macpaint.dsk"), "izmac_macpaint.dsk"); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(home, link); err != nil {
		t.Skip("there are no links here")
	}
	if err := SetUp(link, "UTC"); err != nil {
		t.Fatal(err)
	}

	m := start(t)
	wanted := filepath.Join(link, "izmac_macpaint.dsk")
	if m.Diskette(0) != wanted || !m.Uses(wanted) {
		t.Errorf("the diskette is %v, wanted %v", m.Diskette(0), wanted)
	}
}

func TestTheKindsOfDiskAreToldApart(t *testing.T) {
	image := setUp(t)
	for name, wanted := range map[string]Disk{
		"macpaint.dsk": {IsDiskette: true, SizeKb: 400},
		"system6.dsk":  {IsDiskette: true, SizeKb: 800},
		"system6.img":  {SizeKb: 2048}, // a bare volume
	} {
		if disk, err := ReadDisk(image(name)); err != nil || *disk != wanted {
			t.Errorf("%v is %v, %v, wanted %v", name, disk, err, wanted)
		}
	}
	if disk, err := ReadDisk(image("basic.dsk")); err != nil || !disk.IsDiskette {
		t.Errorf("a DiskCopy image is %v, %v", disk, err)
	}
}

// What is made is what the machine mounts: next to a disk that starts it, every
// kind of new disk is on its desktop with the name it was given
func TestNewDisksAreReadyToUse(t *testing.T) {
	image := setUp(t)
	system := image("system6.img")
	create := func(name string, sizeKb int) string {
		file, err := CreateDisk(home, name, sizeKb)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(home, file)
	}

	setup := NewSetup()
	setup.Speed = izmac.SpeedFull
	setup.HardDisks = system + "\n" + create("Work", 20*1024)
	m, err := setup.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Stop)

	mounted := func(name string) func() bool {
		return func() bool {
			for _, volume := range m.mac.MountedVolumes() {
				if volume == name {
					return true
				}
			}
			return false
		}
	}
	waitFor(t, "the new hard disk", mounted("Work"))
	if err := m.Insert(0, create("Letters", 800)); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the 800K diskette", mounted("Letters"))
	if err := m.Insert(1, create("Old", 400)); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the 400K diskette", mounted("Old"))
}

func TestTheNamesOfDisksAreKeptApart(t *testing.T) {
	setUp(t)
	first, err := CreateDisk(home, "A/B", 400)
	if err != nil || first != "A-B.dsk" {
		t.Fatalf("the disk is %q, %v", first, err)
	}
	second, err := CreateDisk(home, "A/B", 800)
	if err != nil || second != "A-B 2.dsk" {
		t.Fatalf("the second disk is %q, %v", second, err)
	}

	same, err := RenameDisk(filepath.Join(home, first), "A-B")
	if err != nil || same != first {
		t.Errorf("a disk given the name it had is %q, %v", same, err)
	}
	renamed, err := RenameDisk(filepath.Join(home, second), "../A-B")
	if err != nil || renamed != "-A-B.dsk" {
		t.Errorf("the disk renamed is %q, %v", renamed, err)
	}
	if disk, err := ReadDisk(filepath.Join(home, renamed)); err != nil || disk.SizeKb != 800 {
		t.Errorf("the disk renamed is not the one it was: %v, %v", disk, err)
	}
}

// Each option reaches the machine
func TestTheSetupIsTheConfiguration(t *testing.T) {
	image := setUp(t)
	setup := NewSetup()
	setup.RamKb = 4096
	setup.Diskettes = image("macpaint.dsk")
	setup.HardDisks = image("system6.img")
	setup.SharedFolder = home
	setup.Ethernet = true
	setup.Printer = false
	setup.Speed = "15.67"
	setup.StartDate = "1987-03-02"
	setup.PramFile = "mine.bin"

	config, err := setup.configuration()
	if err != nil {
		t.Fatal(err)
	}
	if config.RamSizeKb != 4096 || len(config.Diskettes) != 1 || len(config.DiskFiles) != 1 ||
		config.AppleTalk != izmac.AppleTalkLocal || config.Ethernet != izmac.EthernetNAT ||
		config.Printer != izmac.PrinterNone || config.Speed != "15.67" ||
		config.StartTime.Format(time.DateOnly) != "1987-03-02" || config.PramFile != "mine.bin" {
		t.Errorf("the configuration is %+v", config)
	}

	setup = NewSetup()
	setup.Model = izmac.Model128K
	setup.Diskettes = image("system6.dsk")
	if _, err := setup.configuration(); err == nil {
		t.Error("the 128K took an 800K diskette")
	}
}

func TestTheROMIsThereUntilItIsForgotten(t *testing.T) {
	setUp(t)
	if !HasROM(izmac.ModelPlus) || HasROM(izmac.Model128K) {
		t.Error("the ROM of the Plus is the one there is")
	}
	for range 2 {
		if err := ForgetROM(izmac.ModelPlus); err != nil {
			t.Fatal(err)
		}
	}
	if HasROM(izmac.ModelPlus) {
		t.Error("the ROM is still there")
	}
}

func TestTheROMOfAnotherModelIsRefused(t *testing.T) {
	setUp(t)
	before, err := os.ReadFile("izmac_default.rom")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("small.rom", before[:64*1024], 0o600); err != nil {
		t.Fatal(err)
	}

	if err := ImportROM("izmac_default.rom", izmac.Model128K); err == nil {
		t.Error("the 128K took the ROM of the Plus")
	}
	if err := ImportROM("small.rom", izmac.ModelPlus); err == nil {
		t.Error("the Plus took half a ROM")
	}
	if _, err := os.Stat("izmac_128k.rom"); err == nil {
		t.Error("a ROM that was refused was kept")
	}
}

// Every key drawn is one the machine knows, and the ones without the keypad
// fit in what is said to be their width
func TestTheKeysAreTheOnesOfTheMachine(t *testing.T) {
	image := setUp(t)
	m := start(t, image("macpaint.dsk"))

	labels := 0
	signs := map[string]string{}
	for i := range m.KeyCount() {
		key := m.Key(i)
		if _, known := m.codes[key.Name]; !known {
			t.Errorf("there is no key %v", key.Name)
		}
		if key.X < MainWidth() && key.X+key.W > MainWidth() {
			t.Errorf("the key %v is across the edge of the keyboard", key.Name)
		}
		if key.Label != "" {
			labels++
			signs[key.Name] = key.Shifted
		}
	}
	if labels == 0 {
		t.Error("nothing is printed on the keys")
	}
	for name, sign := range map[string]string{"2": "@", "Slash": "?", "A": "A", "Keypad2": "2"} {
		if signs[name] != sign {
			t.Errorf("the key %v types %q with shift, not %q", name, signs[name], sign)
		}
	}
	for name := range shifted {
		if _, there := signs[name]; !there {
			t.Errorf("there is no key %v to type a sign with shift", name)
		}
	}
	if m.Key(-1) != nil || m.Key(m.KeyCount()) != nil {
		t.Error("there are keys past the last")
	}
	if m.PutKey("Escape", true) {
		t.Error("the Macintosh has no escape key")
	}
}

func TestTheSoundFillsTheBuffer(t *testing.T) {
	m := &Machine{stream: audio.NewStream(SampleRate, SampleRate, 64)}
	for range 32 {
		m.PushSample(0.5)
	}
	buffer := make([]byte, 16*bytesPerSample)
	m.ReadSound(buffer)

	// 0.5 is $3f000000, the low byte first
	for i := 0; i < len(buffer); i += bytesPerSample {
		if got := [4]byte(buffer[i : i+4]); got != [4]byte{0, 0, 0, 0x3f} {
			t.Fatalf("the sample %v is % x", i/bytesPerSample, got)
		}
	}
}

// One that is left goes on from there in another run of the application, or
// after another has been on, with its own diskettes
func TestTheMachineGoesOnFromWhereItWasLeft(t *testing.T) {
	image := setUp(t)
	setup := NewSetup()
	setup.StateFile = "state.bin"
	setup.PramFile = "pram.bin"
	setup.Speed = "full"
	setup.Diskettes = image("macpaint.dsk")
	documents := image("macwrite.dsk")
	begin := func() *Machine {
		t.Helper()
		m, err := setup.Start()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(m.Stop)
		return m
	}

	m := begin()
	waitFor(t, "the Finder", func() bool { return m.mac.CurrentApplication() == "Finder" })
	if err := m.Insert(1, documents); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the diskette", func() bool { return m.Diskette(1) == documents })
	waitFor(t, "the light of the diskette", m.DisketteLight)
	if m.HardDiskLight() {
		t.Error("there is a light for the hard disks, and none")
	}
	if err := m.Suspend(); err != nil {
		t.Fatal(err)
	}
	m.Resume()
	time.Sleep(20 * time.Millisecond)

	for _, leave := range []func(m *Machine) error{(*Machine).PutAside, (*Machine).Suspend} {
		if err := leave(m); err != nil {
			t.Fatal(err)
		}
		left := m.mac.GetCycles()
		next := begin()
		if note := next.StartNote(); note != "" {
			t.Errorf("it starts from the beginning: %v", note)
		}
		if next.mac.GetCycles() < left {
			t.Error("it has gone back")
		}
		if next.mac.CurrentApplication() != "Finder" || next.Diskette(1) != documents {
			t.Errorf("it goes on in %q with %q", next.mac.CurrentApplication(), next.Diskette(1))
		}
		m = next
	}

	// Turned off, it starts from the beginning and there is nothing to tell
	m.Stop()
	if _, err := os.Stat("state.bin"); err == nil {
		t.Error("the state is still there after it was turned off")
	}
	m = begin()
	if m.StartNote() != "" || m.Diskette(1) != "" {
		t.Errorf("it does not start afresh: %q", m.StartNote())
	}

	// With other memory it can not go on, and says so
	if err := m.PutAside(); err != nil {
		t.Fatal(err)
	}
	setup.RamKb = 4096
	m = begin()
	if m.StartNote() != izmac.ErrStateMachine.Error() {
		t.Errorf("with other memory it says %q", m.StartNote())
	}
	m.Stop()
	if err := m.PutAside(); err != nil {
		t.Errorf("one that has ended is put aside: %v", err)
	}
}
