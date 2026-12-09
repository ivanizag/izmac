package main

import (
	"image/color"
	"math"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/frontend/keylayout"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

/*
A drawing of the keyboard of the machine under its screen, with the keys where
they are on the real one, to be clicked on.

It is the keyboard the model came with: the M0110A of the Plus, with the keypad
and the arrows built in, or the M0110 of the 128K, the 512K and the 512Ke,
which has neither and has an Enter key beside the space bar instead.

A key goes down when it is clicked and comes up when the button is let go, so
holding it repeats as the real one does. Shift, option and command could not
be held while clicking something else, so a click leaves them down until the
next key that is not one of them has come up, and a click on them again lets
them go. Caps lock stays down until it is clicked again: the real key latches
the same way.

Keys held on the keyboard of the host are drawn down as well, so it shows
which key of the Macintosh a key of the host is.
*/
type keyboardDiagram struct {
	m        *izmac.Mac
	keyboard *ebitenKeyboard
	face     *text.GoTextFace

	keys  []keylayout.Key
	codes map[string]uint8

	shown bool

	// top is where the diagram starts, the bottom of the screen of the
	// machine, and width and height its size, in the pixels of the screen
	top    int
	width  int
	height int

	// originX and originY are where the keys start, unit the size of a key
	originX float64
	originY float64
	unit    float64

	// clicked is the key the button is holding down, or -1
	clicked int

	// latched are the modifiers left down by a click, by name
	latched map[string]bool
}

const (
	diagramMargin   = 10
	diagramTextSize = 7.5
)

var (
	diagramCaseColor   = color.RGBA{0xc9, 0xc3, 0xb2, 0xff}
	diagramBorderColor = color.RGBA{0x5a, 0x55, 0x4c, 0xff}
	diagramKeyColor    = color.RGBA{0xee, 0xea, 0xde, 0xff}
	diagramDownColor   = color.RGBA{0x3a, 0x37, 0x32, 0xff}
	diagramLabelColor  = color.RGBA{0x20, 0x1e, 0x1b, 0xff}
	diagramDownLabel   = color.RGBA{0xf4, 0xf1, 0xe8, 0xff}
)

// diagramModifiers are the keys a click leaves down, true for the ones that
// let go on their own once another key has been typed
var diagramModifiers = map[string]bool{
	"Shift": true, "Option": true, "Command": true, "CapsLock": false,
}

func newKeyboardDiagram(m *izmac.Mac, keyboard *ebitenKeyboard, face *text.GoTextFace) *keyboardDiagram {
	size := m.GetImage().Bounds().Size()

	keys := keylayout.M0110()
	if m.HasKeypad() {
		keys = keylayout.M0110A()
	}

	d := &keyboardDiagram{
		m:        m,
		keyboard: keyboard,
		face:     face,
		keys:     keys,
		codes:    izmac.KeyCodes(),
		top:      size.Y,
		width:    size.X,
		clicked:  -1,
		latched:  make(map[string]bool),
	}

	// Both keyboards are drawn at the size that fits the wider one, so
	// that the keys of either are the same size
	d.unit = math.Floor((float64(d.width) - 2*diagramMargin) / keylayout.FullWidth)
	d.height = int(d.unit*keylayout.Rows) + 2*diagramMargin
	d.originX = math.Floor((float64(d.width) - d.unit*keylayout.Width(keys)) / 2)
	d.originY = float64(d.top + diagramMargin)
	return d
}

// visibleHeight is how much the diagram adds to the window, nothing while it
// is hidden
func (d *keyboardDiagram) visibleHeight() int {
	if !d.shown {
		return 0
	}
	return d.height
}

/*
toggle shows or hides the diagram, and makes the window taller or shorter by
as much, at the scale it is at, so that the screen stays the size it was.
*/
func (d *keyboardDiagram) toggle() {
	before := d.top + d.visibleHeight()
	d.shown = !d.shown
	if !d.shown {
		d.releaseAll()
	}
	after := d.top + d.visibleHeight()

	if ebiten.IsFullscreen() {
		return
	}
	w, h := ebiten.WindowSize()
	ebiten.SetWindowSize(w, int(math.Round(float64(h)*float64(after)/float64(before))))
}

// update takes the clicks on the diagram. It answers whether the pointer is
// over it, so that the machine does not also get them.
func (d *keyboardDiagram) update() bool {
	if !d.shown {
		return false
	}

	// The key goes on being held while the button is, wherever the pointer
	// has gone meanwhile
	if d.clicked >= 0 && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		d.release()
	}

	x, y := ebiten.CursorPosition()
	if y < d.top {
		return false
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if i := d.keyAt(float64(x), float64(y)); i >= 0 {
			d.press(i)
		}
	}
	return true
}

