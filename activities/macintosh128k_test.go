package activities

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
macintosh128KScreenshots is the Macintosh 128K of January 1984, with the
diskette it was sold with, MacWrite and MacPaint 1.0 and System 0.97: started,
its disk opened, the Finder's own word on its version, a drawing in MacPaint,
and then a folder of the host on a 400K diskette of the flat file system, the
one thing the 64K ROM reads
*/
func macintosh128KScreenshots(t *testing.T) {
	const page = "macintosh-128k"
	album := NewAlbum(filepath.Join(activityImages, page))
	config := testConfig(t)
	config.Model = izmac.Model128K
	config.RomFile = testSmallRom
	config.Diskettes = []string{testImage(t, testWritePaintDiskette)}
	m := buildTestMac(t, config)
	o := operator.New(m)

	// Switched on, from the happy Macintosh to the desktop with the disk
	runTo(m, 150)
	starting := Record(o, "")
	starting.Capture(10)
	for frame := 0; m.CurrentApplication() != "Finder"; frame += 6 {
		if frame > 60*60 {
			t.Fatalf("the Finder did not start")
		}
		starting.Run(6, 6)
	}
	starting.Run(1500, 6)
	must(t, album.SaveRecording(starting, "starting", 300))

	// The disk, opened, and the Finder's About
	must(t, o.DoubleClickAt(472, 52))
	m.RunFrames(1800)
	must(t, album.Screenshot(m, "disk-window"))
	must(t, o.ChooseFromMenu(16, 27))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "about-the-finder"))
	o.Click()
	m.RunFrames(900)

	// MacPaint, its icon double clicked where it is drawn: Finder 1.0 takes
	// a click on the drawing of an icon, not on the empty corners of its
	// square
	must(t, o.DoubleClickAt(108, 90))
	must(t, o.WaitForApplication("MacPaint", 60))
	m.RunFrames(2400)

	// A filled oval, in a pattern of the palette, stretched out, recorded.
	// MacPaint looks where the pointer is some time after the click, on a
	// machine this slow, so the pointer waits on what it clicked.
	must(t, o.ClickAt(54, 193))
	m.RunFrames(60)
	must(t, o.ClickAt(343, 308))
	m.RunFrames(60)
	must(t, o.MoveTo(130, 110))
	m.RunFrames(30)
	drawing := Record(o, "")
	drawing.Capture(50)
	drawing.Press(true)
	drawing.Run(10, 2)
	must(t, drawing.Glide(330, 270))
	drawing.Run(10, 2)
	drawing.Press(false)
	drawing.Run(30, 2)
	must(t, album.SaveRecording(drawing, "oval", 200))

	// And a few words over it, with the letter tool, at 24 points. The
	// size is loaded from the diskette, and MacPaint throws away a click
	// made while it does, so the click waits for it.
	must(t, o.ClickAt(54, 62))
	m.RunFrames(60)
	must(t, o.ChooseFromMenu(250, 91))
	m.RunFrames(600)
	must(t, o.ClickAt(160, 90))
	m.RunFrames(60)
	must(t, o.TypeString("Hello, 1984"))
	m.RunFrames(60)
	must(t, o.MoveTo(450, 280))
	m.RunFrames(30)
	must(t, album.Screenshot(m, "painting"))
	must(t, m.Close())

	// Started again, with a folder of the host, which goes on a diskette of
	// its own in the second drive
	folder := filepath.Join(t.TempDir(), "Letters")
	must(t, os.MkdirAll(folder, 0o755))
	must(t, os.WriteFile(filepath.Join(folder, "Read Me.txt"),
		[]byte("Written on the computer of today, read on a Macintosh of 1984.\r"), 0o644))
	predate(t, filepath.Join(folder, "Read Me.txt"), folder)

	config = testConfig(t)
	config.Model = izmac.Model128K
	config.RomFile = testSmallRom
	config.Diskettes = []string{testImage(t, testWritePaintDiskette)}
	must(t, config.AddFiles([]string{folder}))
	m = buildTestMac(t, config)
	o = operator.New(m)
	must(t, o.WaitForApplication("Finder", 120))
	m.RunFrames(1800)
	must(t, o.DoubleClickAt(472, 112))
	m.RunFrames(1800)
	must(t, o.MoveTo(450, 280))
	m.RunFrames(30)
	must(t, album.Screenshot(m, "letters"))
}
