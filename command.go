package izmac

import (
	"errors"
	"fmt"
	"time"
)

const commandChannelSize = 10

const (
	// CommandKill stops the emulation loop
	CommandKill = iota + 1
	// CommandReset resets the machine
	CommandReset
	// CommandPause pauses the emulation
	CommandPause
	// CommandStart resumes the emulation
	CommandStart
	// CommandPauseUnpause toggles the pause
	CommandPauseUnpause
	// CommandToggleCPUTrace toggles the tracing of the CPU execution
	CommandToggleCPUTrace
	// CommandToggleSpeed switches between the speed configured and running
	// as fast as the host can go
	CommandToggleSpeed
	// CommandShowSpeed prints the speed the emulation is reaching
	CommandShowSpeed
	// CommandToggleAbsoluteMouse switches between putting the pointer of the
	// machine where the host has its own and pushing it by the movement of
	// the host's
	CommandToggleAbsoluteMouse
	// CommandInsertDiskette puts an image in one of the drives, and
	// CommandEjectDiskette takes one out. Both are sent with
	// SendDisketteCommand rather than SendCommand, since they carry which
	// drive is meant.
	CommandInsertDiskette
	CommandEjectDiskette
	// CommandPasteText puts text from the host on the clipboard of the
	// machine. It is sent by Mac.PasteText(), which carries the text.
	CommandPasteText
	// CommandSync does something the sender waits for. It is sent by
	// Mac.SyncDiskettes(), Mac.SyncState() and Mac.SyncClock().
	CommandSync
)

type command interface {
	getId() int
}

type commandSimple struct {
	id int
}

func (c *commandSimple) getId() int {
	return c.id
}

// commandText is a command carrying text, which the paste is the only one of
type commandText struct {
	id   int
	text string
}

func (c *commandText) getId() int {
	return c.id
}

// SendCommand enqueues a command to the emulation goroutine
func (m *Mac) SendCommand(commandId int) {
	m.commandChannel <- &commandSimple{id: commandId}
}

// commandDiskette is a command about one of the diskette drives
type commandDiskette struct {
	id       int
	drive    int
	filename string
}

func (c *commandDiskette) getId() int {
	return c.id
}

/*
SendDisketteCommand enqueues a change to one of the diskette drives. It goes
through the channel rather than being done where it is asked for because a
frontend runs on its own goroutine and the drive belongs to the emulation:
taking a disk out from under a read would be a race over more than the drive.

The filename is only read by CommandInsertDiskette.
*/
func (m *Mac) SendDisketteCommand(commandId int, drive int, filename string) {
	m.commandChannel <- &commandDiskette{
		id:       commandId,
		drive:    drive,
		filename: filename,
	}
}

// commandSync is something to do that somebody waits for, told how it went on
// done
type commandSync struct {
	do   func() error
	done chan error
}

func (c *commandSync) getId() int {
	return CommandSync
}

// sync does something on the goroutine of the run loop, and waits for it
func (m *Mac) sync(do func() error) error {
	done := make(chan error, 1)
	m.commandChannel <- &commandSync{do: do, done: done}
	return <-done
}

/*
SyncDiskettes writes back whatever the machine has left for the diskettes and
waits for it to be done, with the diskettes staying in their drives. It is
FlushDiskettes for a frontend, which is on another goroutine than the drives:
one that can be ended with no warning, as an Android application in the
background is, calls it while there is still time.

The machine has to be running, paused or not, since it is its run loop that
answers.
*/
func (m *Mac) SyncDiskettes() error {
	return m.sync(m.FlushDiskettes)
}

/*
SyncState saves the state of the machine in a file, as SaveStateFile does, and
waits for it to be done. As SyncDiskettes, it is for a frontend, and the
machine has to be running, paused or not. One paused is still where its state
has it when it goes on, and one that is not has left it behind: its disks may
have been written to since, and then the state is not taken.
*/
func (m *Mac) SyncState(filename string) error {
	return m.sync(func() error { return m.SaveStateFile(filename) })
}

/*
PutAside saves the state of the machine, as SyncState does, and ends its run
loop, as CommandKill does, for another to go on from there. A page half printed
is in the state, and does not come out of the printer. With an error the
machine is still running, paused.
*/
func (m *Mac) PutAside(filename string) error {
	err := m.sync(func() error {
		m.paused.Store(true)
		if err := m.SaveStateFile(filename); err != nil {
			return err
		}
		if m.printer != nil {
			m.printer.putAside()
		}
		return nil
	})
	if err == nil {
		m.SendCommand(CommandKill)
	}
	return err
}