// press puts a key down, or a modifier left down by an earlier click up
func (d *keyboardDiagram) press(i int) {
	name := d.keys[i].Name
	code := d.codes[name]

	if _, modifier := diagramModifiers[name]; modifier {
		if d.latched[name] {
			d.m.PutKey(code, false)
			delete(d.latched, name)
		} else {
			d.m.PutKey(code, true)
			d.latched[name] = true
		}
		return
	}

	d.m.PutKey(code, true)
	d.clicked = i
}

// release lets go of the key the button held, and then of the modifiers
// that were waiting for it
func (d *keyboardDiagram) release() {
	d.m.PutKey(d.codes[d.keys[d.clicked].Name], false)
	d.clicked = -1

	for name := range d.latched {
		if diagramModifiers[name] {
			d.m.PutKey(d.codes[name], false)
			delete(d.latched, name)
		}
	}
}

/*
releaseAll lets go of what the diagram holds, for when something else takes
the input: the menu, or another window. Caps lock is left down, since it is
latched on the real keyboard too and nobody is holding it.
*/
func (d *keyboardDiagram) releaseAll() {
	if d.clicked >= 0 {
		d.m.PutKey(d.codes[d.keys[d.clicked].Name], false)
		d.clicked = -1
	}
	for name := range d.latched {
		if diagramModifiers[name] || !d.shown {
			d.m.PutKey(d.codes[name], false)
			delete(d.latched, name)
		}
	}
}

// keyAt is the key under a point of the window, or -1
func (d *keyboardDiagram) keyAt(x float64, y float64) int {
	return keylayout.At(d.keys, (x-d.originX)/d.unit, (y-d.originY)/d.unit)
}

// place is where a part of a key goes in the window, gap included
func (d *keyboardDiagram) place(p keylayout.Rect) (float64, float64, float64, float64) {
	return d.originX + p.X*d.unit, d.originY + p.Y*d.unit, p.W * d.unit, p.H * d.unit
}

func (d *keyboardDiagram) draw(dst *ebiten.Image) {
	if !d.shown {
		return
	}

	vector.FillRect(dst, 0, float32(d.top), float32(d.width), float32(d.height),
		diagramCaseColor, false)

	held := d.keyboard.heldCodes()
	for i, key := range d.keys {
		down := i == d.clicked || d.latched[key.Name] || held[d.codes[key.Name]]
		d.drawKey(dst, key, down)
	}
}

/*
drawKey draws the border of every part and then the inside of every part, so
that the two of the return key make one L with no line across it.
*/
func (d *keyboardDiagram) drawKey(dst *ebiten.Image, key keylayout.Key, down bool) {
	fill, ink := diagramKeyColor, diagramLabelColor
	if down {
		fill, ink = diagramDownColor, diagramDownLabel
	}

	for _, p := range key.Parts {
		x, y, w, h := d.place(p)
		vector.FillRect(dst, float32(x+1), float32(y+1), float32(w-2), float32(h-2),
			diagramBorderColor, false)
	}
	for _, p := range key.Parts {
		x, y, w, h := d.place(p)
		vector.FillRect(dst, float32(x+2), float32(y+2), float32(w-4), float32(h-4),
			fill, false)
	}

	x, y, w, h := d.place(key.Parts[len(key.Parts)-1])
	op := &text.DrawOptions{}
	op.GeoM.Translate(x+w/2, y+h/2)
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	op.ColorScale.ScaleWithColor(ink)
	text.Draw(dst, key.Label, d.face, op)
}
