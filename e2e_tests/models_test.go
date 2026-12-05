package e2e_tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
)

// modelMac builds a machine of a model, with its ROM and the diskettes given,
// at its reset
func modelMac(t *testing.T, model string, rom string, files ...string) *izmac.Mac {
	t.Helper()

	config := testConfig(t)
	config.Model = model
	config.RomFile = rom
	for i, f := range files {
		if filepath.Ext(f) == ".dsk" {
			files[i] = testImage(t, f)
		}
	}
	if err := config.AddFiles(files); err != nil {
		t.Fatal(err)
	}
	if err := config.Validate(); err != nil {
		t.Fatal(err)
	}
	m, err := izmac.NewMac(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return m
}

/*
Every model reaches the Finder: the 512Ke on the Plus ROM with no SCSI chip to
find, the 512K and the 128K on the 64K ROM and the 400K drive, whose speed the
ROM sets through the sound buffer. And the 128K with the System it came with,
System 0.97 and Finder 1.0, which write where nothing is on the board.
*/
func TestEachModelBootsToTheFinder(t *testing.T) {
	for _, c := range []struct {
		name     string
		model    string
		rom      string
		diskette string
	}{
		{"512Ke", izmac.Model512Ke, testRom, testPaintDiskette},
		{"512K", izmac.Model512K, testSmallRom512, testPaintDiskette},
		{"128K", izmac.Model128K, testSmallRom, testPaintDiskette},
		{"128K with System 0.97", izmac.Model128K, testSmallRom, testSystemOneDiskette},
		{"128K with MacWrite and MacPaint 1.0", izmac.Model128K, testSmallRom, testWritePaintDiskette},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m := modelMac(t, c.model, c.rom, c.diskette)
			m.RunFrames(bootFrames)

			if black := blackRatio(m, 2, 16); black > 0.2 {
				t.Errorf("the top of the screen is %.0f%% black, there is no menu bar", black*100)
			}
			if black := blackRatio(m, 120, 200); black < 0.2 || black > 0.8 {
				t.Errorf("the desktop is %.0f%% black, it is not the desktop", black*100)
			}
		})
	}
}

/*
A folder of the host reaches the 128K as a 400K diskette of the flat file
system, MFS, which is all its ROM reads: the Finder mounts it, and the File
Manager has it in its queue of volumes, with its name and its files, the two
of the folder and the Desktop file the Finder writes on a disk it is new to.
*/
func TestAFolderReachesThe128KAsMFS(t *testing.T) {
	t.Parallel()
	folder := filepath.Join(t.TempDir(), "Notes")
	if err := os.MkdirAll(filepath.Join(folder, "Inside"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"Hello.txt": "Hello\r", "Inside/Deep.txt": "Deep\r"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m := modelMac(t, izmac.Model128K, testSmallRom, testSystemOneDiskette, folder)
	m.RunFrames(bootFrames)

	// The queue of volumes, VCBQHdr, and in each control block its
	// signature, number of files and name
	const (
		vcbQHead   = 0x0358
		vcbSigWord = 8
		vcbNmFls   = 20
		vcbVN      = 44
	)
	found := false
	for vcb := m.PeekLong(vcbQHead); vcb != 0; vcb = m.PeekLong(vcb) {
		length := int(m.Peek(vcb + vcbVN))
		name := make([]byte, length)
		for i := range name {
			name[i] = m.Peek(vcb + vcbVN + 1 + uint32(i))
		}
		if string(name) != "Notes" {
			continue
		}
		found = true
		if sig := m.PeekWord(vcb + vcbSigWord); sig != 0xd2d7 {
			t.Errorf("Notes has the signature $%04x, wanted MFS's $d2d7", sig)
		}
		if files := m.PeekWord(vcb + vcbNmFls); files != 3 {
			t.Errorf("Notes has %v files, wanted the two and the Desktop file", files)
		}
	}
	if !found {
		t.Error("the diskette of the folder is not among the volumes")
	}
}
