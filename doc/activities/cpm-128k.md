# CP/M-68K on the Macintosh 128K

[Back to the activities](README.md)

CP/M ran on the 8-bit machines of the late seventies, in memories of 48K or
64K: the system itself in a few kilobytes at the top, and the programs in the
room under it, the *TPA*, the Transient Program Area. The first Macintosh had
128K, twice that, with its screen in it.
[cpm68kmac](https://github.com/ivanizag/cpm68kmac), the CP/M-68K of the
Macintosh Plus, has a second boot diskette since its v1.1, for the 128K and
the 512K: a 400K diskette for their single sided drive, with CP/M just under
the screen of a 128K. That leaves about 40K for the programs, its
documentation says, about what a CP/M machine of 48K had.

This page starts it on izmac's 128K, makes a CP/M disk of a blank diskette in
the second drive, and writes, copies and runs from it. [CP/M-68K on the
Macintosh Plus](cpm.md) goes through the commands in more detail.

## What you need

- **izmac**, started as a 128K with `-model 128k`, which downloads the ROM of
  the 128K by itself the first time and keeps it as `izmac_128k.rom`.
- **`cpm68kmac_400.dsk`**, the 400K boot diskette of CP/M-68K, from the v1.2
  release of cpm68kmac: open
  [its release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) and
  download `cpm68kmac_400.dsk` from its assets. It is in izmac's repository too,
  as
  [test_images/cpm68kmac_400.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/cpm68kmac_400.dsk).
- **A blank diskette**, `data.dsk`, a file of 400K of zeros, made in a
  terminal of your computer:

  ```bash
  dd if=/dev/zero of=data.dsk bs=1024 count=400
  ```

### On a real Macintosh 128K

`cpm68kmac_400.dsk` has to be written on a real 400K diskette, with a device that
writes the magnetic flux, such as an Applesauce or a Greaseweazle, and go in
the internal drive. Not on a Floppy Emu: it is the external drive, and CP/M
started from it looks for its drive A: in the internal one, and reports read
errors on it. For drive B:, a 400K diskette in the external drive has to be
formatted first, as the Finder of a Macintosh does when it initializes one:
CP/M's INIT, in step 3, writes the directory and does not format. [On a real Macintosh
Plus](../real-hardware.md) has more on the devices.

## Start it

1. **Start izmac as a 128K, with the diskette:**

   ```bash
   izmac -model 128k cpm68kmac_400.dsk
   ```

   The ROM reads the start of the diskette and finds CP/M there instead of a
   System. About six seconds after switching on, CP/M is at its prompt,
   `A>`, sooner than on a Plus, which tests eight times the memory first.

   ![CP/M starting on the 128K](images/cpm-128k/starting.gif)

   The lines at the top are this version's own. The keyboard of the 128K
   has no Control key nor Esc: Command does the work of Control, which on
   izmac is the Windows key on a PC, or Alt on either, and Command-[ is Esc.

2. **Type `DIR` and press Return, then `STAT`.** The programs of the
   diskette, fewer than on the diskette of the Plus: Digital Research's
   utilities, with `ED` to edit, `PIP` to copy, `STAT` for the space, `DDT`
   to debug, and `SETUP` and `EJECT` of this version. The 400K of the
   diskette leave 360K for files, and 100K of it are free.

   ![DIR and STAT](images/cpm-128k/dir.png)

## A second drive

3. **Drag `data.dsk` onto izmac's window.** It goes in the second drive, the
   external one a 128K could have at its back, which is drive B: for CP/M.
   **Type `INIT B:`**, and **`Y` and Return** to the question: INIT writes an
   empty CP/M directory on the diskette, and whatever was on it is gone.
   **Then `STAT B:`**: 358K free, all of it but the directory.

   ![INIT B:](images/cpm-128k/init.png)

4. **Type `ED B:HELLO.TXT`**, a file on drive B:. ED says *NEW FILE*. **Type
   `i` and Return**, to insert, and the text, with a Return after each line:

   ```
   Hello from CP/M-68K
   on a Macintosh 128K.
   ```

   ![ED](images/cpm-128k/ed.png)

5. **Press Command-Z to stop inserting, then type `e` and Return**, to save.
   Control-Z also clears the screen of this version.

6. **Type `PIP B:=STAT.68K`**, which copies STAT to drive B:, then **`B:`**
   to make B: the drive the prompt is on, and **`DIR`**, **`TYPE HELLO.TXT`**
   and **`STAT`**. The STAT that answers now is the copy, run from drive B:,
   and it gives the room left on both drives.

   ![Drive B:](images/cpm-128k/drive-b.png)

What is written stays on `cpm68kmac_400.dsk` and `data.dsk` for the next time.
The same diskettes start the 512K, `izmac -model 512k cpm68kmac_400.dsk
data.dsk`, and the Plus.

## What next

[The Macintosh 128K](macintosh-128k.md) starts the same machine with the
diskette it was sold with. [CP/M-68K on the Macintosh Plus](cpm.md) has
the diskette of the Plus, with more programs and 900K for them.
