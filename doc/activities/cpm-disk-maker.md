# Making the CP/M diskette with CP/M Disk Maker

[Back to the activities](README.md)

CP/M-68K for the Macintosh Plus starts from a diskette of its own, which is
not a Macintosh disk: CP/M is on its first tracks, where a Macintosh disk
has its boot blocks and directory, and the Finder cannot copy it. A modern
computer seldom has a drive that writes 800K Macintosh diskettes. So
[cpm68kmac](https://github.com/ivanizag/cpm68kmac) gives a real Plus another
way: a hard disk image for a SCSI disk emulator such as the BlueSCSI, which
keeps it on an SD card. It starts the Macintosh in System 6.0.8, and has a
small application on it, **CP/M Disk Maker**, which writes the CP/M diskette
on a blank one.

This page does it on izmac, as on the real machine, and then starts CP/M
from the diskette made.

## What you need

- **`cpm68kdiskmaker.hda`**, the hard disk with CP/M Disk Maker, from the
  v1.0 release of cpm68kmac: open
  [its release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.0)
  and download `cpm68kdiskmaker.hda` from its assets.
- **A blank diskette**, `mycpm.dsk`, a file of 800K of zeros, made in a
  terminal of your computer:

  ```bash
  dd if=/dev/zero of=mycpm.dsk bs=1024 count=800
  ```

## Make the diskette

1. **Start izmac with the hard disk**:

   ```bash
   izmac cpm68kdiskmaker.hda
   ```

   The Macintosh starts System 6 from it. **Double-click the disk, *CP/M
   Maker*, at the top right.** It has CP/M Disk Maker, a *Read Me*, and
   TeachText to read it with.

   ![The disk](images/cpm-disk-maker/disk.png)

2. **Double-click *CP/M Disk Maker*.** It says what it does, and waits for a
   diskette.

   ![Waiting for a disk](images/cpm-disk-maker/waiting.png)

3. **Drag `mycpm.dsk` onto izmac's window.** It goes into the drive, as a
   diskette pushed into the slot, and CP/M Disk Maker sees it. On a real
   Macintosh, whatever was on the diskette would be erased, so it asks
   first: Return to go on, E to eject it.

   ![A disk in the drive](images/cpm-disk-maker/disk-in.png)

4. **Press Return.** It formats the diskette, writes CP/M on it, reads it
   all back to check it, and ejects it. It takes a little under two minutes,
   here at ten times the speed:

   ![Making the diskette](images/cpm-disk-maker/making.gif)

   The diskette is the same, byte for byte, as `cpm68k.dsk`, the boot
   diskette of the same release. Another blank diskette dragged in now
   would make another one.

5. **Press Command-Q to quit**, Command being the Windows key on a PC, or
   Alt on either.

   If the diskette goes into the drive now, in the Finder, the Finder does
   not know what it is, and offers to initialize it, which would erase
   CP/M. **Always click *Eject* there.**

   ![This is not a Macintosh disk](images/cpm-disk-maker/not-a-macintosh-disk.png)

## Start CP/M from it

6. **Close izmac, and start it again with the diskette**:

   ```bash
   izmac mycpm.dsk
   ```

   The Macintosh starts from the diskette, and the diskette starts CP/M.
   **Type `DIR`**: the programs of the boot diskette.

   ![CP/M from the diskette made](images/cpm-disk-maker/cpm.png)

On a real Plus, the hard disk image goes on the BlueSCSI's SD card instead,
and the diskette is a real one. CP/M starts from a diskette in the drive
even with the hard disk on the SCSI bus, since the Macintosh tries the
drive first.

## What next

[CP/M-68K on the Macintosh Plus](cpm.md) goes on from the `A>` prompt.