// SyncClock is AdvanceClock for a frontend, to be called before a machine that
// has been paused goes on
func (m *Mac) SyncClock(by time.Duration) {
	m.sync(func() error {
		m.AdvanceClock(by)
		return nil
	})
}

// toggleSpeed switches between the speed configured and full speed, and back
func (m *Mac) toggleSpeed() {
	if !m.IsFullSpeed() {
		m.setCycleDuration(0)
		return
	}

	back := m.config.cycleDurationNs
	if back == 0 {
		// Configured for full speed, so go back to the real one
		back = cycleDurationOf(CPUClockMhz)
	}
	m.setCycleDuration(back)
}

/*
toggleAbsoluteMouse switches between putting the pointer of the machine where
the host has its own and pushing it by the movement of the host's.

The movement not yet paid out is dropped on the way in. It was measured
against a pointer that is about to be placed somewhere else, and a mouse being
placed has no use for steps left over from being pushed: they would arrive
after the placing and walk the pointer off it.
*/
func (m *Mac) toggleAbsoluteMouse() {
	absolute := !m.mousePointer.isAbsolute()
	m.mousePointer.setAbsolute(absolute)
	if absolute {
		m.mouse.forgetMovement()
	}
}

// executeCommands runs the pending commands, returning true when the
// emulation has to stop
func (m *Mac) executeCommands() bool {
	for {
		select {
		case c := <-m.commandChannel:
			switch c.getId() {
			case CommandKill:
				if err := m.Close(); err != nil {
					fmt.Println(err)
				}
				return true
			case CommandReset:
				m.reset()
			case CommandPause:
				m.paused.Store(true)
			case CommandStart:
				m.paused.Store(false)
			case CommandPauseUnpause:
				m.paused.Store(!m.paused.Load())
			case CommandToggleCPUTrace:
				m.cpuTrace = !m.cpuTrace
				m.cpu.SetTrace(m.cpuTrace)
			case CommandToggleSpeed:
				m.toggleSpeed()
			case CommandShowSpeed:
				fmt.Printf("Running at %.2f Mhz\n", m.GetCurrentFreqMHz())
			case CommandToggleAbsoluteMouse:
				m.toggleAbsoluteMouse()
			case CommandInsertDiskette, CommandEjectDiskette:
				m.executeDisketteCommand(c)
			case CommandPasteText:
				if text, carried := c.(*commandText); carried {
					m.startPaste(text.text)
				}
			case CommandSync:
				if sync, waited := c.(*commandSync); waited {
					sync.done <- sync.do()
				}
			}
		default:
			return false
		}
	}
}

/*
Close finishes with the machine: a page that was still being printed comes
out rather than being lost, the file server and the LocalTalk of the local
network are left, and what the machine wrote to a diskette whose motor had
not stopped yet, which is when it is written back otherwise, is written. A
program that runs machines with RunFrames calls it when it is done with one;
the frontends' loop calls it on CommandKill.
*/
func (m *Mac) Close() error {
	var errs []error
	if m.printer != nil {
		errs = append(errs, m.printer.close())
	}
	if m.fileServer != nil {
		m.fileServer.Stop()
		m.fileServer = nil
	}
	if m.udp != nil {
		m.udp.Close()
		m.udp = nil
	}
	if m.ethernet != nil {
		errs = append(errs, m.ethernet.Close())
		m.ethernet = nil
	}
	if err := m.FlushDiskettes(); err != nil {
		errs = append(errs, fmt.Errorf("floppy: %w", err))
	}
	return errors.Join(errs...)
}

// executeDisketteCommand runs a change to a drive, reporting what went wrong
// on the standard output. There is nowhere else to put it: the frontend that
// asked for it has gone on with its own frame by now.
func (m *Mac) executeDisketteCommand(c command) {
	command, ok := c.(*commandDiskette)
	if !ok {
		return
	}

	var err error
	if command.id == CommandInsertDiskette {
		err = m.InsertDiskette(command.drive, command.filename)
	} else {
		err = m.EjectDiskette(command.drive)
	}

	if err != nil {
		fmt.Printf("Floppy: %v\n", err)
	}
}
