# CP/M-68K on the Macintosh Plus

[Back to the activities](README.md)

Before the IBM PC and MS-DOS, the business microcomputers of the late
seventies ran **CP/M**, Gary Kildall's operating system, from his company
Digital Research. It ran on machines of many makers with an 8080 or a Z80,
and WordStar, dBASE II and Microsoft's BASIC were written for it. CP/M is a
prompt, `A>`, where commands are typed, and a few of them built in: `DIR` to
list the files, `TYPE` to show one, `ERA` to erase one, `REN` to rename one.
The rest are programs on the disk, `PIP` to copy, `STAT` for the space
left, `ED` to edit.

Digital Research made a version for Motorola's 68000, **CP/M-68K**, for the
machines that followed. The Macintosh has the same processor, and in 2026
[cpm68kmac](https://github.com/ivanizag/cpm68kmac) brought CP/M-68K 1.3 to
the Macintosh Plus. It starts from its own diskette instead of the System,
and draws its 80 columns on the screen itself, in the letters of Monaco, the
Macintosh's font of fixed width.

This page starts it, looks at what is on the diskette, and writes, copies
and erases a file.

## What you need

**`cpm68kmac.dsk`**, the boot diskette of CP/M-68K, from the v1.2 release of
cpm68kmac: open
[its release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) and
download `cpm68kmac.dsk` from its assets. It is in izmac's repository too, as
[test_images/cpm68kmac.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/cpm68kmac.dsk).
[Making the CP/M diskette with CP/M Disk Maker](cpm-disk-maker.md) makes
the same diskette on the Macintosh itself, as on a real Plus.

### On a real Macintosh Plus

Write `cpm68kmac.dsk` on a real diskette, as [Making the CP/M diskette with
CP/M Disk Maker](cpm-disk-maker.md) does on the Macintosh itself, for the
internal drive. Not on a Floppy Emu: it is the external drive, and CP/M
started from it looks for its drive A: in the internal one. [On a real
Macintosh Plus](../real-hardware.md) has more.

## Start it

1. **Start izmac with the diskette**:

   ```bash
   izmac cpm68kmac.dsk
   ```

   The Macintosh reads the start of the diskette and finds a program there
   that loads CP/M, not the System, and the smiling Macintosh gives way to
   CP/M's own screen. A dozen seconds after switching on, CP/M is waiting
   at its prompt, `A>`: the diskette is drive A.

   ![CP/M starting](images/cpm/starting.gif)

   The lines at the top are this version's own: which it is, the keyboard
   it is set for, and the keys that stand in for those the Macintosh lacks. CP/M
   programs use the Control key, and the Plus has none: the Command key
   does its work, which on izmac is the Windows key on a PC, or Alt on
   either.

## Look around

2. **Type `DIR` and press Return.** The files of the diskette, five on a
   line. A CP/M name is up to eight letters and a type of three: `COM` for
   an 8080 program, `68K` for a program of the 68000, `TXT` for text. On
   this diskette all but one are programs, Digital Research's own
   utilities among them, and two editors, `ME` and `TE`. `ME.TXT` is the
   help of `ME`.

   ![DIR](images/cpm/dir.png)

3. **Type `STAT`.** STAT, for status, says how much of the diskette is
   left: 258K of its 800K. `RW` means it can be written to.

   ![STAT](images/cpm/stat.png)

## A file of your own

4. **Type `ED HELLO.TXT`.** ED is Digital Research's line editor, the one
   that came with every CP/M, and since there is no such file it says *NEW
   FILE*. Its prompt is an asterisk. **Type `i`**, for insert, and Return,
   and then the text, with a Return after each line:

   ```
   Hello from CP/M-68K
   on a Macintosh Plus.
   ```

   ED numbers the lines as they are typed.

   ![ED](images/cpm/ed.png)

5. **Press Command-Z to stop inserting, then type `e` and Return.** E, for
   end, saves the file and goes back to the prompt. Control-Z also clears
   the screen of this version, so the screen starts again from the top.

6. **Type `TYPE HELLO.TXT`**, to see it, **then `PIP COPY.TXT=HELLO.TXT`.**
   PIP, the Peripheral Interchange Program, copies files, and its order is
   the other way round from what one might expect: where to, an equals
   sign, and where from. **Then `DIR *.TXT`**: the asterisk stands for any
   name, so it lists the text files, and the copy is there.

   ![PIP](images/cpm/pip.png)

7. **Type `ERA COPY.TXT`**, to erase the copy, **and `DIR *.TXT` again.**
   CP/M asks nothing and keeps nothing: the file is gone.

   ![ERA](images/cpm/era.png)

## Settings

8. **Type `SETUP`.** It is a program of this version, for the keyboard
   layout and the background: K changes one and B the other, and S saves
   them on the diskette. **Type `Q`** to leave them as they were.

   ![SETUP](images/cpm/setup.png)

What is written on the diskette stays on `cpm68kmac.dsk`, for the next time,
and izmac can be closed at the prompt.

## What next

[Writing in WordStar](wordstar.md), [Programming in C on
CP/M-68K](alcyon-c.md) and [Zork I on CP/M](zork.md) start CP/M from its
software disk, with the programs of CP/M's day. [CP/M-68K on the Macintosh
128K](cpm-128k.md) starts it on the first Macintosh, from a 400K diskette.
