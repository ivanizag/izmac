# izmac

A Macintosh Plus emulator written in Go for macOS, Windows and Linux. Built on
[iz68000](https://github.com/ivanizag/iz68000).

![MacPaint 1.5](doc/Macpaint15.png)

It runs the real ROM and the real software: the processor, the memory, the
video and the sound, the clock with its parameter RAM, the keyboard and the
mouse, the SCSI bus with up to seven disks on it, and both diskette drives,
reading, writing and formatting. The clipboard is shared with the host, and an
ImageWriter II on the printer port turns what the machine prints into images.
Nothing arrives the other way down a serial line, so AppleTalk and the
LaserWriter are out.

The development was assisted by Claude Code based on the architecture of my previous similar pre-AI projects [izapple2](https://github.com/ivanizag/izapple2), [iz6502](https://github.com/ivanizag/iz6502) and [bbz](https://github.com/ivanizag/bbz)

## Installing

No installation required. [Download](https://github.com/ivanizag/izmac/releases)
the archive for Linux, Windows or macOS and run the single executable inside.

On macOS it can also be installed with homebrew:

```bash
brew install ivanizag/tap/izmac
```

For Android there is an application, still to be built from the source: its
[page](frontend/android/README.md) has how, and what it does.

## Running it

izmac with no arguments comes up on MacPaint 1.5, downloading the ROM and a
disk image the first time and keeping both:

```
izmac
```

Or just put the fisk images you want to run, the emulator will automatically what they are, floopies, hard disk images or disk partitions and mount them:

```bash
izmac system.img games.dsk
```

Point at the window and the machine points where you point. **F10** opens the
emulator's menu.

## The manual

More info in the [manual](doc/manual.md) .

| | |
|---|---|
| [The manual](doc/manual.md) | installing izmac, the first run, and what the machine is |
| [Disks and diskettes](doc/disks.md) | where the software comes from, and how to put it in |
| [Keyboard, mouse and the menu](doc/controls.md) | driving the machine and driving the emulator |
| [Printing](doc/printing.md) | the ImageWriter on the printer port, and where the pages go |
| [Ethernet](doc/ethernet.md) | the Asante EN/SC on the SCSI port, and Linux on the Internet |
| [The 128K, the 512K and the 512Ke](doc/models.md) | the compact Macintoshes before the Plus, with `-model` |
| [Command line options](doc/options.md) | every option of both frontends |
| [Speed, the clock and the tracers](doc/advanced.md) | the emulator's own knobs, and the debugging tools |
| [When something goes wrong](doc/troubleshooting.md) | the failures worth recognising |

## Building it

You need [Go](https://go.dev/dl/) 1.26 or newer:

```bash
go run ./frontend/macebiten mydisk.img
```

[Running from the source](doc/manual.md#running-from-the-source) in the manual
has the rest of it, and `doc/plan.md` has the hardware notes and the design
decisions behind the emulator.

## Testing it

```bash
go test ./...          # all of it
go test -short ./...   # without the end to end tests, in seconds
```

The end to end tests, in [`e2e_tests`](e2e_tests), start a Macintosh Plus on
the ROM and the disks in [`test_images`](test_images) and take it through what
a user does: the Finder, the Chooser, printing, AppleShare, two machines on
LocalTalk. They run in parallel, and take a few minutes.
[`test_images/README.md`](test_images/README.md) says what is on each disk and
how they are made.

## Driving it from a program

izmac is a Go package as well as an emulator. A program makes a machine with
`izmac.NewMac`, runs it a frame at a time with `RunFrames`, and reads what it
shows with `Screenshot`, `CurrentApplication` or `MountedVolumes`. Code
that takes the machine over can be tested without a diskette: `LoadAt`
puts it in the RAM, `StartAt` starts the processor on it, and
`SetStepHook` stops `RunFrames` before the instruction of your choice. The
[`operator`](operator) package is someone sitting at it, with the mouse and the
keyboard: it clicks, drags, chooses from menus, types, and waits for an
application to start, as a person would. The end to end tests are written with
it.

The [`activities`](activities) package makes the pictures of the
[activities](doc/activities/README.md): an `Album` of screenshots and GIF
recordings, in the frame they all have. The activities of the documentation
are its tests, and anyone can write more the same way.

## References

- Inside Macintosh*, volume III, chapter 2, "The Macintosh Hardware",
  pages III-17 to III-46, refered as *the book* on the comments.
- Guide to the Macintosh Family Hardware*, 2nd edition
- [mac_rom](https://github.com/jonathanschilling/mac_rom), Jonathan
  Schilling's commented and buildable disassembly
- [Mini vMac](https://www.gryphel.com/c/minivmac/) 
- The `mac128` driver of MAME


While runnng, izmac optionally fetches:
- The ROM from The Internet Archive: [Macintosh ROM archive](https://archive.org/details/mac_rom_archive_-_as_of_8-19-2011), the 64K one of the 128K or the 512K with `-model`
- MacPaint 1.5 from The Internet Archive: [MacPaint 1.5 diskette](https://archive.org/details/mac_Paint_2), or for the 128K and the 512K [MacWrite and MacPaint 1.0](https://archive.org/details/AppleMacWriteandPaint)


