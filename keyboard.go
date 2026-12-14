package izmac

/*
The Macintosh keyboard, an Intel 8021 on the end of a four wire telephone
cable. It talks to the VIA shift register over a bidirectional serial link
with the clock on CB1 and the data on CB2, and the protocol is in Inside
Macintosh volume III, pages III-30 and III-31.

The Macintosh starts every exchange. It sends Model Number first and retries
it every half second until something answers, then settles into sending
Inquiry every quarter second. The keyboard answers an Inquiry with a key
transition if one has happened and with a Null if none has. That Null matters
more than it looks: a keyboard that simply says nothing when idle makes the
Macintosh decide it has been unplugged and start over from Model Number, for
ever.

	Inquiry       $10   a key transition, or Null $7b
	Instant       $14   the same without the wait
	Model Number  $16   bit 0 set, the model on bits 1 to 3
	Test          $36   $7d for pass, $77 for fail

A key transition is one byte: bit 7 clear for a press and set for a release,
the code on bits 6 to 1, and bit 0 always set. The driver reads it as
(response & $7f) >> 1.

The keyboard of the Plus, the M0110A, added a numeric keypad and four arrow
keys to the one before it, and says so in its model number. Their
transitions come in two bytes: the prefix $79 first, as the answer to an
Inquiry, and the transition after it, which the driver asks for with an
Instant and reads as a key code $40 higher than the same byte from the main
block. So the left arrow is $79 $0d, and the driver makes it the key code
$46, where $0d alone is the Z.

The keys +, *, / and = of the keypad have no codes of their own: each is an
arrow with the shift key around it, the shift's $71 before it on the way down
and its $f1 before it on the way up. The plus is $71 $79 $0d, a shifted left
arrow, which the System's keyboard layout makes a +.

The eight bits of a byte take about three milliseconds on the wire. That is
not emulated, but the answer is not instant either: it is held back a while,
because a keyboard that replies inside the same instruction that asked is a
situation the ROM never sees on real hardware.

Two things of the wire are, because a driver that gets them wrong works on a
lenient emulator and not on a Macintosh (Guide to the Macintosh Family
Hardware, second edition, page 182). Only the Macintosh starts an exchange,
by pulling the data line low, and the keyboard clocks nothing out of the
shift register until it does: the VIA calls that in, see via.go. And the
keyboard reads each bit 80 microseconds after the rising edge of its clock,
the last one 260 microseconds after the VIA has said the byte has gone: a
Macintosh that turns the register around before then lets the line go high,
and the keyboard reads the bit 0 of the command as a 1. The ROM waits a
quarter of a millisecond for it.

That is the M0110A of the Plus. The 64K ROM of the 128K and the 512K turns
the register around to listen as soon as the VIA has said the command has
gone, which leaves the line high at once, and those machines type: their
M0110 must read the last bit by then. It reads it at once here. (Inferred
from the ROM; the M0110's timing is not documented that we know of.)
*/
type keyboard struct {
	// queue holds the transitions waiting to be reported, a prefix
	// before those of the keypad
	queue []uint8

	// taken is the last byte reported, and prefixed whether the prefix
	// came before it: what a byte given back needs to be sent again
	taken    uint8
	prefixed bool

	// model is what Model Number is answered with, keyboardModel for the
	// keyboard of the Plus
	model uint8

	// response is what the keyboard will answer, and delay how many cycles
	// are left before whatever comes next
	response uint8
	delay    uint64
	stage    keyboardStage

	// incoming is the command being clocked in, which the keyboard only
	// knows whole once it has read its last bit
	incoming uint8

	// hold is how long after the VIA has said a command has gone the
	// keyboard reads its last bit: keyboardHoldCycles, or none for the
	// M0110 (see mac.go)
	hold uint64

	// dataLow tells whether the Macintosh is holding the data line low,
	// which is what the last bit of a command is read from. The VIA
	// wires it; without one the line is taken to be held as it should.
	dataLow func() bool
}

/*
A byte each way is two events and not one. The chip reports that the eight
bits written to it have gone out, which is what tells the Macintosh to turn
the shift register around and listen, and only then does the answer arrive.
Delivering the answer without the first of those leaves the Macintosh still
waiting to finish sending, and it gives up and asks again for ever.
*/
type keyboardStage int

const (
	keyboardIdle keyboardStage = iota
	keyboardSending
	keyboardHolding
	keyboardAnswering
)

