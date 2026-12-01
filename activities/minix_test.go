package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
minixScreenshots is MacMinix, MINIX 1.5 for the Macintosh, started from System
6 with the archive it is published in, which izmac unpacks onto a disk of its
own: MacBoot launched and MINIX booting to its login, its About box, Option
made Control in
its configuration and MINIX started again, a look around as root,
a program in C written, compiled and run, and back to the Finder.
*/
func minixScreenshots(t *testing.T) {
	const page = "minix"
	album := NewAlbum(filepath.Join(activityImages, page))

	config := testConfig(t)
	config.RamSizeKb = 4096
	must(t, config.AddFiles([]string{testImage(t, testSystemSixDisk), testMacMinixArchive}))
	m := buildTestMac(t, config)
	o := operator.New(m)
	must(t, o.WaitForApplication("Finder", 120))
	m.RunFrames(600)

	// The disk izmac unpacked the archive onto, opened
	must(t, o.DoubleClickAt(471, 116))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "disk"))

	// MacBoot, and MINIX booting to its login, at its own speed
	must(t, o.MoveTo(185, 126))
	m.RunFrames(30)
	booting := Record(o, "")
	booting.Capture(50)
	booting.DoubleClick()
	booting.Run(1500, 6)
	must(t, album.SaveRecording(booting, "booting", 300))

	// Option as Control, in the configuration, which MacBoot keeps and MINIX
	// reads as it starts: so MINIX is quit, before anything was written, and
	// started again
	must(t, o.ChooseFromMenu(53, 27))
	m.RunFrames(300)
	must(t, o.ClickAt(169, 207))
	m.RunFrames(60)
	must(t, album.Screenshot(m, "configuration"))
	must(t, o.ClickAt(224, 265))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "restart"))
	must(t, o.ClickAt(151, 199))
	m.RunFrames(120)
	must(t, o.ChooseFromMenu(53, 108))
	m.RunFrames(900)
	must(t, o.DoubleClickAt(185, 126))
	m.RunFrames(1500)

	// About MacMINIX, in the Apple menu
	must(t, o.ChooseFromMenu(23, 28))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "about"))
	must(t, o.ClickAt(235, 299))
	m.RunFrames(120)

	// root, with the password of the manual
	must(t, o.TypeString("root\n"))
	m.RunFrames(300)
	must(t, o.TypeString("Geheim\n"))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "login"))

	type look struct{ command, name string }
	for _, l := range []look{
		{"ls -l /", "ls"},
		{"ps -ax", "ps"},
		{"df", "df"},
	} {
		must(t, o.TypeString("clr\n"))
		m.RunFrames(120)
		must(t, o.TypeString(l.command+"\n"))
		m.RunFrames(900)
		must(t, album.Screenshot(m, l.name))
	}

	// A program in C, typed into a file with cat and ended with Control-D,
	// which is Option-D on a keyboard with no Control key
	must(t, o.TypeString("clr\n"))
	m.RunFrames(120)
	must(t, o.TypeString("cd /tmp\ncat > hello.c\n"))
	m.RunFrames(120)
	must(t, o.TypeString("main()\n{\n\tprintf(\"Hello from MINIX\\n\");\n}\n"))
	must(t, o.TypeKeys("Option+D"))
	m.RunFrames(300)
	must(t, o.TypeString("cc -o hello hello.c\n"))
	m.RunFrames(1500)
	must(t, o.TypeString("./hello\n"))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "hello"))

	// sync, and Quit from the File menu, back to the Finder
	must(t, o.TypeString("sync\n"))
	m.RunFrames(300)
	must(t, o.ChooseFromMenu(53, 108))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "quit"))
}
