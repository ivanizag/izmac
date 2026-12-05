package izmac

import (
	"math"
	"testing"
)

// speedOf feeds one pulse width for long enough to settle, and returns the
// speed the motor reached
func speedOf(width uint8) float64 {
	s := newDiskSpeed()
	rpm := s.current
	for i := 0; i < 3*pwmWindow; i++ {
		if r, changed := s.push(width); changed {
			rpm = r
		}
	}
	return rpm
}

// A wider pulse turns the motor faster, between the limits of the drive's
// specification
func TestThePulseWidthSetsTheSpeed(t *testing.T) {
	// The widths in the order of the lengths the counter gives them
	slow, fast := speedOf(0x03), speedOf(0x20)
	if !(slow < fast) {
		t.Errorf("a short pulse gives %.1f rpm and a long one %.1f", slow, fast)
	}
	if slow < 250 || fast > 800 {
		t.Errorf("the speeds %.1f and %.1f are out of what the drive does", slow, fast)
	}
}

// A width that has not yet repeated is not taken: the window across a change
// of width is no speed at all
func TestTheSpeedChangesOnTwoAlike(t *testing.T) {
	s := newDiskSpeed()
	changes := 0
	for i := 0; i < 5*pwmWindow; i++ {
		if _, changed := s.push(0x20); changed {
			changes++
		}
	}
	if changes != 1 {
		t.Errorf("a steady width changed the speed %v times, wanted once", changes)
	}
}

// The tracks of a band are written for the speed Apple gave the band
func TestTheBandsTurnAtTheirSpeeds(t *testing.T) {
	d := newDrive("internal", false)
	for track, want := range map[int]float64{0: 394, 16: 429, 32: 472, 48: 525, 64: 590} {
		d.track = track
		if got := d.nominalRpm(); math.Abs(got-want) > 2 {
			t.Errorf("the track %v is for %.1f rpm, wanted %v", track, got, want)
		}
	}
}

// The 400K drive turns as fast as it is told, and is read only near the
// speed of the band. The 800K one keeps its own.
func TestTheSmallDriveIsReadAtTheRightSpeed(t *testing.T) {
	d := newDrive("internal", false)
	d.track = 0

	if !d.readable() || d.spinAdvance(1000) != 1000 {
		t.Error("the 800K drive does not keep to its own speed")
	}

	d.drive400K = true
	d.rpm = d.nominalRpm()
	if !d.readable() {
		t.Error("the 400K drive at the speed of its band can not be read")
	}
	if got := d.spinAdvance(1000); got < 999 || got > 1001 {
		t.Errorf("at the speed of the band 1000 cycles turned the disk %v", got)
	}

	d.rpm = rpmStopped
	if d.readable() {
		t.Errorf("the 400K drive at %v rpm can be read on a band of %.1f", d.rpm, d.nominalRpm())
	}
	if got := d.spinAdvance(10000); got > 8000 {
		t.Errorf("at %v rpm 10000 cycles turned the disk as far as %v", d.rpm, got)
	}
}

// On the 400K drive, the speed and the side are lines the driver reads
func TestTheSmallDriveSaysWhatItIs(t *testing.T) {
	d := newDrive("internal", false)
	if !d.sense(senseNewInterface) || !d.sense(senseSides) {
		t.Error("the 800K drive does not say it is one")
	}
	d.drive400K = true
	if d.sense(senseNewInterface) || d.sense(senseSides) {
		t.Error("the 400K drive says it regulates its speed, or that it has two sides")
	}
}
