package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
crystalQuestScreenshots is Crystal Quest from its diskette, beside System 6
on the hard disk: the diskette, the title, two of the pages of instructions,
and the game playing itself, its demonstration
*/
func crystalQuestScreenshots(t *testing.T) {
	const page = "crystal-quest"
	album := NewAlbum(filepath.Join(activityImages, page))
	config := testConfig(t)
	config.DiskFiles = []string{testImage(t, testSystemSixDisk)}
	config.Diskettes = []string{testImage(t, testCrystalQuestDisk)}
	m := buildTestMac(t, config)
	o := operator.New(m)
	must(t, o.WaitForApplication("Finder", 60))
	m.RunFrames(600)
	must(t, o.DoubleClickAt(472, 105))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "diskette"))

	// The title, once its picture is drawn
	must(t, o.DoubleClickAt(126, 142))
	m.RunFrames(3000)
	must(t, album.Screenshot(m, "title"))

	// The pages of instructions, a click each: the controls, how to play,
	// and the nasties
	for _, name := range []string{"", "", "how-to-play", "nasties"} {
		o.Click()
		m.RunFrames(300)
		if name != "" {
			must(t, album.Screenshot(m, name))
		}
	}

	// Return skips the rest, to the Hall of Fame, and D starts the
	// demonstration: the first wave, from the crystals appearing, past the
	// wipe to black, to the ship at the gate
	must(t, o.PressKey("Return"))
	m.RunFrames(300)
	must(t, o.TypeKeys("D"))
	m.RunFrames(196)
	demo := Record(o, "")
	demo.Capture(100)
	demo.Run(388, 4)
	must(t, album.SaveRecording(demo, "demo", 200))
}
