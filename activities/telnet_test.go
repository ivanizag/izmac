package activities

import (
	"bufio"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
telnetScreenshots is NCSA Telnet on the Plus put on the network by the mactcp
page, talking to a program listening on a port of the host, which is what
`nc -l 2323` is on the reader's computer: what is typed at either end shows
at the other.
*/
func telnetScreenshots(t *testing.T) {
	const page = "telnet"
	album := NewAlbum(filepath.Join(activityImages, page))

	host := listenAsNetcat(t, telnetPort)

	m := macTCPMac(t)
	installAsanteDriver(t, m, nil)
	installMacTCP(t, m, nil)
	configureMacTCP(t, m, nil)
	o := operator.New(m)

	// The two folder windows the restart opened again, closed, and NCSA
	// Telnet's diskette in
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.InsertDiskette(0, testTelnetArchive))
	m.RunFrames(900)
	must(t, o.DoubleClickAt(472, 97))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "telnet-disk"))

	// The folder in it, and NCSA Telnet in the folder
	must(t, o.DoubleClickAt(38, 90))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "telnet-folder"))
	must(t, o.DoubleClickAt(38, 90))
	m.RunFrames(2400)
	must(t, album.Screenshot(m, "started"))

	// Open Connection, to the host's port
	must(t, o.Command("O"))
	m.RunFrames(300)
	must(t, o.TypeString("10.0.2.2 2323"))
	m.RunFrames(30)
	must(t, album.Screenshot(m, "open-connection"))
	must(t, o.PressKey("Return"))
	host.waitForConnection(t, m)
	m.RunFrames(600)

	// The host says hello, and the Plus answers
	host.say(t, "Hello from my computer. Who is there?")
	m.RunFrames(600)
	must(t, album.Screenshot(m, "hello"))
	must(t, o.TypeString("A Macintosh Plus, through NCSA Telnet and MacTCP.\n"))
	m.RunFrames(600)
	host.waitForLine(t, m, "A Macintosh Plus")
	host.say(t, "Welcome to the network!")
	m.RunFrames(600)
	must(t, album.Screenshot(m, "chat"))

	// Closed from the Plus, with Close in the File menu
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, album.Screenshot(m, "closing"))
	must(t, o.ClickAt(116, 177))
	host.waitForClose(t, m)
	m.RunFrames(300)
	must(t, album.Screenshot(m, "closed"))
	host.mu.Lock()
	t.Logf("what reached the host: %q", host.received.String())
	host.mu.Unlock()
}

// telnetPort is the port the host listens on, the one the page has the reader
// give netcat
const telnetPort = 2323

/*
netcatListener is what `nc -l` does on the host: it takes one connection,
prints what comes on it and sends what it is told to. The lines that come are
kept, so that the activity can wait for what it typed to arrive.
*/
type netcatListener struct {
	listener  net.Listener
	conn      chan net.Conn
	mu        sync.Mutex
	received  strings.Builder
	closed    chan struct{}
	connected net.Conn
}

func listenAsNetcat(t *testing.T, port int) *netcatListener {
	t.Helper()
	l, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("the port %v of the host is taken: %v", port, err)
	}
	n := &netcatListener{listener: l, conn: make(chan net.Conn, 1), closed: make(chan struct{})}
	t.Cleanup(func() { l.Close() })
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		n.conn <- c
		r := bufio.NewReader(c)
		buffer := make([]uint8, 1024)
		for {
			length, err := r.Read(buffer)
			n.mu.Lock()
			n.received.Write(buffer[:length])
			n.mu.Unlock()
			if err != nil {
				close(n.closed)
				return
			}
		}
	}()
	return n
}

/*
The waits run the machine while they wait: it only runs inside RunFrames, and
what is waited for is the machine doing something. A frame at a time, paced
to the real clock, so that the network on the host's side, which runs on it,
keeps up.
*/
func runWhile(t *testing.T, m *izmac.Mac, what string, waiting func() bool) {
	t.Helper()
	for frame := 0; waiting(); frame++ {
		if frame > 60*60 {
			t.Fatalf("%v did not happen in a minute of the machine", what)
		}
		m.RunFrames(1)
		time.Sleep(time.Second / 60)
	}
}

func (n *netcatListener) waitForConnection(t *testing.T, m *izmac.Mac) {
	t.Helper()
	runWhile(t, m, "the connection", func() bool {
		select {
		case c := <-n.conn:
			n.connected = c
			t.Cleanup(func() { c.Close() })
			return false
		default:
			return true
		}
	})
}

// say sends a line, as typed at netcat with the return key at the end
func (n *netcatListener) say(t *testing.T, line string) {
	t.Helper()
	if _, err := n.connected.Write([]uint8(line + "\r\n")); err != nil {
		t.Fatal(err)
	}
}

func (n *netcatListener) waitForLine(t *testing.T, m *izmac.Mac, text string) {
	t.Helper()
	runWhile(t, m, text+" reaching the host", func() bool {
		n.mu.Lock()
		defer n.mu.Unlock()
		return !strings.Contains(n.received.String(), text)
	})
}

func (n *netcatListener) waitForClose(t *testing.T, m *izmac.Mac) {
	t.Helper()
	runWhile(t, m, "the connection closing", func() bool {
		select {
		case <-n.closed:
			return false
		default:
			return true
		}
	})
}
