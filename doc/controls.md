# Keyboard, mouse and the menu

[Back to the manual](manual.md)

## The mouse

**Point at the window and the machine points where you point.** There is
nothing to click on first and nothing to press to get your pointer back: your
own pointer is hidden while it is over the screen, because the machine is
drawing one under it, and comes back as you leave. Your pointer and the
machine's are always in the same place.

That is not how the hardware works, and it is worth knowing why. The Macintosh
mouse is a relative device: it tells the machine how far it has moved and never
where it is, and the ROM keeps the pointer itself. There is no wire to send a
position on. So izmac goes around the mouse and writes the position into the
low memory the ROM keeps the pointer in, sixty times a second, which is what
every emulator of these machines does and what the ROM is happy to be told.
The button is not part of the trick: that is a real line on a real chip.

**The other way is still there.** Start with `-mouse relative` to have the
machine driven as the hardware drives it, by the movement of your pointer
rather than by where it is, or choose *Capture the mouse instead* on the F10
menu to switch over while it runs. Then izmac captures your pointer: **click
on the window** and your own pointer disappears; movement goes to the machine,
and it keeps coming when you reach the edge of your screen. **Right click**
to get it back — the Macintosh mouse has one button, so the right one is
nothing the machine wants. The
title bar says which way round you are, *click to use the mouse* or *right
click releases the mouse*, and says nothing at all when the pointer is simply
following yours.

The captured mouse is the honest one, and the price of it is that the two
pointers drift apart: the machine's is moved by the same amount as yours and
not to the same place. Reach for it if something you are running wants to be
pushed rather than pointed at; otherwise leave the mouse as it is.