const (
	keyboardCmdInquiry = 0x10
	keyboardCmdInstant = 0x14
	keyboardCmdModel   = 0x16
	keyboardCmdTest    = 0x36

	// keyboardNull is what an Inquiry gets when no key has moved
	keyboardNull uint8 = 0x7b
	keyboardAck  uint8 = 0x7d
	keyboardNak  uint8 = 0x77

	/*
		keyboardModel answers the Model Number command: bit 0 set, the
		model number on bits 1 to 3 and the next device on bits 4 to 6,
		with bit 7 set when something else is chained on. The keyboard
		of the Plus, with its keypad and arrows, is model 5 and nothing
		beyond it.
	*/
	keyboardModel uint8 = 0x0b

	// keyboardKeypadPrefix comes before the transition of a key of the
	// keypad or an arrow
	keyboardKeypadPrefix uint8 = 0x79

	/*
		keyboardKeypad marks, in the table of key codes, a key sent after
		the prefix. A code never has bit 7 set, which is the release bit
		of a transition, so the table has room for it.
	*/
	keyboardKeypad uint8 = 1 << 7

	/*
		keyboardShifted marks, in the table of key codes, one of the keys
		of the keypad sent with the shift key around it: the bit 0 every
		code has set, clear
	*/
	keyboardShifted uint8 = 1

	// keyboardShift is the shift key, which goes around + * / and =
	keyboardShift uint8 = 0x71

	// keyboardKeyUp marks a release
	keyboardKeyUp uint8 = 1 << 7

	// keyboardQueueLimit keeps a burst of typing from growing without end
	// while the ROM is busy elsewhere
	keyboardQueueLimit = 32

	/*
		The wire times, in processor cycles. The Macintosh clocks its
		eight bits out at 400 microseconds each and the keyboard answers
		at 330, so a byte takes about 3.2 milliseconds going out and 2.6
		coming back.
	*/
	keyboardSendCycles   uint64 = 3200 * 7833 / 1000
	keyboardAnswerCycles uint64 = 2600 * 7833 / 1000

	/*
		keyboardHoldCycles is how long after the VIA has said a command
		has gone the keyboard reads its last bit: the VIA says it on the
		falling edge of the eighth clock, which is 180 microseconds low,
		and the keyboard reads the bit 80 microseconds after it rises
	*/
	keyboardHoldCycles uint64 = 260 * 7833 / 1000
)

func newKeyboard() *keyboard {
	return &keyboard{queue: make([]uint8, 0, keyboardQueueLimit), model: keyboardModel,
		hold: keyboardHoldCycles}
}

// full tells whether a key put now would be dropped, the queue having no
// room for it with the prefixes it may need
func (k *keyboard) full() bool {
	return len(k.queue) >= keyboardQueueLimit-2
}

// PutKey queues a transition. The code is the raw one the keyboard sends,
// from the table in Inside Macintosh, marked with keyboardKeypad for a key
// that goes after the prefix and with keyboardShifted clear for one that
// goes with the shift key around it, and down says whether the key went down
// or came up.
func (k *keyboard) putKey(code uint8, down bool) {
	if k.full() {
		return
	}

	keypad := code&keyboardKeypad != 0
	shifted := keypad && code&keyboardShifted == 0
	transition := code&^keyboardKeypad | keyboardShifted
	up := uint8(0)
	if !down {
		up = keyboardKeyUp
	}
	if shifted {
		k.queue = append(k.queue, keyboardShift|up)
	}
	if keypad {
		k.queue = append(k.queue, keyboardKeypadPrefix)
	}
	k.queue = append(k.queue, transition|up)
}

// giveBack puts a transition the Macintosh never got back at the head of the
// queue, to be reported again, with the prefix it came after
func (k *keyboard) giveBack(transition uint8) {
	if transition == keyboardNull || transition == k.model || transition == keyboardAck {
		return
	}
	if transition == k.taken && k.prefixed {
		k.queue = append([]uint8{keyboardKeypadPrefix, transition}, k.queue...)
		return
	}
	k.queue = append([]uint8{transition}, k.queue...)
}

// command starts clocking a byte out of the Macintosh, which is worked out
// once its last bit has been read, see tick
func (k *keyboard) command(value uint8) {
	k.incoming = value
	k.delay = keyboardSendCycles
	k.stage = keyboardSending
}

// heard works out the answer to a command
func (k *keyboard) heard(value uint8) {
	switch value {
	case keyboardCmdInquiry, keyboardCmdInstant:
		k.answer(k.nextTransition())
	case keyboardCmdModel:
		// The keyboard resets itself and reports what it is
		k.queue = k.queue[:0]
		k.answer(k.model)
	case keyboardCmdTest:
		k.answer(keyboardAck)
	default:
		// An unknown command is answered with a Null rather than with
		// silence, which would make the Macintosh give up on us
		k.answer(keyboardNull)
	}
}

// nextTransition takes the oldest transition, or the Null that says nothing
// has happened
func (k *keyboard) nextTransition() uint8 {
	if len(k.queue) == 0 {
		return keyboardNull
	}

	transition := k.queue[0]
	k.queue = k.queue[1:]
	k.prefixed = k.taken == keyboardKeypadPrefix
	k.taken = transition
	return transition
}

func (k *keyboard) answer(value uint8) {
	k.response = value
	k.delay = keyboardAnswerCycles
	k.stage = keyboardAnswering
}

