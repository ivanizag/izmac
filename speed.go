package izmac

import (
	"fmt"

	"github.com/ivanizag/izmac/storage"
)

/*
The speed of the 400K drive of the 128K and the 512K.

The 800K drive of the Plus turns each band of tracks at its speed by itself.
The 400K one turns at whatever speed the machine tells it, and the machine
tells it through the sound: the low byte of each word of the sound buffer,
the one the sound does not use, is a pulse width, and the average of the
pulses is the voltage of the motor. The ROM sets two widths when it starts,
counts the tachometer at each and draws a line through them, a table of the
width for the speed of each band, and then keeps an eye on the tachometer to
correct it as the drive warms up.

So the speed of the drive has to answer the width, roughly as the real one
does, or the ROM measures the same speed at both and the table it draws is
nonsense. The model is MAME's (src/mame/apple/mac128.cpp, pwm_push): the
byte is loaded into a six bit counter that runs to a fixed value, so the
length of the pulse comes out of a table; the ROM dithers between two values
over ten lines for a finer step; and Apple's specification of the drive,
which gives the speed at a duty cycle of 9.4% and at 91%, is linear between
the two.

What the speed changes is how fast the bytes go past the head. A track is as
long as it is, in bytes, so at the right speed for its band a byte takes the
128 cycles it should, and the tachometer gives the sixty pulses a turn at the
speed the disk is really turning. Too far from it the bits no longer fall in
the windows the IWM reads them in, and what comes off the disk is not bytes
at all.
*/

const (
	// pwmWindow is how many lines are averaged for a speed, ten rounds of
	// the dithering of the ROM
	pwmWindow = 100

	// rpmStopped is the speed at no pulse at all, where the motor starts
	rpmStopped = 302.5

	// readableSpeedError is how far from the speed of its band the disk
	// can turn and still be read. The IWM resynchronises on every one,
	// and GCR never has more than two zeros in a row, so the error has
	// three bit cells to grow to half of one: a sixth. A little inside it.
	readableSpeedError = 0.12
)

// pwmLength is the length of the pulse a byte loads, out of the counter
var pwmLength = [64]uint8{
	0, 1, 59, 2, 60, 40, 54, 3,
	61, 32, 49, 41, 55, 19, 35, 4,
	62, 52, 30, 33, 50, 12, 14, 42,
	56, 16, 27, 20, 36, 23, 44, 5,
	63, 58, 39, 53, 31, 48, 18, 34,
	51, 29, 11, 13, 15, 26, 22, 43,
	57, 38, 47, 17, 28, 10, 25, 21,
	37, 46, 9, 24, 45, 8, 7, 6,
}

// diskSpeed turns the pulses into the speed of the motor
type diskSpeed struct {
	count   int
	lengths int

	// last and current are the two latest speeds worked out. The speed
	// changes only when two in a row agree, so that a window across a
	// change of width is not taken for a speed.
	last    float64
	current float64
}

func newDiskSpeed() *diskSpeed {
	return &diskSpeed{last: rpmStopped, current: rpmStopped}
}

// push takes the pulse width of one line, and returns a new speed when there
// is one
func (s *diskSpeed) push(width uint8) (float64, bool) {
	s.lengths += int(pwmLength[width&0x3f])
	s.count++
	if s.count < pwmWindow {
		return 0, false
	}

	index := s.lengths/(s.count/10) - 11
	index = max(0, min(399, index))
	s.count = 0
	s.lengths = 0

	duty := float64(index) / 419
	rpm := (duty-0.094)*(702.5-342.5)/(0.91-0.094) + 342.5

	changed := rpm == s.current && s.current != s.last
	s.last = s.current
	s.current = rpm
	return rpm, changed
}

/*
pwmTick takes the pulse width of a scan line off the sound buffer, for the
drives that listen to it
*/
func (m *Mac) pwmTick() {
	if m.diskSpeed == nil || m.line >= soundSamplesPerFrame {
		return
	}

	// The low byte of the word, the high one is the sound
	address := m.sound.base() + uint32(m.line)*2 + 1
	rpm, changed := m.diskSpeed.push(m.mm.ram[address&m.mm.ramMask])
	if changed {
		for _, d := range m.iwm.drives {
			d.rpm = rpm
		}
		if m.iwm.drives[0].trace {
			fmt.Printf("Floppy: the motor at %.1f rpm, the band of the track %v is %.1f\n",
				rpm, m.iwm.drives[0].track, m.iwm.drives[0].nominalRpm())
		}
	}
}

/*
nominalRpm is the speed the head's band is written for: a turn of the track
under the head at 128 cycles a byte
*/
func (d *drive) nominalRpm() float64 {
	turn := float64(storage.TrackBytes(d.track)*cyclesPerDiskByte) / (CPUClockMhz * 1e6)
	return 60 / turn
}

/*
spinAdvance is how far the disk turns in some cycles, counted in the cycles it
would have taken at the speed of the band. The 800K drive is always at that
speed. The 400K one is at whatever the machine has set.
*/
func (d *drive) spinAdvance(cycles uint64) uint64 {
	if !d.drive400K {
		return cycles
	}

	d.spinFraction += float64(cycles) * d.rpm / d.nominalRpm()
	whole := uint64(d.spinFraction)
	d.spinFraction -= float64(whole)
	return whole
}

// readable tells whether the disk turns near enough the speed of its band for
// the bits to be read
func (d *drive) readable() bool {
	if !d.drive400K {
		return true
	}
	ratio := d.rpm / d.nominalRpm()
	return ratio > 1-readableSpeedError && ratio < 1+readableSpeedError
}
