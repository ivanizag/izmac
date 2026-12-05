# Command line options

[Back to the manual](manual.md)

izmac comes in two frontends. `macebiten` is the windowed one, the emulator
proper, and is what the releases ship as `izmac`. `headless` runs the machine
without a window and reports on the terminal; it is a debugging tool and is
not shipped, so you only have it if you build from the source.

```bash
izmac [options] [disk images...]

go run ./frontend/macebiten [options] [disk images...]
go run ./frontend/headless  [options] [disk images...]
```

**The options come first.** A name without a dash ends them, and everything
after it is taken as a disk image.

Any file named without an option is a disk image, and izmac works out from the
image itself whether it is a hard disk or a diskette. It can also be an
archive, BinHex, MacBinary, zip, StuffIt and the like, and the disk images in it
are attached. A folder, or a file that is no disk image, goes on a new volume
of its own. See [Disks and diskettes](disks.md). Name none at all and izmac fetches a MacPaint
diskette to boot from, once, and keeps it as `izmac_macpaint.dsk`; as a 128K
or a 512K it fetches the MacWrite and MacPaint 1.0 diskette of 1984 instead,
and keeps it as `izmac_writepaint.dsk`.

## The machine

Both frontends take all of these.

| Option | Default | Meaning |
|---|---|---|
| `-model <model>` | `plus` | the Macintosh to be: `plus`, `512ke`, `512k` or `128k`. See [The 128K, the 512K and the 512Ke](models.md) |
| `-rom <file>` | `izmac_default.rom` | the ROM image: the Plus ROM, 128Kb, for the Plus and the 512Ke, and the 64Kb one for the 128K and the 512K, whose defaults are `izmac_128k.rom` and `izmac_512k.rom`. If the option is not given and the file is not there, it is downloaded once |
| `-hd <file>` | | a hard disk image for the SCSI bus, or an archive holding one. Repeat it for more than one, up to seven |
| `-floppy <file>` | | a 400K or 800K diskette image, plain or DiskCopy 4.2, or an archive holding one, to put in a drive. Repeat it for the external drive as well |
| `-appletalk <network>` | off | turn AppleTalk on, on the printer port: `local` for a LocalTalk network with nothing else on it, `host` for one with the other izmacs on this computer, `udp` for LocalTalk over UDP on your local network, with other izmacs and Mini vMacs. The printer moves to the modem port. See [AppleTalk](appletalk.md) |
| `-ethernet <network>` | off | put an Asante EN/SC Ethernet adapter on the SCSI bus, at the id 6: `nat` for a network of izmac's own that reaches yours through your computer's sockets, with the machine at `10.0.2.15`. See [Ethernet](ethernet.md) |
| `-share <folder>` | | serve a folder of your computer to the machine as an AppleShare volume, to read and write, with a file server on the AppleTalk network. Turns AppleTalk on. See [AppleTalk](appletalk.md) |
| `-sharename <name>` | the name of your computer | the name the file server of `-share` goes by in the Chooser |
| `-persist` | off | keep the disk images unpacked out of an archive, mended, or made for loose files and folders, as `izmac_` files on the working directory, writable and found again on the next run. Without it they are held in memory, and lost with whatever was written to them when izmac stops. See [Disks and diskettes](disks.md) |
| `-scsidriver <file>` | `izmac_hddriver.rom` | a disk image to borrow a SCSI driver from, for hard disk images that carry none of their own. If the option is not given and the file is not there, one is downloaded the first time a disk needs it. See [Disks and diskettes](disks.md) |
| `-ram <kb>` | `1024` | the memory size of the Plus in Kb, `1024` or `4096`. Those are the two the real machine could be built with. The other models have what they came with: 512 the 512K and the 512Ke, 128 the 128K |
| `-mouse <how>` | `absolute` | `absolute` puts the pointer of the machine where yours is, `relative` pushes it by the movement of yours the way the hardware does, with your pointer captured by the window. See [Keyboard, mouse and the menu](controls.md) |
| `-speed <mhz>` | `plus` | `plus` for the real 7.8336 MHz, `full` for as fast as your machine goes, or a number of Mhz |
| `-pram <file>` | `izmac_pram.bin` | where the parameter RAM is kept between runs. The other models keep theirs apart by default, in `izmac_pram_512ke.bin`, `izmac_pram_512k.bin` and `izmac_pram_128k.bin` |
| `-clipboard` | on | share the clipboard with your system, both ways. `-clipboard=false` keeps them apart. See [Keyboard, mouse and the menu](controls.md) |
| `-printer <what>` | `imagewriter` | what is on the serial port: `imagewriter` for pages as images, `raw` to keep the bytes as they come, `none` for nothing. See [Printing](printing.md) |
| `-printerport <port>` | `printer`, or `modem` with AppleTalk on | the port the printer is on, `printer` or `modem` |
| `-printerfile <name>` | | where the printer writes: the file the raw mode appends to, or the prefix the page images are named after. Each mode has its own default |
| `-wallclock` | off | read the clock from the host every time, instead of starting from it and counting the machine's own seconds |
| `-starttime <time>` | | start the machine at a date and time, written `"1987-03-02 10:00:00"`, instead of at yours. The clock and the file server of `-share` both count the machine's own seconds from it, so that two runs given the same disks and the same input do the same. Not with `-wallclock` |
| `-trace <list>` | | tracers to turn on, comma separated: `cpu`, `toolbox`, `sadmac`, `scsi`, `floppy` |
| `-profile` | off | write a CPU profile of the emulator itself |
| `-h` | | print the options and exit |

`-speed`, `-wallclock`, `-trace` and `-profile` are covered in
[Speed, the clock and the tracers](advanced.md).

## The headless frontend only

`headless` runs a fixed number of frames, prints where the machine ended up —
the registers, the instructions around the program counter, the cycles run —
and exits. It is how a change is checked without watching it.

| Option | Default | Meaning |
|---|---|---|
| `-frames <n>` | `60` | frames to run before reporting. A frame is a sixtieth of a second to the machine, however long it takes here |
| `-png <file>` | | write the screen as it ended up to a PNG file |
| `-disasm <hex>` | | disassemble from this address instead of running |
| `-disasmcount <n>` | `16` | how many instructions to disassemble |
| `-watch <hex>` | | report every write to a range of memory, with the instruction that made it |
| `-watchlen <n>` | `4` | the length of that range |

```bash
# Boot far enough to see the Finder, and keep the screen
go run ./frontend/headless -frames 600 -png screen.png system.img

# What is at the reset vector
go run ./frontend/headless -disasm 400000 -disasmcount 32

# Who is writing over the tick counter
go run ./frontend/headless -watch 16a -watchlen 4 -frames 120 system.img
```

## Examples

```bash
# The simplest thing that works
izmac mydisk.img

# Three disks on the SCSI bus, as ids 0, 1 and 2
izmac system.img work.img scratch.img

# A diskette in the internal drive and a hard disk on the bus
izmac -floppy system.dsk mydisk.img

# Your own ROM, four megabytes, and a boot at full speed
izmac -rom macplus.rom -ram 4096 -speed full mydisk.img

# Keep this machine's settings apart from the others
izmac -pram work-pram.bin work.img

# Print to the modem port instead, and keep the bytes rather than the pages
izmac -printer raw -printerport modem work.img
```
