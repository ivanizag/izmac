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

This page goes through it on a real Macintosh Plus and on izmac, where its
pictures were made, and then starts CP/M from the diskette made.

## What you need

### On a real Macintosh Plus

- **A BlueSCSI**, or another SCSI disk emulator that keeps disk images on an
  SD card, on the SCSI port of the Plus.
- **`cpm68kmac_diskmaker.hda`**, the hard disk with System 6.0.8 and CP/M Disk
  Maker, from the v1.2 release of cpm68kmac: open
  [its release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2)
  and download `cpm68kmac_diskmaker.hda` from its assets. **Copy it to the SD
  card, renamed `HD60_512.hda`.** The BlueSCSI takes the disk's place on the
  bus from the name: `HD` for a hard disk, `6` for its SCSI ID, `0` for its
  unit, and `512` for the size of its blocks. If another device already has
  ID 6, use another number from 0 to 6.
- **Any 3½-inch double-density diskette**, *DD* or *2DD*, the 800K kind.
  Everything on it is erased, so an old one does. A high-density one, *HD*,
  with a second square hole across from the write-protect tab, is made for
  the 1.44 MB drives of later Macintoshes, not for the drive of the Plus.

### On izmac

- **`cpm68kmac_diskmaker.hda`**, downloaded from
  [the release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) as
  above.
- **A blank diskette**, `mycpm.dsk`, a file of 800K of zeros, made in a
  terminal of your computer:

  ```bash
  dd if=/dev/zero of=mycpm.dsk bs=1024 count=800
  ```

## Make the diskette

1. **Start the Macintosh from the hard disk.** On a real Plus, switch it on
   with the BlueSCSI connected and no diskette in the drive. On izmac:

   ```bash
   izmac cpm68kmac_diskmaker.hda
   ```

   The Macintosh starts System 6 from it. **Double-click the disk, *CP/M
   Maker*, at the top right.** It has CP/M Disk Maker, a *Read Me*, and
   TeachText to read it with.

   ![The disk](images/cpm-disk-maker/disk.png)

2. **Double-click *CP/M Disk Maker*.** It says what it does, and waits for a
   diskette.

   ![Waiting for a disk](images/cpm-disk-maker/waiting.png)

3. **Put the blank diskette in the drive**: push it into the slot of a real
   Plus, or drag `mycpm.dsk` onto izmac's window. CP/M Disk Maker sees it,
   and since whatever is on it will be erased, it asks first: Return to go
   on, E to eject it.

   ![A disk in the drive](images/cpm-disk-maker/disk-in.png)

4. **Press Return.** It formats the diskette, writes CP/M on it, reads it
   all back to check it, and ejects it. It takes a little under two minutes,
   here at ten times the speed:

   ![Making the diskette](images/cpm-disk-maker/making.gif)

   The diskette is the same, byte for byte, as `cpm68kmac.dsk`, the boot
   diskette of the same release. Another blank diskette put in now would
   make another one.

5. **Press Command-Q to quit.** On izmac, Command is the Windows key on a
   PC, or Alt on either.

   If the diskette goes into the drive now, in the Finder, the Finder does
   not know what it is, and offers to initialize it, which would erase
   CP/M. **Always click *Eject* there.**

   ![This is not a Macintosh disk](images/cpm-disk-maker/not-a-macintosh-disk.png)

## Start CP/M from it

6. **Start the Macintosh again with the diskette in the drive.** On a real
   Plus, choose *Shut Down* from the Special menu, switch it off, put the
   diskette in, and switch it on: the Macintosh tries the drive before the
   SCSI disks, so the BlueSCSI can stay connected. On izmac, close it and
   start it with the diskette:

   ```bash
   izmac mycpm.dsk
   ```

   The diskette starts CP/M. **Type `DIR`**: the programs of the boot
   diskette.

   ![CP/M from the diskette made](images/cpm-disk-maker/cpm.png)

## What next

[CP/M-68K on the Macintosh Plus](cpm.md) goes on from the `A>` prompt.
