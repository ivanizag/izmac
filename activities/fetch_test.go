package activities

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
fetchScreenshots is Fetch 3.0.3 on the Plus put on the network by the mactcp
page, getting a file from the FTP server of the page, the ftpserver.py of its
listings, running on the host in a folder with itself and hello.txt, as on
the reader's computer. Fetch only connects to the port of FTP, which takes
privileges to listen on, so it goes through the server as a proxy on another
port, in passive mode; it is too big for a diskette, so the machine is
started again with its archive, as the reader starts izmac with it.
*/
func fetchScreenshots(t *testing.T) {
	const page = "fetch"
	album := NewAlbum(filepath.Join(activityImages, page))

	folder := t.TempDir()
	for _, name := range []string{"ftpserver.py", "hello.txt"} {
		copyFile(t, filepath.Join(fetchListings, name), filepath.Join(folder, name))
		predate(t, filepath.Join(folder, name))
	}
	server := servePython(t, filepath.Join(folder, "ftpserver.py"), folder, ftpPort)

	m := macTCPReady(t, testFetchArchive)
	o := operator.New(m)

	// The disk of the archive, and the folder in it
	must(t, o.DoubleClickAt(472, 103))
	m.RunFrames(900)
	must(t, o.DoubleClickAt(38, 95))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "fetch-folder"))

	// Fetch, which asks where to connect as it starts, cancelled
	must(t, o.DoubleClickAt(295, 95))
	runPaced(m, 1800)
	must(t, album.Screenshot(m, "started"))
	must(t, o.ClickAt(268, 237))
	m.RunFrames(300)

	// The preferences: passive mode, and the proxy
	must(t, o.ChooseFromMenu(298, 27))
	m.RunFrames(600)
	must(t, o.ClickAt(336, 58))
	m.RunFrames(300)
	must(t, o.ClickAt(79, 94))
	must(t, o.ClickAt(79, 127))
	must(t, o.ClickAt(368, 126))
	must(t, o.TypeString("10.0.2.2 "+strconv.Itoa(ftpPort)))
	m.RunFrames(60)
	must(t, album.Screenshot(m, "firewall"))
	must(t, o.PressKey("Return"))
	m.RunFrames(300)

	// A new connection, to the host, with no directory
	clear := func() {
		for i := 0; i < 20; i++ {
			must(t, o.PressKey("Backspace"))
		}
	}
	must(t, o.Command("N"))
	m.RunFrames(600)
	must(t, o.ClickAt(365, 115))
	clear()
	must(t, o.TypeString("10.0.2.2"))
	must(t, o.ClickAt(365, 205))
	clear()
	m.RunFrames(60)
	must(t, album.Screenshot(m, "new-connection"))
	must(t, o.PressKey("Return"))
	runPaced(m, 1500)
	must(t, album.Screenshot(m, "connected"))

	// hello.txt, got and saved in Fetch's folder
	must(t, o.ClickAt(150, 129))
	m.RunFrames(60)
	must(t, o.ClickAt(317, 169))
	runPaced(m, 900)
	must(t, album.Screenshot(m, "save"))
	must(t, o.PressKey("Return"))
	runPaced(m, 900)
	must(t, album.Screenshot(m, "got"))

	// Fetch quit, and the file opened from the Finder
	must(t, o.Command("Q"))
	runPaced(m, 900)
	must(t, album.Screenshot(m, "in-the-folder"))
	must(t, o.DoubleClickAt(104, 89))
	m.RunFrames(1500)
	must(t, o.MoveTo(400, 250))
	must(t, album.Screenshot(m, "hello"))
	t.Logf("what the server said:\n%v", server.output())
}

const (
	// fetchListings is where the page has the reader save the server and
	// the file it serves
	fetchListings = "../doc/activities/listings/fetch"

	// ftpPort is the port the server listens on, its own default
	ftpPort = 2121
)

/*
macTCPReady is a machine with the System 7 disk set up as the mactcp page
leaves it, the driver of the EN/SC installed and MacTCP configured, started
again with an archive beside it, as the pages after it start izmac
*/
func macTCPReady(t *testing.T, archive string) *izmac.Mac {
	t.Helper()
	disk := testImage(t, testSystemSevenDisk)
	pram := filepath.Join(t.TempDir(), "pram.bin")
	configure := func() *izmac.Configuration {
		config := testConfig(t)
		config.PramFile = pram
		config.RamSizeKb = 4096
		config.Ethernet = izmac.EthernetNAT
		config.AppleTalk = izmac.AppleTalkLocal
		config.PrinterPort = ""
		return config
	}

	config := configure()
	config.DiskFiles = []string{disk}
	config.Diskettes = []string{testAsanteInstaller}
	m := buildTestMac(t, config)
	must(t, operator.New(m).WaitForApplication("Finder", 120))
	m.RunFrames(1500)
	installAsanteDriver(t, m, nil)
	installMacTCP(t, m, nil)
	configureMacTCP(t, m, nil)

	// Shut down from the Special menu, and switched off
	must(t, operator.New(m).ChooseFromMenu(232, 139))
	m.RunFrames(1800)
	must(t, m.Close())

	config = configure()
	must(t, config.AddFiles([]string{disk, archive}))
	m = buildTestMac(t, config)
	must(t, operator.New(m).WaitForApplication("Finder", 120))
	m.RunFrames(1500)
	return m
}

// copyFile copies a file of the repository to where a test serves it from
func copyFile(t *testing.T, from string, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

/*
pythonServer is one of the servers of the listings running on the host, as
the reader runs it, with what it prints kept
*/
type pythonServer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (p *pythonServer) Write(data []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.buffer.Write(data)
}

func (p *pythonServer) output() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.buffer.String()
}

/*
servePython runs a server of the listings with python3 on a folder and a
port, until the test ends, and waits for it to listen
*/
func servePython(t *testing.T, script string, folder string, port int) *pythonServer {
	t.Helper()
	server := &pythonServer{}
	cmd := exec.Command("python3", script, folder, strconv.Itoa(port))
	cmd.Stdout = server
	cmd.Stderr = server
	if err := cmd.Start(); err != nil {
		t.Fatalf("python3 is needed for the server of the page: %v", err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	for try := 0; ; try++ {
		conn, err := net.Dial("tcp4", address)
		if err == nil {
			conn.Close()
			break
		}
		if try == 100 {
			t.Fatalf("the server did not listen on %v: %v\n%v", address, err, server.output())
		}
		time.Sleep(50 * time.Millisecond)
	}
	return server
}
