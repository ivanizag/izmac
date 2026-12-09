/*
Package keylayout is where the keys of the keyboards of the Macintosh are, for
a frontend to draw them and to tell which one was clicked on.

It is apart from the frontend so that it can be tested: the windowed frontend
imports ebiten, which wants a display as soon as a test binary starts.

Positions and sizes are in key units, a unit being the width of a letter key,
from the top left of the main block. The layouts follow the drawings of the
TMK converter for these keyboards, by Jun Wako, and photographs of them.
*/
package keylayout

/*
Key is a key of a keyboard: its name in izmac.KeyCodes, what is printed on it
and where it is. Most keys have one part, the return key of the M0110A two,
since it is an L across two rows. The label goes on the last part.
*/
type Key struct {
	Name  string
	Label string
	Parts []Rect
}

// Rect is a part of a key, the gap around it included
type Rect struct {
	X, Y, W, H float64
}

const (
	// MainWidth is the width of the main block of both keyboards
	MainWidth = 15

	// KeypadGap is the space between the main block and the keypad
	KeypadGap = 0.5

	// FullWidth is the width of the M0110A with its keypad
	FullWidth = MainWidth + KeypadGap + 4

	// Rows is how many rows of keys both keyboards have
	Rows = 5
)

// Width is how wide a layout is
func Width(keys []Key) float64 {
	width := 0.0
	for _, key := range keys {
		for _, p := range key.Parts {
			width = max(width, p.X+p.W)
		}
	}
	return width
}

// At is the index of the key at a point, or -1. A key takes the whole of its
// place, the gap around it included, so that no point falls between two.
func At(keys []Key, x float64, y float64) int {
	for i, key := range keys {
		for _, p := range key.Parts {
			if x >= p.X && x < p.X+p.W && y >= p.Y && y < p.Y+p.H {
				return i
			}
		}
	}
	return -1
}

// spec is a key of a row as the layouts below write it: its name in
// izmac.KeyCodes, what is printed on it and how wide it is
type spec struct {
	name  string
	label string
	w     float64
}

// row lays keys out side by side from x on row y
func row(x float64, y float64, specs ...spec) []Key {
	keys := make([]Key, 0, len(specs))
	for _, s := range specs {
		keys = append(keys, Key{
			Name:  s.name,
			Label: s.label,
			Parts: []Rect{{x, y, s.w, 1}},
		})
		x += s.w
	}
	return keys
}

// k is a key one unit wide, the most of them
func k(name string, label string) spec {
	return spec{name, label, 1}
}

// The rows that are the same on both keyboards, and the letters of the rest

func digitRow() []spec {
	return []spec{
		k("Backquote", "`"), k("1", "1"), k("2", "2"), k("3", "3"), k("4", "4"),
		k("5", "5"), k("6", "6"), k("7", "7"), k("8", "8"), k("9", "9"),
		k("0", "0"), k("Minus", "-"), k("Equal", "="), {"Backspace", "backspace", 2},
	}
}

func qwertyRow() []spec {
	return []spec{
		{"Tab", "tab", 1.5}, k("Q", "Q"), k("W", "W"), k("E", "E"), k("R", "R"),
		k("T", "T"), k("Y", "Y"), k("U", "U"), k("I", "I"), k("O", "O"),
		k("P", "P"), k("LeftBracket", "["), k("RightBracket", "]"),
	}
}

func homeRow() []spec {
	return []spec{
		{"CapsLock", "caps lock", 1.75}, k("A", "A"), k("S", "S"), k("D", "D"),
		k("F", "F"), k("G", "G"), k("H", "H"), k("J", "J"), k("K", "K"),
		k("L", "L"), k("Semicolon", ";"), k("Quote", "'"),
	}
}

func shiftRow() []spec {
	return []spec{
		{"Shift", "shift", 2.25}, k("Z", "Z"), k("X", "X"), k("C", "C"),
		k("V", "V"), k("B", "B"), k("N", "N"), k("M", "M"), k("Comma", ","),
		k("Period", "."), k("Slash", "/"),
	}
}

/*
M0110A is the keyboard of the Plus. The arrows took room from the right
shift and the space bar, the backslash went down beside the space bar, and
return became an L across two rows. The keypad has the Enter key, two rows
tall, and the + * / = keys along its top and side.
*/
func M0110A() []Key {
	var keys []Key
	keys = append(keys, row(0, 0, digitRow()...)...)
	keys = append(keys, row(0, 1, qwertyRow()...)...)
	keys = append(keys, row(0, 2, homeRow()...)...)
	keys = append(keys, Key{
		Name:  "Return",
		Label: "return",
		Parts: []Rect{{13.5, 1, 1.5, 2}, {12.75, 2, 2.25, 1}},
	})
	keys = append(keys, row(0, 3, append(shiftRow(),
		spec{"Shift", "shift", 1.75}, k("Up", "↑"))...)...)
	keys = append(keys, row(0, 4,
		spec{"Option", "option", 1.5}, spec{"Command", "⌘", 1.75},
		spec{"Space", "", 7.75}, k("Backslash", "\\"),
		k("Left", "←"), k("Right", "→"), k("Down", "↓"))...)

	x := float64(MainWidth) + KeypadGap
	keys = append(keys, row(x, 0,
		k("Clear", "clear"), k("KeypadEquals", "="), k("KeypadSlash", "/"), k("KeypadTimes", "*"))...)
	keys = append(keys, row(x, 1,
		k("Keypad7", "7"), k("Keypad8", "8"), k("Keypad9", "9"), k("KeypadMinus", "-"))...)
	keys = append(keys, row(x, 2,
		k("Keypad4", "4"), k("Keypad5", "5"), k("Keypad6", "6"), k("KeypadPlus", "+"))...)
	keys = append(keys, row(x, 3,
		k("Keypad1", "1"), k("Keypad2", "2"), k("Keypad3", "3"))...)
	keys = append(keys, Key{
		Name:  "Enter",
		Label: "enter",
		Parts: []Rect{{x + 3, 3, 1, 2}},
	})
	keys = append(keys, row(x, 4,
		spec{"Keypad0", "0", 2}, k("KeypadPeriod", "."))...)
	return keys
}

/*
keysM0110 is the keyboard of the 128K, the 512K and the 512Ke: no keypad and
no arrows, the backslash at the end of the row of the Q, a long right shift,
and a bottom row narrower than the rest with an option key at either end and
an Enter key that is not the return key.
*/
func M0110() []Key {
	var keys []Key
	keys = append(keys, row(0, 0, digitRow()...)...)
	keys = append(keys, row(0, 1, append(qwertyRow(),
		spec{"Backslash", "\\", 1.5})...)...)
	keys = append(keys, row(0, 2, append(homeRow(),
		spec{"Return", "return", 2.25})...)...)
	keys = append(keys, row(0, 3, append(shiftRow(),
		spec{"Shift", "shift", 2.75})...)...)
	keys = append(keys, row(1, 4,
		spec{"Option", "option", 1.5}, spec{"Command", "⌘", 1.5},
		spec{"Space", "", 7}, spec{"MainEnter", "enter", 1.5},
		spec{"Option", "option", 1.5})...)
	return keys
}
