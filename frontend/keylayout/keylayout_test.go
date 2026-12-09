package keylayout

import (
	"testing"

	"github.com/ivanizag/izmac"
)

func TestTheDiagramsNameOnlyKeysTheMachineKnows(t *testing.T) {
	codes := izmac.KeyCodes()
	for layout, keys := range map[string][]Key{"M0110A": M0110A(), "M0110": M0110()} {
		for _, key := range keys {
			if _, known := codes[key.Name]; !known {
				t.Errorf("%v has %v, which is not in izmac.KeyCodes", layout, key.Name)
			}
		}
	}
}

// Every key of the Plus is on its drawing, and every one but the keypad and
// the arrows on the drawing of the others
func TestTheDiagramsHaveEveryKey(t *testing.T) {
	onM0110A := make(map[string]bool)
	for _, key := range M0110A() {
		onM0110A[key.Name] = true
	}
	onM0110 := make(map[string]bool)
	for _, key := range M0110() {
		onM0110[key.Name] = true
	}

	for name, code := range izmac.KeyCodes() {
		keypad := code&0x80 != 0
		if !onM0110A[name] && name != "MainEnter" {
			t.Errorf("%v is not on the M0110A", name)
		}
		if !onM0110[name] && !keypad {
			t.Errorf("%v is not on the M0110", name)
		}
	}
}

// No two keys share a place, and the main block is as wide as the digits
func TestTheDiagramKeysDoNotOverlap(t *testing.T) {
	for layout, keys := range map[string][]Key{"M0110A": M0110A(), "M0110": M0110()} {
		owner := make(map[[2]int]string)
		for _, key := range keys {
			for _, p := range key.Parts {
				// Quarter units, which every width and position is made of
				for x := int(p.X * 4); x < int((p.X+p.W)*4); x++ {
					for y := int(p.Y * 4); y < int((p.Y+p.H)*4); y++ {
						cell := [2]int{x, y}
						if other, taken := owner[cell]; taken && other != key.Name {
							t.Fatalf("%v: %v and %v overlap at %v,%v",
								layout, key.Name, other, float64(x)/4, float64(y)/4)
						}
						owner[cell] = key.Name
					}
				}
			}
		}

		// Every row of the main block but the bottom one of the M0110 ends
		// at the same place
		for y := 0; y < Rows; y++ {
			if layout == "M0110" && y == Rows-1 {
				continue
			}
			if _, full := owner[[2]int{MainWidth*4 - 1, y * 4}]; !full {
				t.Errorf("%v: row %v does not reach the right of the main block", layout, y)
			}
			if _, over := owner[[2]int{MainWidth * 4, y * 4}]; over {
				t.Errorf("%v: row %v runs past the main block", layout, y)
			}
		}
	}
}

func TestAtFindsTheKeyUnderThePoint(t *testing.T) {
	keys := M0110A()

	for _, c := range []struct {
		x, y float64
		name string
	}{
		{0.5, 0.5, "Backquote"},
		// Both halves of the L of the return key
		{14.5, 1.5, "Return"},
		{13, 2.5, "Return"},
		{18.5, 4.5, "Enter"},
		{16.9, 4.5, "Keypad0"},
		{14.5, 3.5, "Up"},
	} {
		i := At(keys, c.x, c.y)
		if i < 0 || keys[i].Name != c.name {
			got := "nothing"
			if i >= 0 {
				got = keys[i].Name
			}
			t.Errorf("at %v,%v found %v, wanted %v", c.x, c.y, got, c.name)
		}
	}

	// The gap between the main block and the keypad is no key
	if i := At(keys, 15.25, 0.5); i >= 0 {
		t.Errorf("the gap is %v", keys[i].Name)
	}
}
