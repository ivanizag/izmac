package bridge

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/audio"
	"github.com/ivanizag/izmac/storage"
)

// The networks a Setup can put the printer port on
const (
	AppleTalkLocal = izmac.AppleTalkLocal
	AppleTalkUDP   = izmac.AppleTalkUDP
)

/*
Setup is a Macintosh to start: what the other frontends take on the command
line, in the types that cross. NewSetup makes the one they start with no
options, and the application changes what its user has changed.
*/
type Setup struct {
	// Model is one of plus, 512ke, 512k and 128k, and RamKb its memory, or
	// zero for what it came with
	Model string
	RamKb int

	// Diskettes are paths, one to a line, the internal drive first, and
	// HardDisks too, in the order of their SCSI ids. With neither it starts
	// with the diskette izmac downloads for the model.
	Diskettes string
	HardDisks string

	// AppleTalk is nothing, AppleTalkLocal or AppleTalkUDP. SharedFolder is
	// served on it, and turns it on, by the name ShareName.
	AppleTalk    string
	SharedFolder string
	ShareName    string

	// Ethernet is the adapter on the SCSI port, with a network that reaches
	// the one of the telephone
	Ethernet bool

	// Printer is the ImageWriter, which leaves its pages in the folder given
	// to SetUp
	Printer bool

	// Speed is plus, full, or a clock in MHz
	Speed string

	// StartDate is the day the machine starts at, as 1987-03-02, at the time
	// it is. Empty is today.
	StartDate string

	// Clipboard shares the clipboard, through Paste and TakeCopied
	Clipboard bool

	// PramFile is where its parameter RAM is kept, what the Control Panel
	// sets, so that each Macintosh has its own
	PramFile string

	// StateFile is where it is left when it is suspended, and where Start
	// goes on from if it is there. Empty, it always starts from the beginning
	StateFile string
}

// NewSetup is a Plus as it comes
func NewSetup() *Setup {
	return &Setup{
		Model:     izmac.ModelPlus,
		Printer:   true,
		Clipboard: true,
		Speed:     izmac.SpeedPlus,
	}
}

func lines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// configuration is the setup as izmac takes it
func (s *Setup) configuration() (*izmac.Configuration, error) {
	config := izmac.NewConfiguration()
	config.Model = s.Model
	config.RamSizeKb = s.RamKb
	config.Diskettes = lines(s.Diskettes)
	config.DiskFiles = lines(s.HardDisks)
	config.AppleTalk = s.AppleTalk
	config.Share = s.SharedFolder
	config.ShareName = s.ShareName
	config.Speed = s.Speed
	config.Clipboard = s.Clipboard
	config.PramFile = s.PramFile
	if s.Ethernet {
		config.Ethernet = izmac.EthernetNAT
	}
	if !s.Printer {
		config.Printer = izmac.PrinterNone
	}

	if s.StartDate != "" {
		day, err := time.ParseInLocation(time.DateOnly, s.StartDate, time.Local)
		if err != nil {
			return nil, fmt.Errorf("%q is not a date", s.StartDate)
		}
		now := time.Now()
		config.StartTime = time.Date(day.Year(), day.Month(), day.Day(),
			now.Hour(), now.Minute(), now.Second(), 0, time.Local)
	}

	for _, diskette := range config.Diskettes {
		if err := checkDiskette(diskette, hasSmallROM(s.Model)); err != nil {
			return nil, fmt.Errorf("%v: %w", filepath.Base(diskette), err)
		}
	}
	return config, config.Validate()
}

// checkDiskette says why a diskette can not go in the drives of a machine
func checkDiskette(filename string, singleSided bool) error {
	disk, err := storage.NewFloppyDisk(filename, false)
	if err != nil {
		return err
	}
	if singleSided && disk.Sides() > 1 {
		return errors.New("that is an 800K diskette, and the drives of " +
			"this Macintosh take 400K ones")
	}
	return nil
}

/*
Start builds the machine and sets it running. The ROM and the diskette to start
with are downloaded the first time, so it can take a while and is not to be
called on the thread of the screen.

It goes on from where it was left, if it was. If it can not, because the disks
are not as they were or the application is another version, it starts from the
beginning and StartNote says why.
*/
func (s *Setup) Start() (*Machine, error) {
	note := ""
	if s.StateFile != "" {
		if _, err := os.Stat(s.StateFile); err == nil {
			m, err := s.start(true)
			if err == nil {
				return m, nil
			}
			// The disks are named by their files, which say nothing here
			note = err.Error()
			for _, known := range []error{izmac.ErrStateVersion, izmac.ErrStateMachine,
				izmac.ErrStateDisks, izmac.ErrStateDamaged} {
				if errors.Is(err, known) {
					note = known.Error()
				}
			}
		}
	}

	m, err := s.start(false)
	if err == nil && note != "" {
		m.startNote = note
		m.forgetState() // It is no use any more
	}
	return m, err
}

func (s *Setup) start(goesOn bool) (*Machine, error) {
	config, err := s.configuration()
	if err != nil {
		return nil, err
	}

	mac, err := izmac.NewMac(config)
	if err != nil {
		return nil, err
	}
	if goesOn {
		if err := mac.LoadStateFile(s.StateFile); err != nil {
			return nil, errors.Join(err, mac.Close())
		}
	}

	m := &Machine{
		mac: mac,
		stream: audio.NewStream(
			izmac.SoundSampleRateHz, SampleRate, soundQueueSamples),
		codes:     izmac.KeyCodes(),
		keys:      keysOf(mac),
		hardDisks: config.DiskFiles,
		stopped:   make(chan struct{}),
		stateFile: s.StateFile,

		singleSided: hasSmallROM(s.Model),
	}
	mac.SetAudioSink(m)

	go func() {
		mac.Run()
		close(m.stopped)
	}()
	return m, nil
}

// hasSmallROM tells the 128K and the 512K, with the first ROM and the 400K
// drive, from the models with the ones of the Plus
func hasSmallROM(model string) bool {
	return model == izmac.Model128K || model == izmac.Model512K
}

// romFile is where the ROM of a model is kept
func romFile(model string) (string, error) {
	config := izmac.NewConfiguration()
	config.Model = model
	err := config.Validate()
	return config.RomFile, err
}

// HasROM tells whether the ROM of a model is here, or is still to be downloaded
func HasROM(model string) bool {
	filename, err := romFile(model)
	if err != nil {
		return false
	}
	_, err = os.Stat(filename)
	return err == nil
}

/*
ImportROM takes a ROM from a file, for a telephone with no network to download
it with, and keeps it where the model looks for its own. A file that is not a
ROM of that model is refused and what was there is left.
*/
func ImportROM(filename string, model string) error {
	rom, err := storage.LoadRom(filename)
	if err != nil {
		return err
	}
	if rom.Version().Small != hasSmallROM(model) {
		return fmt.Errorf("%v is not the ROM of this model", rom)
	}

	kept, err := romFile(model)
	if err != nil {
		return err
	}
	return os.WriteFile(kept, rom.Data(), 0o600)
}

// ForgetROM deletes the ROM of a model, for it to be downloaded again
func ForgetROM(model string) error {
	filename, err := romFile(model)
	if err != nil {
		return err
	}
	if err := os.Remove(filename); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
