package activities

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
wordStarScreenshots is WordStar 3.0 on CP/M-68K for the Macintosh Plus, run
from the software disk of cpm68kmac under COM, its 8080 emulator: WordStar
started, a letter typed and wrapped as it goes, saved, and printed on the
ImageWriter on the printer port, where CP/M's LIST device goes. The 8080 is
emulated on the 68000, and WordStar takes keys slowly, so the letter is
typed a word at a time.
*/
func wordStarScreenshots(t *testing.T) {
	const page = "wordstar"
	album := NewAlbum(filepath.Join(activityImages, page))

	config := testConfig(t)
	config.Printer = izmac.PrinterImageWriter
	config.PrinterFile = filepath.Join(t.TempDir(), "page")
	must(t, config.AddFiles([]string{testCPMSoftware}))
	m := buildTestMac(t, config)
	o := operator.New(m)

	// CP/M started from the software disk, with its drives
	runTo(m, 1200)
	must(t, album.Screenshot(m, "drives"))

	// WordStar, on G:
	must(t, o.TypeString("G:\n"))
	m.RunFrames(120)
	must(t, o.TypeString("WS\n"))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "started"))

	// D for a document, LETTER.TXT, and the letter typed into it, the
	// lines wrapped and justified as they fill
	must(t, o.TypeString("D"))
	m.RunFrames(300)
	must(t, o.TypeString("LETTER.TXT\n"))
	m.RunFrames(1500)
	must(t, o.TypeString("Dear Grace,\n"))
	m.RunFrames(300)
	must(t, o.TypeString("\n"))
	m.RunFrames(200)
	typing := Record(o, "")
	typing.Capture(50)
	for _, word := range strings.Fields(letter) {
		must(t, o.TypeString(word+" "))
		m.RunFrames(40)
		typing.Capture(15)
	}
	must(t, o.TypeString("\n\nAda\n"))
	m.RunFrames(600)
	typing.Capture(15)
	must(t, album.SaveRecording(typing, "typing", 300))
	must(t, album.Screenshot(m, "letter"))

	// Saved with ^K D, back to the menu with no file open
	must(t, o.Command("K"))
	m.RunFrames(200)
	must(t, o.TypeString("D"))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "saved"))

	// Printed with P, every question answered with Return as WordStar
	// proposes, the last of them the printer ready
	must(t, o.TypeString("P"))
	m.RunFrames(300)
	must(t, o.TypeString("LETTER.TXT\n"))
	m.RunFrames(600)
	for i := 0; i < 6; i++ {
		must(t, o.PressKey("Return"))
		m.RunFrames(300)
	}
	must(t, album.Screenshot(m, "print"))
	must(t, o.PressKey("Return"))
	printed := waitForPages(t, m, config.PrinterFile, 0)
	must(t, album.KeepPrintedPage(printed[0], "printed-page"))
}

// letter is the paragraph of the letter typed in WordStar
const letter = "WordStar was the word processor of CP/M. It wraps the lines " +
	"as they are typed, and every command is a Control key, under the " +
	"fingers of a typist."