/*
tick counts down the wire time. It reports the command finishing its way out
first, and the answer after that, so that the Macintosh gets the two events
the hardware gives it. In between the keyboard reads the last bit of the
command off the data line: a line let go of by then reads as a 1.
*/
func (k *keyboard) tick(cycles uint64) (value uint8, answered bool, sent bool) {
	for k.stage != keyboardIdle {
		if k.delay > cycles {
			k.delay -= cycles
			return 0, false, false
		}
		cycles -= k.delay

		switch k.stage {
		case keyboardSending:
			if k.hold == 0 {
				// read as the last bit goes, when the line is that bit
				k.heard(k.incoming)
				return 0, false, true
			}
			k.stage = keyboardHolding
			k.delay = k.hold
			return 0, false, true
		case keyboardHolding:
			value := k.incoming
			if k.dataLow != nil && !k.dataLow() {
				value |= 1
			}
			k.heard(value)
		default:
			k.stage = keyboardIdle
			return k.response, true, false
		}
	}
	return 0, false, false
}

func (k *keyboard) reset() {
	k.queue = k.queue[:0]
	k.stage = keyboardIdle
	k.delay = 0
}

/*
keyCodes returns the raw transition codes of the United States keyboard, from
Figure 9 on page III-32 of Inside Macintosh volume III. They are not the codes
the software sees: the driver strips the release bit and shifts the rest one
place right, so the $01 of the A key becomes the key code 0.

The arrows and the keypad of the Plus are marked keyboardKeypad: sent after
the prefix, the driver adds $40 to what it makes of them, so the key code of
the left arrow, $46, is sent as $0d. The keys +, *, / and = of the keypad are
the four arrows marked keyboardShifted, sent with the shift key around them.
*/
func keyCodes() map[string]uint8 {
	return map[string]uint8{
		// The top row, the backquote across to the backspace
		"Backquote": 0x65, "1": 0x25, "2": 0x27, "3": 0x29, "4": 0x2b,
		"5": 0x2f, "6": 0x2d, "7": 0x35, "8": 0x39, "9": 0x33,
		"0": 0x3b, "Minus": 0x37, "Equal": 0x31, "Backspace": 0x67,

		// The second row, the tab across to the backslash
		"Tab": 0x61, "Q": 0x19, "W": 0x1b, "E": 0x1d, "R": 0x1f,
		"T": 0x23, "Y": 0x21, "U": 0x41, "I": 0x45, "O": 0x3f,
		"P": 0x47, "LeftBracket": 0x43, "RightBracket": 0x3d,
		"Backslash": 0x55,

		// The third row, the caps lock across to the return
		"CapsLock": 0x73, "A": 0x01, "S": 0x03, "D": 0x05, "F": 0x07,
		"G": 0x0b, "H": 0x09, "J": 0x4d, "K": 0x51, "L": 0x4b,
		"Semicolon": 0x53, "Quote": 0x4f, "Return": 0x49,

		// The fourth row, between the two shifts, which share a code
		"Shift": 0x71, "Z": 0x0d, "X": 0x0f, "C": 0x11, "V": 0x13,
		"B": 0x17, "N": 0x5b, "M": 0x5d, "Comma": 0x57, "Period": 0x5f,
		"Slash": 0x59,

		// The bottom row. Both option keys share a code as the shifts do,
		// and the enter key beside the space of the M0110 is not the return
		// key, nor the Enter of the keypad: the key code $34, which the
		// M0110A of the Plus does not have.
		"Option": 0x75, "Command": 0x6f, "Space": 0x63, "MainEnter": 0x69,

		// The arrows of the Plus, and its keypad, Enter among them: the
		// Plus has no other Enter
		"Left": kp(0x46), "Right": kp(0x42), "Up": kp(0x4d), "Down": kp(0x48),
		"Keypad0": kp(0x52), "Keypad1": kp(0x53), "Keypad2": kp(0x54),
		"Keypad3": kp(0x55), "Keypad4": kp(0x56), "Keypad5": kp(0x57),
		"Keypad6": kp(0x58), "Keypad7": kp(0x59), "Keypad8": kp(0x5b),
		"Keypad9": kp(0x5c), "KeypadPeriod": kp(0x41), "KeypadMinus": kp(0x4e),
		"Clear": kp(0x47), "Enter": kp(0x4c),
		"KeypadPlus": shifted(kp(0x46)), "KeypadTimes": shifted(kp(0x42)),
		"KeypadSlash": shifted(kp(0x4d)), "KeypadEquals": shifted(kp(0x48)),
	}
}

// shifted is the code of a key of the keypad sent with the shift key around
// it, from the arrow it shares its code with
func shifted(code uint8) uint8 {
	return code &^ keyboardShifted
}

// kp is the raw code of a key of the keypad, or an arrow, from the key code
// the software sees
func kp(keyCode uint8) uint8 {
	return keyboardKeypad | (keyCode-0x40)<<1 | 1
}
