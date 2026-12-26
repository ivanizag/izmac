package izmac

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ivanizag/izmac/storage"
)

/*
The models of the compact Macintosh izmac emulates. They are one board with
the same processor at the same clock, the same video, sound, VIA, SCC, IWM
and clock chip, the same address map. What tells them apart is a short list:

	              ROM    RAM        drive  SCSI  keyboard
	Plus          128K   1 to 4 MB  800K   yes   M0110A
	512Ke         128K   512K       800K   no    M0110
	512K          64K    512K       400K   no    M0110
	128K          64K    128K       400K   no    M0110

The 512Ke is a 512K with the ROM and the drive of the Plus, which Apple sold
as an upgrade and then as a machine of its own: the Plus ROM looks for the SCSI
chip and does not find it. The 128K and the 512K have the first ROM, 64K, which
knows the 400K drive, whose speed it sets itself, and only the flat file
system of the first diskettes, MFS.
*/

// Model is one of the machines
type Model struct {
	// Option is how the model is named on the command line
	Option string

	// Name is the machine's own
	Name string

	// smallRom is the 64K ROM of the 128K and the 512K, rather than the
	// 128K one of the Plus
	smallRom bool

	// ramSizes are the sizes of RAM the model had, in Kb, the first the
	// default
	ramSizes []int

	// scsi is the SCSI port
	scsi bool

	// drive400K is the single sided drive of the 128K and the 512K, which
	// takes its speed from the machine, rather than the 800K one
	drive400K bool

	// keyboardModel is what the keyboard answers to Model Number
	keyboardModel uint8

	// defaultRomFile and defaultRomURL are the ROM the model is given when
	// none is named, and where it is downloaded from
	defaultRomFile string
	defaultRomURL  string

	/*
		pramFile is where the parameter RAM of the model is kept: one for
		each, as each machine had its own clock chip, and the one of the
		128K holds 20 bytes where the Plus's holds 256

		disketteFile and disketteURL are the diskette it starts when
		nothing is named, and disketteName what is on it
	*/
	pramFile     string
	disketteFile string
	disketteURL  string
	disketteName string
}

const (
	ModelPlus  = "plus"
	Model512Ke = "512ke"
	Model512K  = "512k"
	Model128K  = "128k"

	// keyboardM0110 is the keyboard of the 128K, the 512K and the 512Ke,
	// with no keypad nor arrows: model 4. The Plus's is the M0110A, model
	// 5, keyboardModel in keyboard.go.
	keyboardM0110 uint8 = 0x09

	romArchive = "https://archive.org/download/mac_rom_archive_-_as_of_8-19-2011/" +
		"mac_rom_archive_-_as_of_8-19-2011.zip/"
)

var models = []*Model{
	{
		Option: ModelPlus, Name: "Macintosh Plus",
		ramSizes: []int{1024, 4096}, scsi: true,
		keyboardModel:  keyboardModel,
		defaultRomFile: defaultRomFile, defaultRomURL: defaultRomURL,
		pramFile:     defaultPramFile,
		disketteFile: defaultDisketteFile, disketteURL: defaultDisketteURL,
		disketteName: "MacPaint",
	},
	{
		Option: Model512Ke, Name: "Macintosh 512Ke",
		ramSizes:       []int{512},
		keyboardModel:  keyboardM0110,
		defaultRomFile: defaultRomFile, defaultRomURL: defaultRomURL,
		pramFile:     "izmac_pram_512ke.bin",
		disketteFile: defaultDisketteFile, disketteURL: defaultDisketteURL,
		disketteName: "MacPaint",
	},
	{
		Option: Model512K, Name: "Macintosh 512K",
		smallRom: true, ramSizes: []int{512}, drive400K: true,
		keyboardModel:  keyboardM0110,
		defaultRomFile: "izmac_512k.rom",
		defaultRomURL:  romArchive + "28BA4E50%20-%20Macintosh-512k.ROM",
		pramFile:       "izmac_pram_512k.bin",
		disketteFile:   earlyDisketteFile, disketteURL: earlyDisketteURL,
		disketteName: "MacWrite and MacPaint 1.0",
	},
	{
		Option: Model128K, Name: "Macintosh 128K",
		smallRom: true, ramSizes: []int{128}, drive400K: true,
		keyboardModel:  keyboardM0110,
		defaultRomFile: "izmac_128k.rom",
		defaultRomURL:  romArchive + "28BA61CE%20-%20Macintosh-128k.ROM",
		pramFile:       "izmac_pram_128k.bin",
		disketteFile:   earlyDisketteFile, disketteURL: earlyDisketteURL,
		disketteName: "MacWrite and MacPaint 1.0",
	},
}

/*
DownloadStartupDiskette fetches one of the diskettes a model starts with when
nothing is named, told by the name izmac keeps it with, for a frontend to offer
them as any other. An image that is there already is left as it is, since the
machine writes on it.
*/
func DownloadStartupDiskette(filename string) error {
	for _, m := range models {
		if m.disketteFile != filepath.Base(filename) {
			continue
		}
		if _, err := os.Stat(filename); err == nil {
			return nil
		}
		_, err := storage.DownloadDiskette(filename, m.disketteURL)
		return err
	}
	return fmt.Errorf("%v is not a diskette izmac downloads", filepath.Base(filename))
}

// modelOptions lists the models as the command line takes them
func modelOptions() string {
	names := make([]string, len(models))
	for i, m := range models {
		names[i] = m.Option
	}
	return strings.Join(names, ", ")
}

// findModel returns the model named on the command line, the Plus for none
func findModel(option string) (*Model, error) {
	if option == "" {
		option = ModelPlus
	}
	for _, m := range models {
		if strings.EqualFold(m.Option, option) {
			return m, nil
		}
	}
	return nil, fmt.Errorf("unknown model %q, use %v", option, modelOptions())
}

// defaultRam is the RAM the model came with
func (m *Model) defaultRam() int {
	return m.ramSizes[0]
}

// takesRam tells whether the model had that much RAM
func (m *Model) takesRam(kb int) bool {
	for _, size := range m.ramSizes {
		if size == kb {
			return true
		}
	}
	return false
}

func (m *Model) ramList() string {
	sizes := make([]string, len(m.ramSizes))
	for i, size := range m.ramSizes {
		sizes[i] = fmt.Sprint(size)
	}
	return strings.Join(sizes, ", ")
}

// checkRom says whether a ROM is the one the model takes: the 64K ROM for the
// 128K and the 512K, the Plus ROM for the others
func (m *Model) checkRom(r *storage.Rom) error {
	if r.Version().Small == m.smallRom {
		return nil
	}
	if m.smallRom {
		return fmt.Errorf("the %v takes the 64K ROM of the 128K and the 512K, "+
			"and %v is not one", m.Name, r)
	}
	return fmt.Errorf("the %v takes the 128K ROM of the Plus, and %v is not one: "+
		"use -model 128k or -model 512k for it", m.Name, r)
}

// disketteSize is the size of the diskettes the drives of the model take
func (m *Model) disketteSize() int {
	if m.drive400K {
		return 400 * 1024
	}
	return 800 * 1024
}

// mfs tells that the model's ROM knows only the flat file system, MFS
func (m *Model) mfs() bool {
	return m.smallRom
}
