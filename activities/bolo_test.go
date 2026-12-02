package activities

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/localtalk"
	"github.com/ivanizag/izmac/operator"
)

/*
boloScreenshots is a game of Bolo over AppleTalk between two machines with
System 7 on one LocalTalk, as two izmacs with -appletalk host are: the first
starts a game, the second finds it, joins it and sends a message, which the
first shows.

The first starts alone, and the second once the first has its address on the
network, the two a frame at a time: the second probes for an address of its
own and the first answers that the one it shares the hint for is taken, which
has to come back before the second has done probing. Once the first is in the
game it runs on a goroutine of its own, so that it goes on answering the
second, and Bolo does not take it for gone, while the second is driven.
*/
func boloScreenshots(t *testing.T) {
	const page, ada, grace = "bolo", "Ada's Mac", "Grace's Mac"
	album := NewAlbum(filepath.Join(activityImages, page))
	network := localtalk.NewNetwork()

	// The archive under the name it was downloaded with, as in archives
	archive := filepath.Join(t.TempDir(), "bolojolopak.sit")
	data, err := os.ReadFile(testBoloArchive)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(archive, data, 0o644); err != nil {
		t.Fatal(err)
	}

	machine := func() *izmac.Mac {
		config := testConfig(t)
		config.RamSizeKb = 4096
		config.AppleTalk = izmac.AppleTalkLocal
		config.PrinterPort = ""
		config.LocalTalkNetwork = network
		must(t, config.AddFiles([]string{testImage(t, testSystemSevenDisk), archive}))
		return buildTestMac(t, config)
	}
	server, client := machine(), machine()
	both := func(frames int) {
		for i := 0; i < frames; i++ {
			server.RunFrames(1)
			client.RunFrames(1)
		}
	}
	must(t, operator.New(server).WaitForApplication("Finder", 120))
	server.RunFrames(600)
	both(systemSevenBootFrames + 3000)

	// On each, the disk of the archive, the folder in it, and Bolo
	start := func(m *izmac.Mac) {
		o := operator.New(m)
		for _, at := range [][2]int{{472, 103}, {38, 95}, {38, 95}} {
			must(t, o.DoubleClickAt(at[0], at[1]))
			m.RunFrames(900)
		}
		m.RunFrames(900)
		must(t, o.ClickAt(89, 171))
		must(t, o.ClickAt(388, 212))
		m.RunFrames(900)
	}

	// The first: a new game over AppleTalk, as Ada, with the options as
	// they are
	o := operator.New(server)
	start(server)
	must(t, o.ClickAt(353, 193))
	must(t, o.TypeString("Ada"))
	server.RunFrames(60)
	must(t, album.ScreenshotOf(server, "appletalk-setup", ada))
	must(t, o.ClickAt(342, 250))
	server.RunFrames(900)
	must(t, album.ScreenshotOf(server, "game-setup", ada))
	must(t, o.ClickAt(418, 292))
	server.RunFrames(1200)
	must(t, album.ScreenshotOf(server, "ada-playing", ada))

	// The pointer out of the way of the messages, on the gauges
	must(t, o.MoveTo(480, 250))

	// From now on the first runs by itself
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				server.RunFrames(1)
			}
		}
	}()
	halt := func() {
		select {
		case <-stop:
		default:
			close(stop)
			<-stopped
		}
	}
	defer halt()

	// The second: Ada's game in the list, chosen, and joined as Grace
	o = operator.New(client)
	start(client)
	client.RunFrames(2700)
	must(t, o.ClickAt(290, 92))
	must(t, o.ClickAt(353, 193))
	must(t, o.TypeString("Grace"))
	client.RunFrames(60)
	must(t, album.ScreenshotOf(client, "join", grace))
	must(t, o.ClickAt(342, 281))
	client.RunFrames(3600)
	must(t, album.ScreenshotOf(client, "grace-playing", grace))

	// The two of them in the Players menu
	must(t, o.OpenMenu(185))
	client.RunFrames(30)
	must(t, album.ScreenshotOf(client, "players", grace))
	must(t, o.CloseMenu())
	client.RunFrames(60)

	// A message to all the players, which is Ada
	must(t, o.Command("M"))
	client.RunFrames(300)
	must(t, o.TypeString("Hello Ada!"))
	client.RunFrames(60)
	must(t, album.ScreenshotOf(client, "message", grace))
	must(t, o.PressKey("Return"))

	// And the first has it at the bottom. The two go on a frame at a time
	// while it comes, so that neither takes the other for gone, which
	// it says at the bottom too.
	halt()
	both(600)
	must(t, album.ScreenshotOf(server, "ada-message", ada))
}
