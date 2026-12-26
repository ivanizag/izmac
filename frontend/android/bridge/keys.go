package bridge

import (
	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/frontend/keylayout"
)

/*
Key is a part of a key of the keyboard of the machine, for the application to
draw and to touch: its name for PutKey, what is printed on it, what it types
with shift if that is another sign, and where it is, in units of the width of a letter key. The return key of the Plus is an L of
two parts, which come one after the other with the same name; the label is on
the last.
*/
type Key struct {
	Name    string
	Label   string
	Shifted string

	X, Y, W, H float64
}

// shifted is what the keys with two signs type with shift on the keyboard of the
// United States, by their names in izmac.KeyCodes
var shifted = map[string]string{
	"Backquote": "~", "1": "!", "2": "@", "3": "#", "4": "$", "5": "%",
	"6": "^", "7": "&", "8": "*", "9": "(", "0": ")", "Minus": "_",
	"Equal": "+", "LeftBracket": "{", "RightBracket": "}", "Backslash": "|",
	"Semicolon": ":", "Quote": "\"", "Comma": "<", "Period": ">", "Slash": "?",
}

// keysOf is the keyboard the model came with
func keysOf(mac *izmac.Mac) []*Key {
	layout := keylayout.M0110()
	if mac.HasKeypad() {
		layout = keylayout.M0110A()
	}

	var keys []*Key
	for _, key := range layout {
		for i, part := range key.Parts {
			k := &Key{Name: key.Name, X: part.X, Y: part.Y, W: part.W, H: part.H}
			if i == len(key.Parts)-1 {
				k.Label = key.Label
				k.Shifted = key.Label
				if sign, isOther := shifted[key.Name]; isOther {
					k.Shifted = sign
				}
			}
			keys = append(keys, k)
		}
	}
	return keys
}

// KeyCount is how many parts of keys the keyboard has
func (m *Machine) KeyCount() int {
	return len(m.keys)
}

// Key is one of them, from 0
func (m *Machine) Key(index int) *Key {
	if index < 0 || index >= len(m.keys) {
		return nil
	}
	return m.keys[index]
}

// MainWidth is the width of the keyboard without the keypad, in the units of
// Key: a narrow screen has room for no more
func MainWidth() float64 {
	return keylayout.MainWidth
}

// KeyRows is how many rows of keys there are
func KeyRows() int {
	return keylayout.Rows
}
