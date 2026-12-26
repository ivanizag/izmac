package izmac

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivanizag/izmac/storage"
)

const (
	testSmallRom   = "test_images/mac128k.rom"
	testPlusRom    = "test_images/macplus.rom"
	testMacPaint   = "test_images/macpaint.dsk"
	testSystemSixD = "test_images/system6.dsk"
)

func TestTheModelOption(t *testing.T) {
	for _, c := range []struct {
		option string
		name   string
		ram    int
	}{
		{"", "Macintosh Plus", 1024},
		{"plus", "Macintosh Plus", 1024},
		{"512ke", "Macintosh 512Ke", 512},
		{"512K", "Macintosh 512K", 512},
		{"128k", "Macintosh 128K", 128},
	} {
		config := NewConfiguration()
		args := []string{"-rom", "rom.bin"}
		if c.option != "" {
			args = append(args, "-model", c.option)
		}
		if err := config.ParseFlags("izmac", args, io.Discard); err != nil {
			t.Fatalf("-model %q: %v", c.option, err)
		}
		if config.model.Name != c.name {
			t.Errorf("-model %q is the %v, wanted the %v", c.option, config.model.Name, c.name)
		}
		if config.RamSizeKb != c.ram {
			t.Errorf("the %v has %vKb, wanted %vKb", c.name, config.RamSizeKb, c.ram)
		}
	}

	config := NewConfiguration()
	if err := config.ParseFlags("izmac", []string{"-model", "lisa"}, io.Discard); err == nil {
		t.Error("an unknown model was accepted")
	}
}

// Each model takes the RAM it had, and nothing else
func TestTheRamSizeGoesWithTheModel(t *testing.T) {
	for _, c := range []struct {
		model    string
		ram      string
		accepted bool
	}{
		{"128k", "128", true},
		{"128k", "512", false},
		{"512k", "512", true},
		{"512ke", "1024", false},
		{"plus", "512", false},
	} {
		config := NewConfiguration()
		err := config.ParseFlags("izmac",
			[]string{"-rom", "rom.bin", "-model", c.model, "-ram", c.ram}, io.Discard)
		if c.accepted != (err == nil) {
			t.Errorf("-model %v -ram %v: accepted %v, wanted %v (%v)",
				c.model, c.ram, err == nil, c.accepted, err)
		}
	}
}

// The models before the Plus have no SCSI port, so neither disks nor the
// Ethernet adapter can go on it
func TestTheEarlyModelsHaveNoScsi(t *testing.T) {
	for _, model := range []string{"512ke", "512k", "128k"} {
		config := NewConfiguration()
		err := config.ParseFlags("izmac",
			[]string{"-rom", "rom.bin", "-model", model, "-hd", "test_images/system6.img"}, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "SCSI") {
			t.Errorf("a hard disk on the %v was not refused for the SCSI port: %v", model, err)
		}

		config = NewConfiguration()
		err = config.ParseFlags("izmac",
			[]string{"-rom", "rom.bin", "-model", model, "-ethernet", "nat"}, io.Discard)
		if err == nil {
			t.Errorf("the Ethernet adapter on the %v was accepted", model)
		}
	}
}

// The ROM has to be the model's: the 64K one for the 128K and the 512K, the
// one of the Plus for the others
func TestTheRomGoesWithTheModel(t *testing.T) {
	for _, c := range []struct {
		model string
		rom   string
		fits  bool
	}{
		{"128k", testSmallRom, true},
		{"512k", testSmallRom, true},
		{"128k", testPlusRom, false},
		{"512ke", testPlusRom, true},
		{"512ke", testSmallRom, false},
		{"plus", testSmallRom, false},
	} {
		model, _ := findModel(c.model)
		r, err := storage.LoadRom(c.rom)
		if err != nil {
			t.Fatal(err)
		}
		if err := model.checkRom(r); c.fits != (err == nil) {
			t.Errorf("%v on the %v: fits %v, wanted %v (%v)", c.rom, model.Name, err == nil, c.fits, err)
		}
	}
}