**Not on a Macintosh System, it switches by itself.** Writing the position
only works while the ROM's cursor task is the one running the mouse. Linux on
the Plus, [Nugget Linux](https://github.com/ActionRetro/nugget-linux) for one,
has its own mouse driver and its own kernel where those low memory globals
were. izmac tells the two apart by the low memory, and when it finds no
Macintosh System there it writes nothing, switches to the captured mouse and
says so on the console. Click on the window to use the mouse from then on.

Opening the F10 menu gives your pointer back either way, since the menu needs
a pointer to click with.

## The keyboard

Keys are delivered as key presses and releases rather than as characters,
because that is what the hardware sends and the ROM does its own translation.
The layout you get is the United States one the Macintosh keyboard had,
whatever your host keyboard is set to. On a non-US layout, the letters and
digits are where you expect and the punctuation may not be.

The modifiers are not where their names suggest:

| Your keyboard | The Macintosh |
|---|---|
| **Command**, **Windows** or **Super**, either side | **Command**, the clover key |
| **Alt** or **Option**, either side | **Command** as well |
| **Control**, either side | **Option** |
| Shift, either side | Shift |
| Backspace | Backspace |
| The arrow keys | The arrow keys |
| The numeric keypad | The same keys of the keypad |
| Num Lock, where there is one | Clear, the top left key of the keypad |
| Escape | Clear as well |

Two keys of yours give the Macintosh command key because your own system
keeps some combinations for itself: Command-Q and Command-Tab on macOS never
reach the machine, and on most Linux desktops the super key belongs to the
window manager. Whatever your system swallows, the same thing with **Alt**
gets through. So Command-C is Command-C, and Alt-C when it is not.

The interrupt and reset that the programmer's switch gave you are not on the
keyboard at all — reset is on the menu.

**Escape is Clear.** The Macintosh keyboard has no escape key, and the
programs that want one, terminal emulators and CP/M among them, mostly take
the keypad's Clear key for it, so that is what Escape sends.

The keys +, *, / and = of the keypad reach the machine as the Plus keyboard
sent them, as an arrow with the shift key around it. A shift you hold down
yourself is let go with them.

## The emulator keys

These drive izmac rather than the Macintosh. They are function keys because
the Macintosh keyboard has none of them and so cannot want them.

| Key | What it does |
|---|---|
| **F10** | open and close the menu |
| **F9** | show or hide the keyboard under the screen, see below |
| **F11** | force your clipboard into the machine, see below |
| **F12**, **Print Screen** | write the screen to a file, see below |
| **F5** | run as fast as your machine can, and back |
| **Ctrl-F5** | print on the terminal the speed being reached |
| **F4** | show or hide the trace of the processor on the terminal |
| **Ctrl-F2** | reset, as the programmer's switch did |
| **Pause** | stop the machine, and let it go again |

Pause is the key of that name on a PC keyboard; Apple keyboards do not have
one, and there is no other way to pause. The title bar says `PAUSED` while the
machine is stopped, and the screen holds the last frame.

## The keyboard under the screen

**F9**, or *Show the keyboard* on the menu, draws the keyboard of the machine
under its screen, with every key where it is on the real one, and the window
grows to make room for it. Click a key to type it: it goes down when you
press the button and comes up when you let go, so holding it repeats as the
real key does.

It is the keyboard the model came with. The Plus has the M0110A, with the
arrows and the keypad, and the return key an L across two rows. The 128K, the
512K and the 512Ke have the M0110, with no arrows or keypad and an enter key
beside the space bar.

**Shift**, **option** and **command** stay down when clicked, until the next
key you click comes up, so Command-Q is a click on ⌘ and then on Q. Click one
again to let it go without typing anything. **Caps lock** stays down until it
is clicked again, as the real one latches.

Keys you hold on your own keyboard show as down on the drawing too, which
tells you which key of the Macintosh a key of yours is.

While the mouse is captured, the pointer stays on the screen; right click to
get it back and reach the keyboard. When the pointer follows yours, it is
yours as soon as it leaves the screen.

## The menu

**F10** puts a small menu over the screen. It is drawn by izmac rather than
being a menu of your window manager, and it is nothing to do with the menu bar
of the Macintosh at the top of the screen.

Move through it with the **arrow keys** and choose with **Enter** or
**Space**, or point at a line and click. **Escape** or **F10** closes it. The
lines are:

| Line | What it does |
|---|---|
| **Full speed** / **Normal speed** | the same as F5 |
| **Capture the mouse instead** / **Let the pointer follow yours** | switches between the two mice above |
| **Paste from the host** | hands your clipboard to the machine, the same as F11 |
| **Show the keyboard** / **Hide the keyboard** | the same as F9 |
| **Save a screenshot** | writes the screen as it is now, the same as F12 |
| **Reset** | restarts the machine, as the programmer's switch did. Anything unsaved is lost |
| **internal drive** | what is in the internal diskette drive, and eject it |
| **external drive** | the same for the external drive |
| **Close this menu** | closes it |

The drive lines name the diskette in each drive, with `locked` after it if the
image is read only, or say `empty`. Choosing one ejects — see
[Disks and diskettes](disks.md) for when to use that and when to let the
Macintosh do it.

While the menu is up the machine sees neither the keys nor the pointer, and
anything you were holding down is released, so it does not stay held while you
are looking at the menu.

## Shutting down

Choose **Shut Down** from the Special menu of the Finder, the way you would on
the real machine. The Macintosh puts its disks away and then says you may
switch it off; izmac takes that as the power switch, and closes the window two
seconds later. Click **Restart** within those two seconds to stay.

The Systems of 1985 and 1986, such as the one on the MacPaint diskette izmac
starts with when nothing is named, have no such message. Their Shut Down
ejects the diskettes and starts the machine again, which with no disk left
waits for one with the flashing question mark, as the real machine did. izmac
stays open there: drop a diskette on the window to start from it, or close
the window when you are done.

Closing the window yourself works too, and loses nothing that has been saved:
what is still waiting to be written to a diskette is written as it closes. Shut
Down is still the tidier way out, as it was on the real machine, since it is
the System that puts its disks away and closing the window does not ask it.

## Screenshots

**F12**, or **Print Screen** on a keyboard that has one, writes the screen as
it is now to `izmac_<date>-<time>.png` in the working directory, at the real
512 by 342. *Save a screenshot* on the F10 menu does the same thing.

The name is the moment it was taken, so one never overwrites the last. It is
printed on the terminal as well as over the screen for a moment, since the
line over the screen is gone before there is time to copy a name off it.

What is written is the screen of the Macintosh alone. Neither the menu nor the
line it leaves behind is in the file: the picture comes from the frame buffer
rather than from the window, so you can take a shot from the menu without the
menu being in it.

## Copy and paste

The clipboard of the machine and the clipboard of your own system are shared,
both ways. Text only: a picture copied inside the machine is a PICT, a format
nothing on your system reads, so it is left alone rather than replacing what
you had on your clipboard.

**Copying out of the machine.** Copy as you normally would in the application
— Command-C, or Copy on its Edit menu — and the text is on your clipboard a
moment later, ready to paste anywhere. There is nothing to press on the izmac
side.

**Pasting into the machine.** Copy on your system, then click on the izmac
window. Your clipboard is handed to the machine as the window takes the focus,
so by the time you are back in the Macintosh it is already there, and
Command-V in the application pastes it.

It arrives as the clipboard of the Macintosh and not as a burst of typing, so
it pastes into anything that has a Paste on its Edit menu, keeps its line
breaks, and does not depend on the application having a text field ready.

**F11 forces it**, and so does *Paste from the host* on the F10 menu. That is
for when the window never lost the focus: a clipboard manager, a hotkey, a
script, or a copy inside the machine that has replaced what you sent earlier.

Accented characters and the ones the Macintosh does not have are dealt with on
the way. The machine used Mac OS Roman, one byte a character, so the é of a
modern system arrives as the é of a Macintosh; anything with no Macintosh
equivalent — an em dash, a curly quote from a modern editor, an emoji —
arrives as a question mark rather than stopping the paste.

Two things worth knowing when a copy does not turn up, neither of them izmac
being careful:

- **Some applications keep a clipboard of their own** and only publish it when
  they are switched away from, which under MultiFinder and System 7 means
  clicking on another window inside the machine. Until they do there is
  nothing for izmac to see. Switching to the Finder inside the machine and
  back is enough.
- **The clipboard is sometimes written to a file** instead of being kept in
  memory. The System does that when it needs the space, and a clipboard that
  has gone to disk is not picked up.

To keep the two clipboards apart entirely, start izmac with
`-clipboard=false`.

## Sound

The sound comes out of your default audio device with no setting of its own.
The machine's own volume, in the Control Panel, is the volume you get, and the
startup chime is the first thing you hear.
