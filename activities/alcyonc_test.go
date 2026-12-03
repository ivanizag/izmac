package activities

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
alcyonCScreenshots is Alcyon C, Digital Research's C compiler for CP/M-68K,
on the Macintosh Plus, from the software disk of cpm68kmac: the example of
the drive and the steps of its SUBMIT file, the example compiled and run,
and then a program of the page's own written in MicroEMACS, compiled and run
the same way.
*/
func alcyonCScreenshots(t *testing.T) {
	const page = "alcyon-c"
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

	// The languages drive, its example and the SUBMIT file with the steps
	command("E:", 120)
	command("TYPE HELLO.C", 200)
	must(t, album.Screenshot(m, "example"))
	command("TYPE C.SUB", 200)
	must(t, album.Screenshot(m, "submit"))

	// The example compiled, a step after another, and run
	command("SUBMIT C HELLO", 3600)
	command("HELLO", 300)
	must(t, album.Screenshot(m, "hello"))

	// A program of our own, written in MicroEMACS, from D:, saved and left
	command("D:ME FIB.C", 600)
	for _, line := range strings.SplitAfter(fibonacci, "\n") {
		for i, part := range strings.Split(line, "\t") {
			if i > 0 {
				must(t, o.PressKey("Tab"))
			}
			must(t, o.TypeString(part))
		}
		m.RunFrames(10)
	}
	m.RunFrames(120)
	must(t, album.Screenshot(m, "microemacs"))
	must(t, o.Command("X"))
	must(t, o.Command("S"))
	m.RunFrames(300)
	must(t, o.Command("X"))
	must(t, o.Command("C"))
	m.RunFrames(300)

	// Compiled and run
	command("SUBMIT C FIB", 3600)
	command("FIB", 300)
	must(t, album.Screenshot(m, "fib"))
}

// fibonacci is the program the page writes, in the C of 1983
const fibonacci = `#include <stdio.h>

main()
{
	long a, b, c;
	int i;

	a = 0;
	b = 1;
	for (i = 1; i <= 32; i++) {
		printf("%2d %7ld   ", i, b);
		if (i % 4 == 0)
			printf("\n");
		c = a + b;
		a = b;
		b = c;
	}
}
`
