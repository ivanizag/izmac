package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/operator"
)

/*
nuggetDesktopScreenshots is the desktop of Nugget Linux, started from the
shell of its two-diskette set: the Apps menu, Terminal, NugMon and Doubles,
and the desktop quit from its triangle menu.
*/
func nuggetDesktopScreenshots(t *testing.T) {
	const page = "nugget-desktop"
	album := NewAlbum(filepath.Join(activityImages, page))

	m := nuggetSetMac(t, false)
	o := operator.New(m)
	must(t, o.TypeString("desktop\n"))
	m.RunFrames(4000)
	must(t, album.Screenshot(m, "desktop"))

	p := newLinuxPointer(m)
	p.moveTo(60, 10)
	p.press()
	m.RunFrames(60)
	must(t, album.Screenshot(m, "apps-menu"))

	// Terminal, from the menu, and a command in it
	p.moveTo(60, 156)
	p.release()
	m.RunFrames(1500)
	must(t, o.TypeString("uname -a\n"))
	m.RunFrames(600)
	must(t, album.Screenshot(m, "terminal"))

	// NugMon, from the menu too
	p.chooseFromMenu(60, 140)
	m.RunFrames(1500)
	must(t, album.Screenshot(m, "nugmon"))

	// Doubles, and a few moves with the arrow keys
	p.chooseFromMenu(60, 44)
	m.RunFrames(1500)
	must(t, album.Screenshot(m, "doubles"))
	for _, key := range []string{"Left", "Up", "Right", "Down", "Left", "Up"} {
		must(t, o.PressKey(key))
		m.RunFrames(120)
	}
	must(t, album.Screenshot(m, "doubles-played"))

	// The triangle menu, and About Nugget Linux in it
	p.moveTo(20, 10)
	p.press()
	m.RunFrames(60)
	must(t, album.Screenshot(m, "triangle-menu"))
	p.moveTo(20, 29)
	p.m.RunFrames(10)
	p.release()
	m.RunFrames(900)
	must(t, album.Screenshot(m, "about"))

	// OK, and Quit Desktop, back to the shell
	p.moveTo(440, 280)
	p.click()
	m.RunFrames(300)
	p.chooseFromMenu(20, 108)
	m.RunFrames(1500)
	must(t, album.Screenshot(m, "quit"))
}

// chooseFromMenu pulls a menu down by its title on the menu bar and lets go
// on an item of it
func (p *linuxPointer) chooseFromMenu(titleH, itemV int) {
	p.moveTo(titleH, 10)
	p.press()
	p.m.RunFrames(30)
	p.moveTo(titleH, itemV)
	p.m.RunFrames(10)
	p.release()
}

/*
linuxPointer moves the mouse of a machine running Linux, where the operator
cannot: it reads where the pointer is from the low memory of the Macintosh
System, and Linux keeps its own. So the position is kept here instead, by
dead reckoning. The pointer is pushed far into the top left corner, where
the desktop holds it at 0,0, and from there moved a pixel a frame, which is
slow enough that the desktop's acceleration leaves it a pixel.
*/
type linuxPointer struct {
	m    *izmac.Mac
	h, v int
}

func newLinuxPointer(m *izmac.Mac) *linuxPointer {
	p := &linuxPointer{m: m}
	p.home()
	return p
}

// home pushes the pointer into the top left corner
func (p *linuxPointer) home() {
	for i := 0; i < 10; i++ {
		p.m.MoveMouse(-100, -100)
		p.m.RunFrames(6)
	}
	p.m.RunFrames(60)
	p.h, p.v = 0, 0
}

// moveTo moves the pointer to a place on the screen, a pixel a frame
func (p *linuxPointer) moveTo(h, v int) {
	for p.h != h || p.v != v {
		dh, dv := sign(h-p.h), sign(v-p.v)
		p.m.MoveMouse(dh, dv)
		p.h += dh
		p.v += dv
		p.m.RunFrames(1)
	}
	p.m.RunFrames(10)
}

func (p *linuxPointer) press() {
	p.m.SetMouseButton(true)
	p.m.RunFrames(10)
}

func (p *linuxPointer) release() {
	p.m.SetMouseButton(false)
	p.m.RunFrames(10)
}

// click presses and releases the button where the pointer is
func (p *linuxPointer) click() {
	p.press()
	p.release()
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
