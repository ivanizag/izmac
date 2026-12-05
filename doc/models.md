# The 128K, the 512K and the 512Ke

[Back to the manual](manual.md)

izmac is a Macintosh Plus unless told otherwise, and with `-model` it is one
of the compact Macintoshes that came before it. They are the same board in
most of what matters: the same 68000 at the same 7.8336 MHz, the same screen,
sound, serial ports and clock chip, the same chips at the same addresses. What
sets them apart is a short list:

| | Plus | 512Ke | 512K | 128K |
|---|---|---|---|---|
| `-model` | `plus` | `512ke` | `512k` | `128k` |
| ROM | 128K, the Plus's | 128K, the Plus's | 64K | 64K |
| Memory | 1 or 4 MB | 512K | 512K | 128K |
| Diskettes | 800K | 800K | 400K | 400K |
| SCSI port | yes | no | no | no |
| Keyboard | with keypad and arrows | without | without | without |
| File system | HFS | HFS | MFS | MFS |

```bash
izmac -model 128k
izmac -model 512k macpaint.dsk
izmac -model 512ke system41.dsk
```

Named with nothing, the 128K and the 512K start the diskette they were sold
with, MacWrite and MacPaint 1.0 with System 0.97 and Finder 1.0, of January
1984: izmac downloads it once, from the [Internet
Archive](https://archive.org/details/AppleMacWriteandPaint), and keeps it as
`izmac_writepaint.dsk`. The 512Ke starts the MacPaint 1.5 diskette of the
Plus.

Each model keeps its own parameter RAM, as each machine had its own clock
chip: `izmac_pram.bin` for the Plus, `izmac_pram_512ke.bin`,
`izmac_pram_512k.bin` and `izmac_pram_128k.bin` for the others, unless
`-pram` names another.

## The ROM

The 128K and the 512K have the first ROM of the Macintosh, of 64K. With
`-model 128k` and no `-rom`, izmac downloads the one the 128K came with, once,
and keeps it as `izmac_128k.rom`; with `-model 512k` it downloads the revision
the 512K came with and keeps it as `izmac_512k.rom`. Both come from the
[Macintosh ROM
archive](https://archive.org/details/mac_rom_archive_-_as_of_8-19-2011) of the
Internet Archive, as the Plus ROM does, and izmac takes either on either
model.

The 512Ke is a 512K with the ROM and the drive of the Plus, which Apple sold
as an upgrade for the 512K and as a machine of its own. It takes the Plus
ROM, `izmac_default.rom`, and works out that it has no SCSI chip as the real
one does.

A ROM of the wrong family is refused: the Plus ROM on a 128K, or the 64K ROM
on a Plus, says which ROM the model takes.

## Diskettes

The 128K and the 512K have the single sided drive, of 400K. It takes 400K
diskettes and nothing else: an 800K one is refused when it is named, or when
it is put in from the menu. The 512Ke reads both, as the Plus does.

The 400K drive is the one whose speed the Macintosh sets itself. The ROM sets
the speed of the motor for each band of tracks, through the sound buffer, and
measures it on the drive's tachometer, which izmac emulates as well. The
`floppy` tracer shows the speed changing as the head moves.

## Files and folders

The 64K ROM reads the flat file system of the first diskettes, MFS, and not
HFS. So on the 128K and the 512K a folder or a file of your computer, and what
an archive holds that is not a disk image, goes on a new 400K MFS diskette
instead of an HFS one:

```bash
izmac -model 128k izmac_writepaint.dsk ~/Documents/Letters
```

```
  Packing 1 file on a new 400K MFS diskette, Letters
  + Letters, a 400Kb diskette, in memory
```

MFS has no folders: the files of the folders inside come out together in the
window of the disk, a name taken twice made different with a number. What does
not fit on 400K is refused, since there is nowhere else on these machines for
it to go. `-persist` keeps the diskette as a file, as with any other, and
names it apart, `izmac_Letters (MFS).dsk`: the Plus keeps its HFS diskette of
the same folder as `izmac_Letters.dsk`, and neither is handed the other's.

On the 512Ke the files go on an 800K HFS diskette, as on the Plus. One that
needs more than a diskette would be a hard disk, which the 512Ke has no port
for.

## What they do not have

- **No SCSI port**: none of the three takes a hard disk image, `-hd`, nor the
  Ethernet adapter, `-ethernet`, which is a SCSI device.
- **No keypad nor arrows** on their keyboard, the first one of the
  Macintosh, which izmac says it is when the ROM asks.
- **Less memory.** Much of the later software needs more than these machines
  have.

## What next

[The Macintosh 128K](activities/macintosh-128k.md) starts one with the
diskette it was sold with, MacWrite and MacPaint 1.0, of January 1984.
