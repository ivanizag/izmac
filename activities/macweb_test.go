package activities

import (
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
macWebScreenshots is MacWeb 0.98a on the Plus put on the network by the mactcp
page, reading a small site served from the host, which is what
`python3 -m http.server` serves on the reader's computer: the page, a link
followed, and back.
*/
func macWebScreenshots(t *testing.T) {
	const page = "macweb"
	album := NewAlbum(filepath.Join(activityImages, page))
	serveFolder(t, macWebSite, macWebPort)

	m := macTCPMac(t)
	installAsanteDriver(t, m, nil)
	installMacTCP(t, m, nil)
	configureMacTCP(t, m, nil)
	o := operator.New(m)

	// The two folder windows the restart opened again, closed, and MacWeb's
	// diskette in
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.InsertDiskette(0, testMacWebArchive))
	m.RunFrames(900)
	must(t, o.DoubleClickAt(472, 97))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "macweb-disk"))

	// MacWeb, which looks for the home page of 1994 as it starts
	must(t, o.DoubleClickAt(38, 90))
	runPaced(m, 3000)
	must(t, album.Screenshot(m, "started"))

	// The address of the site, typed over whatever is in the box
	must(t, o.ClickAt(360, 59))
	must(t, o.Command("A"))
	must(t, o.TypeString("http://10.0.2.2:8000/"))
	m.RunFrames(30)
	must(t, album.Screenshot(m, "address"))
	must(t, o.PressKey("Return"))
	runPaced(m, 1200)
	must(t, album.Screenshot(m, "page"))

	// The link, and back with the arrow
	must(t, o.ClickAt(359, 302))
	runPaced(m, 1200)
	must(t, album.Screenshot(m, "link"))
	must(t, o.ClickAt(97, 57))
	runPaced(m, 900)
	must(t, album.Screenshot(m, "back"))
}

const (
	// macWebSite is the site the page has the reader serve, and macWebPort
	// the port it is served on
	macWebSite = "../doc/activities/listings/macweb"
	macWebPort = 8000
)

// serveFolder serves a folder over HTTP on a port of the host's loopback, as
// `python3 -m http.server` does, until the test ends
func serveFolder(t *testing.T, folder string, port int) {
	t.Helper()
	l, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("the port %v of the host is taken: %v", port, err)
	}
	server := &http.Server{Handler: http.FileServer(http.Dir(folder))}
	go server.Serve(l)
	t.Cleanup(func() { server.Close() })
}

/*
runPaced runs the machine for some frames at the pace of the real clock, so
that the network on the host's side, which runs on it, keeps up with what
the machine asks of it
*/
func runPaced(m *izmac.Mac, frames int) {
	start := time.Now()
	for frame := 1; frame <= frames; frame++ {
		m.RunFrames(1)
		if wait := time.Until(start.Add(time.Duration(frame) * time.Second / 60)); wait > 0 {
			time.Sleep(wait)
		}
	}
}