// The 400K drive takes no 800K diskette
func TestTheSmallDriveRefusesABigDiskette(t *testing.T) {
	config := NewConfiguration()
	config.Model = Model128K
	config.Messages = io.Discard

	r, err := storage.LoadRom(testSmallRom)
	if err != nil {
		t.Fatal(err)
	}
	diskette, err := storage.NewFloppyDisk(testSystemSixD, true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = newMac(config, r, nil, []*storage.FloppyDisk{diskette})
	if err == nil || !strings.Contains(err.Error(), "400K") {
		t.Errorf("an 800K diskette went in the drive of the 128K: %v", err)
	}

	// And a 400K one does
	diskette, err = storage.NewFloppyDisk(testMacPaint, true)
	if err != nil {
		t.Fatal(err)
	}
	ensureNewMac(t, config, r, nil, []*storage.FloppyDisk{diskette})
}

/*
The board of a model with no SCSI chip decodes the ROM over the whole of its
part of the quarter, so that the Plus ROM in a 512Ke finds the long at $440000
the same as the one at $420000 and decides there is no SCSI. And nothing
answers where the chip would be.
*/
func TestABoardWithNoScsiMirrorsTheRom(t *testing.T) {
	m := newTestMemoryManager(512)
	model, _ := findModel(Model512Ke)
	m.setModel(model)
	m.setOverlay(false)

	for _, address := range []uint32{0x42_0000, 0x44_0000, scsiBase + 0x20} {
		if m.Peek(address+0x11) != m.rom[(address+0x11)&m.romMask] {
			t.Errorf("the ROM is not at $%06x on the 512Ke", address)
		}
	}
	m.Poke(scsiBase+0x20, 0x55)
	if m.hasScsi {
		t.Error("the 512Ke has the SCSI chip")
	}
}

/*
The VIA answers up to $efffff and no further. Finder 1.0 writes a word at
$fffffe, and on the board nothing is there to take it: decoded as the VIA it
moved the screen to its second page.
*/
func TestNothingAnswersAboveTheVia(t *testing.T) {
	v, m, video := newTestVia(t)
	m.via = v
	m.setOverlay(false)

	m.Poke(viaAddress(3), 0x7f)
	m.Poke(viaAddress(15), 0x7f)
	if video.alternate {
		t.Fatal("the main page is not shown with the bit 6 of the port A set")
	}

	m.Poke(0xff_fffe, 0x00)
	m.Poke(0xff_ffff, 0x01)
	if video.alternate {
		t.Error("a write at $fffffe reached the port A of the VIA")
	}
	if got := m.Peek(0xf8_0000); got != unmappedValue {
		t.Errorf("$f80000 reads $%02x, wanted nothing there", got)
	}
}

// The keyboard of the earlier models says it is the M0110
func TestTheKeyboardSaysItsModel(t *testing.T) {
	k := newKeyboard()
	k.model = keyboardM0110
	if got := ask(k, keyboardCmdModel); got != keyboardM0110 {
		t.Errorf("the M0110 answers Model Number with $%02x, wanted $%02x", got, keyboardM0110)
	}
}

// Each model keeps its parameter RAM apart, as each machine had its own clock
// chip, and starts its own diskette when nothing is named
func TestEachModelHasItsOwnFiles(t *testing.T) {
	prams := map[string]bool{}
	for _, c := range []struct {
		model    string
		diskette string
	}{
		{ModelPlus, defaultDisketteFile},
		{Model512Ke, defaultDisketteFile},
		{Model512K, earlyDisketteFile},
		{Model128K, earlyDisketteFile},
	} {
		config := NewConfiguration()
		if err := config.ParseFlags("izmac",
			[]string{"-rom", "rom.bin", "-model", c.model}, io.Discard); err != nil {
			t.Fatal(err)
		}
		if prams[config.PramFile] {
			t.Errorf("the %v shares its parameter RAM, %v", c.model, config.PramFile)
		}
		prams[config.PramFile] = true
		if config.model.disketteFile != c.diskette {
			t.Errorf("the %v starts %v, wanted %v", c.model, config.model.disketteFile, c.diskette)
		}
	}
	if !prams[defaultPramFile] {
		t.Errorf("the Plus no longer keeps its parameter RAM in %v", defaultPramFile)
	}

	// A file named is the file used, whatever the model
	config := NewConfiguration()
	if err := config.ParseFlags("izmac",
		[]string{"-rom", "rom.bin", "-model", "128k", "-pram", "mine.bin"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if config.PramFile != "mine.bin" {
		t.Errorf("-pram mine.bin gave %v", config.PramFile)
	}
}

// A startup diskette is fetched by its name, once: the machine writes on it
func TestAStartupDisketteIsDownloadedOnce(t *testing.T) {
	image := make([]uint8, 400*1024)
	image[1024] = 1
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(image) }))
	defer server.Close()

	plus := models[0]
	url := plus.disketteURL
	plus.disketteURL = server.URL
	defer func() { plus.disketteURL = url }()

	filename := filepath.Join(t.TempDir(), plus.disketteFile)
	if err := DownloadStartupDiskette(filename); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filename); err != nil || len(data) != len(image) {
		t.Fatalf("%v bytes were kept, %v", len(data), err)
	}

	image[1024] = 2
	if err := DownloadStartupDiskette(filename); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filename); data[1024] != 1 {
		t.Error("the diskette that was there has been written over")
	}

	if err := DownloadStartupDiskette(filepath.Join(t.TempDir(), "other.dsk")); err == nil {
		t.Error("a diskette izmac knows nothing about was downloaded")
	}
}
