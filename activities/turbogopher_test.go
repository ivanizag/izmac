package activities

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ivanizag/izmac/operator"
)

/*
turboGopherScreenshots is TurboGopher 1.0.5 on the Plus put on the network by
the mactcp page, reading the Gopher server of the page, the gopherserver.py
of its listings, running on the host in a folder with itself, a document and
a folder with another, as on the reader's computer: the menu of the server,
a document, the menu of the folder, and its document.
*/
func turboGopherScreenshots(t *testing.T) {
	const page = "turbogopher"
	album := NewAlbum(filepath.Join(activityImages, page))

	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, "Macintosh"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gopherserver.py", "Welcome.txt", "Macintosh/Plus.txt"} {
		copyFile(t, filepath.Join(gopherListings, name), filepath.Join(folder, name))
	}
	predate(t, filepath.Join(folder, "gopherserver.py"), filepath.Join(folder, "Welcome.txt"),
		filepath.Join(folder, "Macintosh", "Plus.txt"), filepath.Join(folder, "Macintosh"))
	server := servePython(t, filepath.Join(folder, "gopherserver.py"), folder, gopherPort)

	m := macTCPMac(t)
	installAsanteDriver(t, m, nil)
	installMacTCP(t, m, nil)
	configureMacTCP(t, m, nil)
	o := operator.New(m)

	// The two folder windows the restart opened again, closed, and
	// TurboGopher's diskette in
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.InsertDiskette(0, testTurboGopherArchive))
	m.RunFrames(900)
	must(t, o.DoubleClickAt(472, 97))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "diskette"))

	// TurboGopher, opened from the File menu, which looks for the Gopher of
	// the University of Minnesota as it starts
	must(t, o.ClickAt(40, 106))
	m.RunFrames(60)
	must(t, o.Command("O"))
	runPaced(m, 4800)
	must(t, album.Screenshot(m, "started"))

	// Another Gopher, the server of the page
	must(t, o.ChooseFromMenu(50, 43))
	m.RunFrames(300)
	must(t, o.TypeString("10.0.2.2"))
	must(t, o.PressKey("Tab"))
	must(t, o.TypeString(strconv.Itoa(gopherPort)))
	m.RunFrames(60)
	must(t, album.Screenshot(m, "another-gopher"))
	must(t, o.PressKey("Return"))
	runPaced(m, 600)
	must(t, album.Screenshot(m, "menu"))

	// The document Welcome
	must(t, o.DoubleClickAt(70, 109))
	runPaced(m, 600)
	must(t, o.MoveTo(480, 250))
	must(t, album.Screenshot(m, "welcome"))

	// Closed, and the folder Macintosh, a menu of its own, chosen and
	// opened with Return: a double click on it only chooses it
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.ClickAt(70, 93))
	m.RunFrames(60)
	must(t, o.PressKey("Return"))
	runPaced(m, 600)
	must(t, album.Screenshot(m, "macintosh"))

	// And its document, Plus, opened the same way
	must(t, o.ClickAt(40, 77))
	m.RunFrames(60)
	must(t, o.PressKey("Return"))
	runPaced(m, 600)
	must(t, o.MoveTo(480, 250))
	must(t, album.Screenshot(m, "plus"))
	t.Logf("what the server said:\n%v", server.output())
}

const (
	// gopherListings is where the page has the reader save the server and
	// what it serves
	gopherListings = "../doc/activities/listings/gopher"

	// gopherPort is the port the server listens on, its own default
	gopherPort = 7070
)
