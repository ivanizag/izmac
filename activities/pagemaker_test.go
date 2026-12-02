package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
pageMakerScreenshots is PageMaker 1.2 from its two diskettes, given as the zip
they were downloaded in: a page of two columns made with the story and the
graphic of its Quick Tour, seen as it will print, and printed on the
ImageWriter
*/
func pageMakerScreenshots(t *testing.T) {
	const page = "pagemaker"
	album := NewAlbum(filepath.Join(activityImages, page))
	config := testConfig(t)
	config.Printer = izmac.PrinterImageWriter
	config.PrinterFile = filepath.Join(t.TempDir(), "page")
	must(t, config.AddFiles([]string{testPageMakerArchive}))
	m := buildTestMac(t, config)
	o := operator.New(m)
	must(t, o.WaitForApplication("Finder", 60))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "diskettes"))

	// PageMaker, and a new publication of the size it proposes
	must(t, o.DoubleClickAt(83, 150))
	must(t, o.WaitForApplication("PageMaker", 60))
	m.RunFrames(1200)
	must(t, o.ChooseFromMenu(16, 28))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "about"))
	must(t, o.ClickAt(403, 84))
	m.RunFrames(300)
	must(t, o.ChooseFromMenu(56, 28))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "page-setup"))
	must(t, o.PressKey("Return"))
	m.RunFrames(900)

	// Two columns, from the guides of the Tools menu
	must(t, o.ChooseFromMenu(136, 123))
	m.RunFrames(600)
	must(t, o.TypeString("2"))
	must(t, o.PressKey("Return"))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "columns"))

	// The story placed, Place opened with Command-D, at the top of the first
	// column
	must(t, o.Command("D"))
	m.RunFrames(600)
	must(t, o.ClickAt(120, 157))
	m.RunFrames(60)
	must(t, album.Screenshot(m, "place"))
	must(t, o.ClickAt(291, 187))
	m.RunFrames(600)
	must(t, o.ClickAt(185, 80))
	m.RunFrames(1200)
	must(t, album.Screenshot(m, "story"))

	// The graphic, at the top of the second
	must(t, o.Command("D"))
	m.RunFrames(600)
	must(t, o.ClickAt(120, 141))
	must(t, o.ClickAt(291, 187))
	m.RunFrames(600)
	must(t, o.ClickAt(265, 80))
	m.RunFrames(1200)
	must(t, album.Screenshot(m, "graphic"))

	// Actual size, and back to the whole page
	must(t, o.Command("A"))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "actual-size"))
	must(t, o.Command("F"))
	m.RunFrames(900)

	// The ImageWriter in the Chooser, which chooses it by itself as it
	// opens, and says to look at the page setup again
	must(t, o.ChooseFromMenu(16, 91))
	m.RunFrames(900)
	must(t, o.ClickAt(149, 199))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "chooser"))
	must(t, o.ClickAt(113, 90))
	m.RunFrames(300)

	// Printed, as the dialog proposes
	must(t, o.ChooseFromMenu(56, 187))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "print"))
	must(t, o.PressKey("Return"))
	printed := waitForPages(t, m, config.PrinterFile, 0)
	must(t, album.KeepPrintedPage(printed[0], "printed-page"))
}
