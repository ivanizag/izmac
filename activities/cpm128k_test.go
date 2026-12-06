package activities

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
cpm128KScreenshots is CP/M-68K on the Macintosh 128K, from the 400K boot
diskette of cpm68kmac v1.1: the start recorded, the files and the room on the
diskette, a blank diskette in the external drive made a CP/M disk with INIT,
a file written on it in ED, a program copied to it with PIP and run from it.
*/
func cpm128KScreenshots(t *testing.T) {
	const page = "cpm-128k"
	album := NewAlbum(filepath.Join(activityImages, page))

	blank := filepath.Join(t.TempDir(), "data.dsk")
	must(t, os.WriteFile(blank, make([]uint8, 400*1024), 0o644))

	config := testConfig(t)
	config.Model = izmac.Model128K
	config.RomFile = testSmallRom
	config.Diskettes = []string{testImage(t, testCPM400Diskette)}
	m := buildTestMac(t, config)
	o := operator.New(m)

	// The start, from the happy Macintosh to the prompt
	runTo(m, 160)
	starting := Record(o, "")
	for m.GetFrames() < 460 {
		m.RunFrames(6)
		starting.Capture(10)
	}
	must(t, album.SaveRecording(starting, "starting", 300))

	command := func(line string, frames uint64) {
		must(t, o.TypeString(line+"\n"))
		m.RunFrames(frames)
	}

	// What is on the diskette, and the room left on it
	command("DIR", 300)
	command("STAT", 300)
	must(t, album.Screenshot(m, "dir"))

	// A blank diskette in the external drive, drive B:, made a CP/M disk
	must(t, o.InsertDiskette(1, blank))
	m.RunFrames(120)
	command("INIT B:", 600)
	command("Y", 600)
	command("STAT B:", 300)
	must(t, album.Screenshot(m, "init"))

	// A file written on it in ED: i to insert, Control-Z to stop, which
	// clears the screen too, and E to save
	command("ED B:HELLO.TXT", 400)
	command("i", 60)
	must(t, o.TypeString("Hello from CP/M-68K\non a Macintosh 128K.\n"))
	m.RunFrames(60)
	must(t, album.Screenshot(m, "ed"))
	must(t, o.Command("Z"))
	m.RunFrames(60)
	command("e", 600)

	// STAT copied to it with PIP, and run from it
	command("PIP B:=STAT.68K", 900)
	command("B:", 200)
	command("DIR", 300)
	command("TYPE HELLO.TXT", 300)
	command("STAT", 400)
	must(t, album.Screenshot(m, "drive-b"))
}
