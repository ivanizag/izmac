package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
linuxScreenshots is Nugget Linux started from its single diskette: a
recording of the loader reading it and unpacking the kernel, and of the
kernel starting, and a look around
the shell with Nugget's fetch, free, ps and ls. Nothing in it waits on the
host, so the frames below are where each thing is on every run.
*/
func linuxScreenshots(t *testing.T) {
	const page = "linux"
	album := NewAlbum(filepath.Join(activityImages, page))

	config := testConfig(t)
	config.Diskettes = []string{testNuggetDiskette}
	config.RamSizeKb = 4096
	m := buildTestMac(t, config)
	o := operator.New(m)

	// The start, from the loader to the last of the kernel's messages, before
	// it clears the screen for the shell. Past the memory test, which leaves
	// the screen black for 25 seconds. The loader reads the diskette for
	// half a minute, recorded at five times the speed, and unpacks the kernel
	// for most of another, at ten times; the kernel's messages, a dozen
	// seconds of them, at their own speed.
	runTo(m, 1530)
	starting := Record(o, "")
	recordTo := func(frame uint64, every uint64, delay int) {
		for m.GetFrames() < frame {
			m.RunFrames(every)
			starting.Capture(delay)
		}
	}
	recordTo(3480, 30, 10)
	recordTo(6630, 60, 10)
	recordTo(7230, 30, 10)
	recordTo(7860, 6, 10)
	must(t, album.SaveRecording(starting, "starting", 300))

	runTo(m, 9000)
	must(t, album.Screenshot(m, "shell"))

	type look struct{ command, name string }
	for _, l := range []look{
		{"fetch", "fetch"},
		{"free", "free"},
		{"ps", "ps"},
		{"ls /; ls /bin", "ls"},
	} {
		must(t, o.TypeString("clear\n"))
		m.RunFrames(120)
		must(t, o.TypeString(l.command+"\n"))
		m.RunFrames(600)
		must(t, album.Screenshot(m, l.name))
	}
}

// runTo runs the machine until it has run a number of frames since it was
// switched on
func runTo(m *izmac.Mac, frame uint64) {
	if now := m.GetFrames(); now < frame {
		m.RunFrames(frame - now)
	}
}
