# On a real Macintosh Plus

[Back to the manual](manual.md)

izmac and a real Macintosh Plus take the same disks: the images izmac runs
are what a real disk held, byte for byte, and the activities can be done on
the real machine. What izmac does with a file name, the real machine needs a
device for. This page says which devices, which of izmac's files go on them
and how, and what only izmac does.

## Diskettes

A Macintosh Plus reads 400K and 800K diskettes, 3½-inch, double density:
*DD* or *2DD* on the label. High-density diskettes, *HD*, with a second
square hole across from the write-protect tab, are for the 1.44 MB drives of
later Macintoshes.

There are two ways to give it a diskette image.

**Write a real diskette.** The 800K format of the Macintosh is its own, and a
PC's drive cannot write it. It takes another Macintosh of the age with its
own drive, or a device that writes the magnetic flux itself, such as an
Applesauce or a Greaseweazle with a 3½-inch drive.

**Or use a Floppy Emu**, from [Big Mess o'
Wires](https://www.bigmessowires.com/floppy-emu/). It plugs into the
diskette port at the back of the Plus, the 19-pin one, and pretends to be the
external drive, with the images on an SD card. Its manual covers it all;
what matters here:

- It comes with firmware for the Apple II. The Macintosh needs its
  Macintosh firmware, from the same site.
- Plug it in with the Macintosh switched off. Its manual warns that plugging
  it in with the power on may damage it.
- The SD card is FAT32, up to 32 GB, with the images as files on it. A
  menu on the Floppy Emu's screen, with its three buttons, chooses which one
  is in the drive.
- It takes raw images of 400K and 800K (409 600 or 819 200 bytes), which is
  what izmac's `.dsk` files are, and DiskCopy 4.2 images. On the Plus it
  does not take 1.4 MB ones.
- The Macintosh ejects the diskette, from the Finder, as with a real one.
- The Plus starts from it as from the external drive.

## Hard disks

**A BlueSCSI**, or another SCSI disk emulator such as a ZuluSCSI, plugs into
the SCSI port of the Plus, the 25-pin one, and keeps hard disk images on an
SD card. From the [BlueSCSI
wiki](https://github.com/BlueSCSI/BlueSCSI-v2/wiki/Usage):

- The SD card is exFAT or FAT32, with the images in its top folder.
- The name of an image says where it goes: `HD60_512.hda` is a hard disk
  (`HD`) at SCSI ID 6 (`6`), unit 0 (`0`), with blocks of 512 bytes. The
  Macintosh is ID 7, so a disk takes 0 to 6, a different one each.
- The Plus does not give power to the SCSI bus, as later Macintoshes do: a
  BlueSCSI on a Plus needs its own, from a USB power adapter. The wiki has a
  settings file for the Plus too, on its Compatibility page, since the SCSI
  of the Plus is an early one.
- **A disk image needs Apple's partition map and a SCSI driver on it** to
  start the Macintosh, or even to appear on its desktop: the ROM loads the
  driver from the disk itself. A disk formatted by Apple HD SC Setup, on
  izmac or on a real Macintosh, has both.

**A Floppy Emu takes hard disks as well**, in its hard disk mode, as the
HD20, Apple's hard disk for the diskette port. The Plus has what that needs
in its ROM, and starts from it. In that mode the Floppy Emu also takes a
bare volume, with no partition map nor driver, which a BlueSCSI does not,
and images up to 2 GB. Its manual has a bare volume named `.dsk`, and a
formatted disk `.hda` or `.img`: rename `system6.img` `system6-hd.dsk` for it.

## izmac's files on the real machine

| What izmac is given | On a real Macintosh Plus |
|---|---|
| A diskette image, `.dsk`, 400K or 800K, raw or DiskCopy 4.2 | as it is, on a Floppy Emu, or written on a real diskette |
| A hard disk image formatted with a driver, such as `system7.img` and the CP/M disks | as it is, on a BlueSCSI renamed like `HD60_512.hda`, or on a Floppy Emu in hard disk mode |
| A bare volume, such as `system6.img`: izmac makes up the driver it lacks | on a Floppy Emu in hard disk mode; not on a BlueSCSI |
| An archive, `.sit`, `.hqx`, `.zip`, `.sea.hqx` | the disk izmac unpacks it onto, kept with `-persist` (below) |
| A folder of your computer | the same: a disk kept with `-persist` |

To tell a formatted disk from a bare volume, look at its first two bytes: a
formatted disk starts with `ER`, the partition map's driver descriptor.

```bash
head -c 2 system7.img; echo
```

### A System 6 hard disk for a BlueSCSI

`system6.img`, the System 6 disk of many activities, is a bare volume. For a
BlueSCSI, make a System 6 disk on izmac instead, the way a new hard disk was
made then: [Installing System 6 on a hard disk](activities/installing.md)
formats an empty one with Apple HD SC Setup, which puts the partition map
and the driver on it, and installs System 6 from its diskettes. The
`blank.img` it leaves is ready for the BlueSCSI's card, renamed
`HD60_512.hda`. It has what the Installer puts on a disk, so its desktop
differs from the pictures of the activities.

### Making disk images with izmac

izmac unpacks an archive, or packs a folder, onto a disk in memory. With
`-persist` it keeps that disk as a file, which is then an image like any
other:

```bash
izmac -persist bolojolopak.sit
izmac -persist Letters
```

The first time they run, these write `izmac_bolojolopak.dsk` and
`izmac_Letters.dsk` beside izmac. What fits on a diskette is a raw 800K
diskette image, for a Floppy Emu or a real diskette. What does not is a
bare volume, for a Floppy Emu in hard disk mode. izmac writes them as it
starts, and says so.

A diskette image made from files has no System on it, so it does not start
the Macintosh: start from another disk, and use it from the Finder.

## The 128K, the 512K and the 512Ke

izmac's `-model` makes it one of the [compact Macintoshes before the
Plus](models.md), and their disks go the same way on the real machines, with
less choice: none of them has a SCSI port, so a BlueSCSI is out and diskettes
are all there is. The 128K and the 512K read 400K diskettes only, and the
diskettes izmac makes for them with `-persist`, of MFS, are 400K; the 512Ke
reads 800K ones too.

## What only izmac does

Some things in the activities are izmac's own, and a real Plus needs real
hardware, or cannot do them at all:

- **Downloading the ROM and MacPaint by itself.** A real Plus has its ROM,
  and the MacPaint diskette is on the Internet Archive as `Paint_2.dsk`,
  in [its item](https://archive.org/details/mac_Paint_2).
- **Printing to an image.** izmac's ImageWriter writes each page as a PNG.
  A real Plus prints on a real ImageWriter or ImageWriter II, on the
  printer port, with a serial cable.
- **A folder of your computer as a server**, with `-share`. izmac is the
  AppleShare server itself. A real Plus would need an AppleTalk network to
  a computer running a server such as Netatalk, which is beyond these
  pages. For files, use a disk made with `-persist` instead.
- **Two Macintoshes on LocalTalk**, with `-appletalk host`. Two real ones
  need LocalTalk or PhoneNet connectors on their printer ports, and a cable
  between them.
- **Ethernet**, with `-ethernet nat`. izmac is an Asante EN/SC on the SCSI
  bus, and the router of a small network of its own, `10.0.2.2`. A real
  Plus needs a real EN/SC, or another SCSI Ethernet adapter with its own
  driver, and then has the addresses of your network, not izmac's.
- **Pasting from your computer, dropping files on the window, the F10
  menu** and the rest of [the controls](controls.md) that drive the
  emulator rather than the machine.
- **Memory.** izmac's `-ram 4096` is a Plus with four megabytes, its most.
  A real one has what is on its board: one megabyte as it came, more with
  SIMMs.
