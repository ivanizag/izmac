package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
macTCPScreenshots is a Macintosh Plus put on Ethernet: System 7.1 on a hard
disk with the Asante EN/SC on the bus, Asante's driver installed from its
installer, MacTCP put in the System Folder and set up by hand, and the router
pinged with MacTCP Ping.
*/
func macTCPScreenshots(t *testing.T) {
	const page = "mactcp"
	album := NewAlbum(filepath.Join(activityImages, page))
	m := macTCPMac(t)

	installAsanteDriver(t, m, album)
	installMacTCP(t, m, album)
	configureMacTCP(t, m, album)
	pingTheRouter(t, m, album)
}

/*
macTCPMac is the machine of the network activities: System 7.1 on the hard
disk, four megabytes, and the EN/SC on the bus, on izmac's network.
AppleTalk is on as well: the control panel of MacTCP takes for granted that
it is, and with it off the Finder stops with an address error when the
panel is closed after a change, as it would on a real Plus.
*/
func macTCPMac(t *testing.T) *izmac.Mac {
	t.Helper()
	config := testConfig(t)
	config.DiskFiles = []string{testImage(t, testSystemSevenDisk)}
	config.Diskettes = []string{testAsanteInstaller}
	config.RamSizeKb = 4096
	config.Ethernet = izmac.EthernetNAT
	config.AppleTalk = izmac.AppleTalkLocal
	config.PrinterPort = ""
	m := buildTestMac(t, config)
	must(t, operator.New(m).WaitForApplication("Finder", 120))
	m.RunFrames(1500)
	return m
}

/*
installAsanteDriver runs Asante's installer from its diskette: the Easy
Install refused for the newer AppleTalk of System 7, the EN/SC software alone
chosen from Customize, and the machine restarted. Album may be nil, for the
activities that only need the driver in.
*/
func installAsanteDriver(t *testing.T, m *izmac.Mac, album *Album) {
	t.Helper()
	shoot := func(name string) {
		if album != nil {
			must(t, album.Screenshot(m, name))
		}
	}
	o := operator.New(m)

	shoot("desktop")
	must(t, o.DoubleClickAt(472, 97))
	m.RunFrames(600)
	shoot("installer-disk")

	must(t, o.DoubleClickAt(237, 265))
	m.RunFrames(3000)
	shoot("welcome")
	must(t, o.ClickAt(432, 317))
	m.RunFrames(900)
	shoot("easy-install")

	// Customize, and the list scrolled down to the EN/SC software alone
	must(t, o.ClickAt(423, 285))
	m.RunFrames(600)
	must(t, o.MoveTo(329, 181))
	for i := 0; i < 5; i++ {
		o.Click()
		m.RunFrames(30)
	}
	must(t, o.ClickAt(150, 180))
	m.RunFrames(60)
	shoot("customize")

	must(t, o.ClickAt(418, 90))
	m.RunFrames(3000)
	shoot("installed")

	// Restarted, back in the Finder with the driver in
	must(t, o.ClickAt(387, 234))
	m.RunFrames(600)
	must(t, o.WaitForApplication("Finder", 120))
	m.RunFrames(1500)
}

/*
installMacTCP puts MacTCP in the System Folder from its diskette: the
installer's diskette put away in the Trash, MacTCP's dropped on the window,
and the control panel dragged to the System Folder, which puts it in Control
Panels.
*/
func installMacTCP(t *testing.T, m *izmac.Mac, album *Album) {
	t.Helper()
	shoot := func(name string) {
		if album != nil {
			must(t, album.Screenshot(m, name))
		}
	}
	o := operator.New(m)

	must(t, o.InsertDiskette(0, testImage(t, testMacTCPDiskette)))
	m.RunFrames(900)

	// Its window, and the hard disk's in front of it
	must(t, o.DoubleClickAt(472, 97))
	m.RunFrames(600)
	shoot("mactcp-disk")
	must(t, o.DoubleClickAt(470, 52))
	m.RunFrames(600)
	shoot("hard-disk")

	// The diskette's window brought forward by its title, and dragged out of
	// the way of the System Folder
	must(t, o.ClickAt(60, 23))
	m.RunFrames(60)
	must(t, o.Drag(60, 23, 340, 212))
	m.RunFrames(300)
	shoot("arranged")

	// MacTCP onto the System Folder, and into Control Panels
	must(t, o.Drag(298, 262, 38, 92))
	m.RunFrames(900)
	shoot("control-panels-question")
	must(t, o.ClickAt(398, 160))
	m.RunFrames(1200)
	shoot("copied")

}

