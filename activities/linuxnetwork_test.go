package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
linuxNetworkScreenshots is Nugget Linux started from the two diskettes of its
set with the EN/SC on the bus: the network brought up with eth-up, the router
pinged, a page of the host fetched with wget, and a line each way with nc and
the host listening.
*/
func linuxNetworkScreenshots(t *testing.T) {
	const page = "linux-network"
	album := NewAlbum(filepath.Join(activityImages, page))
	serveFolder(t, macWebSite, macWebPort)
	host := listenAsNetcat(t, telnetPort)

	m := nuggetSetMac(t, true)
	o := operator.New(m)
	must(t, album.Screenshot(m, "shell"))

	type step struct {
		command string
		name    string
		frames  int
	}
	for _, s := range []step{
		{"eth-up 10.0.2.15 10.0.2.2 10.0.2.3", "eth-up", 600},
		{"ping -c 3 10.0.2.2", "ping", 600},
		{"wget -O - http://10.0.2.2:8000/", "wget", 900},
	} {
		must(t, o.TypeString("clear\n"))
		m.RunFrames(120)
		must(t, o.TypeString(s.command+"\n"))
		runPaced(m, s.frames)
		must(t, album.Screenshot(m, s.name))
	}

	// nc to the host, which listens, and a line each way
	must(t, o.TypeString("clear\n"))
	m.RunFrames(120)
	must(t, o.TypeString("nc 10.0.2.2 2323\n"))
	host.waitForConnection(t, m)
	host.say(t, "Hello from my computer. Who is there?")
	runPaced(m, 300)
	must(t, o.TypeString("Nugget Linux, on a Macintosh Plus.\n"))
	host.waitForLine(t, m, "Nugget Linux")
	host.say(t, "Welcome to the network!")
	runPaced(m, 300)
	must(t, album.Screenshot(m, "nc"))
	must(t, o.Command("C"))
	host.waitForClose(t, m)
	runPaced(m, 120)
}

/*
nuggetSetMac is a Plus started from the two diskettes of Nugget Linux's set,
the second put in the internal drive when the loader ejects the first and
asks for it, as it asks, and run on to the shell. With the EN/SC on the bus
when network says so.
*/
func nuggetSetMac(t *testing.T, network bool) *izmac.Mac {
	t.Helper()
	config := testConfig(t)
	config.Diskettes = []string{testNuggetSetOne}
	config.RamSizeKb = 4096
	if network {
		config.Ethernet = izmac.EthernetNAT
	}
	m := buildTestMac(t, config)

	for frame := 0; m.GetDiskette(0).Image != ""; frame += 30 {
		if frame > 60*60*5 {
			t.Fatal("the first diskette was never ejected")
		}
		m.RunFrames(30)
	}
	m.RunFrames(120)
	must(t, m.InsertDiskette(0, testNuggetSetTwo))
	m.RunFrames(12000)
	return m
}
