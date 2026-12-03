package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
zorkScreenshots is Zork I, Infocom's CP/M-80 version, on CP/M-68K for the
Macintosh Plus, run from the software disk of cpm68kmac under COM, its 8080
emulator: the opening, the first moves into the house, the game saved on the
disk and left, and restored in a new game.
*/
func zorkScreenshots(t *testing.T) {
	const page = "zork"
	album := NewAlbum(filepath.Join(activityImages, page))

	config := testConfig(t)
	must(t, config.AddFiles([]string{testCPMSoftware}))
	m := buildTestMac(t, config)
	o := operator.New(m)
	runTo(m, 1200)

	command := func(line string, frames uint64) {
		must(t, o.TypeString(line+"\n"))
		m.RunFrames(frames)
	}

	// Zork, on H:, which starts West of House
	command("H:", 120)
	command("ZORK1", 1500)
	must(t, album.Screenshot(m, "started"))

	// The mailbox, and the leaflet in it
	command("open mailbox", 400)
	command("read leaflet", 600)
	must(t, album.Screenshot(m, "leaflet"))

	// Round the house, and in by the window
	command("north", 400)
	command("east", 400)
	command("open window", 400)
	command("enter house", 600)
	must(t, album.Screenshot(m, "kitchen"))

	// Saved under the name it proposes, and the game left
	command("save", 600)
	command("", 600)
	command("", 900)
	command("quit", 400)
	command("y", 900)
	command("DIR ZORK1.*", 300)
	must(t, album.Screenshot(m, "saved"))

	// A new game, and the saved one restored into it
	command("ZORK1", 1500)
	command("restore", 600)
	command("", 600)
	command("", 900)
	command("look", 600)
	must(t, album.Screenshot(m, "restored"))
}
