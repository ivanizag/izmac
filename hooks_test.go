package izmac

import "testing"

// A program in the RAM that adds one to the long at $2000 for ever:
// ADDQ.L #1,$2000.W at $1000, then BRA.S back to it
var counterProgram = []uint8{0x52, 0xb8, 0x20, 0x00, 0x60, 0xfa}

func TestStartAtRunsCodeLoadedInTheRam(t *testing.T) {
	m := newTestMac(t)
	m.LoadAt(0x1000, counterProgram)
	m.StartAt(0x1000)
	m.RunFrames(1)

	if got := m.PeekLong(0x2000); got == 0 {
		t.Error("the program loaded in the RAM did not run")
	}
	if pc := m.GetPC(); pc != 0x1000 && pc != 0x1004 {
		t.Errorf("the processor is at %06x, outside the program", pc)
	}
}

func TestStartAtTakesTheOverlayAway(t *testing.T) {
	m := newTestMac(t)
	m.StartAt(0x1000)
	m.LoadAt(0, []uint8{0x12, 0x34})

	if got := m.PeekWord(0); got != 0x1234 {
		t.Errorf("address zero reads %04x, not the RAM", got)
	}
}

func TestTheStepHookStopsBeforeTheInstruction(t *testing.T) {
	m := newTestMac(t)
	m.LoadAt(0x1000, counterProgram)
	m.StartAt(0x1000)

	stops := 0
	m.SetStepHook(func(pc uint32) bool {
		if pc == 0x1000 {
			stops++
			return stops == 3
		}
		return false
	})
	m.RunFrames(10)

	if got := m.PeekLong(0x2000); got != 2 {
		t.Errorf("the counter is %v, wanted 2 before the third pass", got)
	}
	if pc := m.GetPC(); pc != 0x1000 {
		t.Errorf("stopped at %06x, wanted $1000", pc)
	}

	// Taken away, the run goes on from the instruction it stopped before
	m.SetStepHook(nil)
	m.RunFrames(1)
	if got := m.PeekLong(0x2000); got <= 2 {
		t.Errorf("the counter stayed at %v after the hook went", got)
	}
}
