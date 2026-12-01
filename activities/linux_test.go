package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
linuxScreenshots is Nugget Linux started from its single diskette: the loader
reading it and unpacking the kernel, the kernel starting, and a look around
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

	// The loader reading the diskette, then unpacking the kernel
	runTo(m, 2500)
	must(t, album.Screenshot(m, "loading"))
	runTo(m, 5000)
	must(t, album.Screenshot(m, "unpacking"))

	// The kernel starting, and the shell
	runTo(m, 7000)
	must(t, album.Screenshot(m, "kernel"))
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
