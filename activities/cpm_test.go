package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
cpmScreenshots is CP/M-68K for the Macintosh Plus started from its boot
diskette, which never loads the System: the start recorded, the files of the
diskette, the free space, a file written in ED, typed, copied with PIP and
erased, and SETUP. CP/M reads the keyboard and writes the screen itself, so
nothing waits on anything but the machine, and fixed waits are enough.
*/
func cpmScreenshots(t *testing.T) {
	const page = "cpm"
	album := NewAlbum(filepath.Join(activityImages, page))

	config := testConfig(t)
	config.Diskettes = []string{testImage(t, testCPMDiskette)}
	m := buildTestMac(t, config)
	o := operator.New(m)

	// The start, from the question-mark disk to the prompt: the ROM reads
	// the boot blocks of the diskette, and they read CP/M from it
	runTo(m, 520)
	starting := Record(o, "")
	recordTo := func(frame uint64) {
		for m.GetFrames() < frame {
			m.RunFrames(6)
			starting.Capture(10)
		}
	}
	recordTo(720)
	must(t, album.SaveRecording(starting, "starting", 300))

	command := func(line string, frames uint64) {
		must(t, o.TypeString(line+"\n"))
		m.RunFrames(frames)
	}

	// What is on the diskette, and how much room is left on it
	command("DIR", 300)
	must(t, album.Screenshot(m, "dir"))
	command("STAT", 300)
	must(t, album.Screenshot(m, "stat"))

	// A file of two lines written in ED, the line editor: i to insert,
	// pictured before Control-Z ends the insert, which the console takes
	// as clear the screen too, and E to save and leave
	command("ED HELLO.TXT", 300)
	command("i", 60)
	must(t, o.TypeString("Hello from CP/M-68K\non a Macintosh Plus.\n"))
	m.RunFrames(60)
	must(t, album.Screenshot(m, "ed"))
	must(t, o.Command("Z"))
	m.RunFrames(60)
	command("e", 400)

	// The file typed, copied with PIP, and the copy erased
	command("TYPE HELLO.TXT", 200)
	command("PIP COPY.TXT=HELLO.TXT", 400)
	command("DIR *.TXT", 200)
	must(t, album.Screenshot(m, "pip"))
	command("ERA COPY.TXT", 300)
	command("DIR *.TXT", 200)
	must(t, album.Screenshot(m, "era"))

	// SETUP, left as it was
	command("SETUP", 400)
	must(t, album.Screenshot(m, "setup"))
	command("Q", 300)
}