/*
configureMacTCP sets MacTCP up for izmac's network, by hand: the Ethernet,
the address obtained manually, the router as the gateway and its name server
as the default one, the address of the machine, and a restart for MacTCP to
take it.
*/
func configureMacTCP(t *testing.T, m *izmac.Mac, album *Album) {
	t.Helper()
	shoot := func(name string) {
		if album != nil {
			must(t, album.Screenshot(m, name))
		}
	}
	o := operator.New(m)
	clear := func() {
		for i := 0; i < 10; i++ {
			must(t, o.PressKey("Backspace"))
		}
	}

	must(t, o.DoubleClickAt(38, 92))
	m.RunFrames(600)
	must(t, o.DoubleClickAt(39, 146))
	m.RunFrames(600)
	shoot("control-panels")
	must(t, o.DoubleClickAt(168, 92))
	m.RunFrames(900)
	shoot("mactcp-panel")

	// The Ethernet, and More... for how the address is had
	must(t, o.ClickAt(262, 78))
	m.RunFrames(300)
	must(t, o.ClickAt(213, 293))
	m.RunFrames(900)
	shoot("more")

	must(t, o.ClickAt(62, 57))
	m.RunFrames(60)
	must(t, o.ClickAt(172, 243))
	clear()
	must(t, o.TypeString("10.0.2.2"))
	must(t, o.ClickAt(255, 276))
	must(t, o.TypeString("."))
	must(t, o.ClickAt(405, 276))
	clear()
	must(t, o.TypeString("10.0.2.3"))
	must(t, o.ClickAt(431, 276))
	m.RunFrames(60)
	shoot("more-filled")

	// Back in the control panel, the address of the machine
	must(t, o.ClickAt(75, 311))
	m.RunFrames(600)
	must(t, o.ClickAt(284, 221))
	clear()
	must(t, o.TypeString("10.0.2.15"))
	m.RunFrames(60)
	shoot("address")

	// Closed, which MacTCP says needs a restart, and the machine restarted
	// from the Special menu
	must(t, o.ClickAt(113, 50))
	m.RunFrames(900)
	shoot("restart-needed")
	must(t, o.ClickAt(264, 180))
	m.RunFrames(300)
	must(t, o.ChooseFromMenu(232, 123))
	m.RunFrames(600)
	must(t, o.WaitForApplication("Finder", 120))
	m.RunFrames(1500)
}

/*
pingTheRouter gets MacTCP Ping out of its self-extracting archive onto the
hard disk, and pings the router with it, which answers for izmac's network
*/
func pingTheRouter(t *testing.T, m *izmac.Mac, album *Album) {
	t.Helper()
	o := operator.New(m)

	// The two folders the restart opened again, closed
	must(t, o.Command("W"))
	m.RunFrames(300)
	must(t, o.Command("W"))
	m.RunFrames(300)

	must(t, o.InsertDiskette(0, testMacTCPPing))
	m.RunFrames(900)
	must(t, o.DoubleClickAt(472, 97))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "ping-window"))

	// MacTCP Ping, the router's address, and five pings
	must(t, o.DoubleClickAt(40, 92))
	m.RunFrames(2400)
	must(t, album.Screenshot(m, "ping-started"))
	must(t, o.ClickAt(310, 70))
	must(t, o.TypeString("10.0.2.2"))
	must(t, o.ClickAt(339, 308))
	m.RunFrames(900)
	must(t, album.Screenshot(m, "pinged"))
}
