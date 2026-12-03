package activities

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
cpmDiskMakerScreenshots is CP/M Disk Maker, the Macintosh application of the
hard disk of cpm68kmac, writing the CP/M boot diskette on a blank one, as a
Macintosh Plus with no other way of writing it would: the disk opened, the
application waiting, the diskette in, formatted, written and verified, with
a recording sped up, and the Finder's offer to initialize it when it is put
back, refused. The diskette made is checked against the boot diskette of the
release, and then started.
*/
func cpmDiskMakerScreenshots(t *testing.T) {
	const page = "cpm-disk-maker"
	album := NewAlbum(filepath.Join(activityImages, page))

	blank := filepath.Join(t.TempDir(), "mycpm.dsk")
	if err := os.WriteFile(blank, make([]uint8, 800*1024), 0o644); err != nil {
		t.Fatal(err)
	}

	config := testConfig(t)
	must(t, config.AddFiles([]string{testCPMDiskMaker}))
	m := buildTestMac(t, config)
	o := operator.New(m)
	must(t, o.WaitForApplication("Finder", 120))
	m.RunFrames(600)

	// The disk, and CP/M Disk Maker on it, waiting for a diskette
	must(t, o.DoubleClickAt(472, 52))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "disk"))
	must(t, o.DoubleClickAt(175, 103))
	m.RunFrames(900)
	must(t, o.MoveTo(480, 300))
	must(t, album.Screenshot(m, "waiting"))

	// The blank diskette in
	must(t, o.InsertDiskette(0, blank))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "disk-in"))

	// Return, and the diskette formatted, written and verified until it is
	// ejected, at ten times the speed
	must(t, o.PressKey("Return"))
	making := Record(o, "")
	making.Capture(10)
	start := m.GetFrames()
	for m.GetDiskette(0).Image != "" {
		if m.GetFrames()-start > 36000 {
			t.Fatal("CP/M Disk Maker did not eject the diskette")
		}
		m.RunFrames(60)
		making.Capture(10)
	}
	t.Logf("the diskette was made in %v seconds", (m.GetFrames()-start)/60)
	m.RunFrames(120)
	making.Capture(10)
	must(t, album.SaveRecording(making, "making", 300))

	// The same as the boot diskette of the release
	made, err := os.ReadFile(blank)
	if err != nil {
		t.Fatal(err)
	}
	release, err := os.ReadFile(testCPMDiskette)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(made, release) {
		t.Fatal("the diskette made is not the boot diskette of the release")
	}

	// Quit, and the diskette put back in the Finder, which does not know
	// it and offers to erase it: Eject
	must(t, o.Command("Q"))
	m.RunFrames(900)
	must(t, o.InsertDiskette(0, blank))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "not-a-macintosh-disk"))
	must(t, o.ClickAt(163, 159))
	m.RunFrames(300)
	must(t, m.Close())

	// izmac started again with the diskette made, which starts CP/M
	config = testConfig(t)
	config.Diskettes = []string{blank}
	m = buildTestMac(t, config)
	o = operator.New(m)
	runTo(m, 900)
	must(t, o.TypeString("DIR\n"))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "cpm"))
}
