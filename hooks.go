package izmac

/*
Hooks for programs that drive a machine of their own to test code written
for it, the way the end to end tests drive the System: code put straight in
the RAM with no diskette to carry it, a start that skips the ROM, and a look
at every instruction before it runs to stop on one.

A test of code that takes the machine over, as a game or another operating
system does, has no need of the System and little of the ROM. It loads the
code with LoadAt, starts the processor on it with StartAt, and runs frames.
With SetStepHook it can stop where it wants to look, and read the machine
with Peek.
*/

/*
StartAt resets the machine and starts the processor at an address instead of
the reset vector of the ROM. The machine is left as the boot code of the ROM
leaves it as soon as it can: the overlay taken away, so that the RAM is at
address zero and the ROM at $400000. Nothing else the ROM sets up is there,
no vectors, no low memory globals, no screen cleared: the code started takes
the machine as the reset leaves it, with the processor in supervisor state
and the interrupts masked, and sets its own stack.
*/
func (m *Mac) StartAt(pc uint32) {
	m.reset()
	m.mm.setOverlay(false)
	m.cpu.SetPC(pc)
}

/*
LoadAt copies bytes into the RAM from an address on, as the processor sees
the RAM with the overlay away: address zero is the start of the RAM whether
or not the overlay is on. Addresses past the RAM fitted wrap around it as
the hardware does.
*/
func (m *Mac) LoadAt(address uint32, data []uint8) {
	for i, value := range data {
		m.mm.ram[(address+uint32(i))&m.mm.ramMask] = value
	}
}

/*
SetStepHook sets a function that RunFrames calls with the program counter
before each instruction, or takes it away with nil. When the function returns
true, RunFrames returns at once, before the instruction runs, and the next
call carries on from it: a hook that stops on an address stops there again
unless it remembers that it already has.

Only RunFrames looks at the hook. The run loop of a frontend does not.
*/
func (m *Mac) SetStepHook(hook func(pc uint32) bool) {
	m.stepHook = hook
}
