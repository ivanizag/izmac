# The Macintosh 128K

[Back to the activities](README.md)

The first Macintosh, of January 1984, had 128K of memory, a ROM of 64K, one
single sided drive of 400K, and no hard disk. MacWrite and MacPaint came with
it, on a diskette with a System of its own, which started the machine with
them. The 512K of later that year was the same machine with four
times the memory; the Macintosh Plus of 1986, the machine izmac is otherwise,
doubled the ROM and the diskettes and added the SCSI port.

This page starts izmac as a 128K, with that diskette, as it was in January
1984: the System 0.97 and the Finder 1.0 of the first machines, a drawing in
MacPaint 1.0, and then a folder of your own computer on a diskette the 128K
can read.

## What you need

Nothing but izmac. Started as a 128K with no disk named, it downloads by
itself, the first time, both things the page needs:

- **the ROM of the 128K**, from the [Macintosh ROM
  archive](https://archive.org/details/mac_rom_archive_-_as_of_8-19-2011) of
  the Internet Archive, kept as `izmac_128k.rom`;
- **the MacWrite and MacPaint diskette**, with its System, the diskette of
  [MacWrite and MacPaint 1.0](https://archive.org/details/AppleMacWriteandPaint)
  at the Internet Archive, kept as `izmac_writepaint.dsk`.

### On a real Macintosh 128K

`izmac_writepaint.dsk` goes on a Floppy Emu, on the diskette port at the back, or
written on a real 400K diskette; the drive of a 128K or a 512K reads no other.
The diskette of a folder in step 7 is made with `izmac -model 128k -persist`
and goes the same way. [On a real Macintosh Plus](../real-hardware.md) has the
Floppy Emu.

## Start it

1. **Start izmac as a 128K:**

   ```bash
   izmac -model 128k
   ```

   `-model 128k` is the machine: the 64K ROM, the 128K of memory and the
   400K drive. With no disk named, izmac puts the diskette of 1984 in the
   drive, downloading it the first time. The Macintosh tests its memory, finds the diskette, and shows
   the happy Macintosh and *Welcome to Macintosh* while the System loads.

   ![Starting](images/macintosh-128k/starting.gif)

   The diskette is the only disk the machine has, and everything comes off
   it, a little slower than on a Plus: the Finder takes a while to put up the
   disk and the Trash.

2. **Double-click the disk**, *Write/Paint*, at the top right. On it are
   MacWrite, MacPaint and the Font Mover, a *Sample Memo*, the *System
   Folder*, and the *Empty Folder* every disk of the first Finder had, to make
   a folder of by copying it.

   ![The diskette](images/macintosh-128k/disk-window.png)

   The diskette is full: 351K of its 400K are taken, and 49K are left for
   whatever is made with it.

3. **Choose *About the Finder…*, the first item of the Apple menu**, the
   apple at the left of the menu bar. This is the first Finder, of the 18th
   of January 1984. Click to make it go away.

   ![About the Finder](images/macintosh-128k/about-the-finder.png)

## Draw

4. **Double-click MacPaint**, on the drawing of its icon: the Finder of 1984
   takes a click on what is drawn, not on the empty corners around it.
   MacPaint opens with a new picture, *untitled*. It takes about twenty
   seconds to load, with the watch as the pointer.

5. **Click the filled oval, the right one of the eighth row of tools**, the
   bricks in the palette at the bottom, and drag across the picture. The
   oval follows the pointer behind it, on a machine this slow, and is filled
   with the bricks when the button is let go.

   ![An oval of bricks](images/macintosh-128k/oval.gif)

6. **Click the letter tool, the *A* at the top right of the tools, choose 24
   from the FontSize menu, and wait for the pointer to come back**: the size
   is loaded from the diskette. Then **click over the oval and type** *Hello,
   1984*.

   ![Hello, 1984](images/macintosh-128k/painting.png)

   A click made while MacPaint is still loading the size is thrown away, and
   what is typed after it goes nowhere: wait for the pointer.

## A diskette of your own

7. **Close izmac, and start it again with a folder of your computer** after
   the diskette, *Letters* here, with a text file in it, *Read Me.txt*:

   ```bash
   izmac -model 128k izmac_writepaint.dsk Letters
   ```

   The diskette is named now, since a folder is named too.

   The ROM of the 128K reads the flat file system of the first diskettes,
   MFS, and not the HFS of the Plus. So izmac puts the files of the folder on
   a new 400K MFS diskette, in the second drive, the external one a 128K
   could have on the port at its back. **Double-click *Letters*.**

   ![The folder on a diskette](images/macintosh-128k/letters.png)

   MFS has no folders: the files of the folders inside come out together in
   the window. The *Empty Folder* is the Finder's own, as on the other
   diskette. Add `-persist` and izmac keeps the diskette as
   `izmac_Letters (MFS).dsk`, for a real 128K: MFS, since the Plus keeps
   the HFS diskette of the same folder as `izmac_Letters.dsk`.

## What next

[The 128K, the 512K and the 512Ke](../models.md) has the other models of
`-model`, and what each of them changes. [The 1984 experience](first-steps.md)
goes on with the Finder, on the System of 1985 that the Plus starts, and
[CP/M-68K on the Macintosh 128K](cpm-128k.md) starts another system on the
same machine.
