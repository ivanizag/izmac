# Linux on a Macintosh Plus

[Back to the activities](README.md)

Linux was never meant for a machine like the Plus. It grew up on processors
with a memory management unit, which keeps each program in a space of its
own, and the Plus's 68000 has none. But Linux has long had a way of running
without one, from the uClinux project, and in 2026 the **Nugget Linux**
project brought a Linux kernel of the day to a stock Macintosh Plus with four
megabytes: a shell, its commands and, with a second diskette, networking and
a desktop, all from 800K diskettes.

This page starts it from its single diskette, which has the shell and
nothing else, and takes a look around.

## What you need

- **`linux-plus.dsk`**, the single diskette of Nugget Linux 0.5, from izmac's
  repository: open
  [test_images/linux-plus.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/linux-plus.dsk)
  and click *Download raw file*. It is the one of its
  [release](https://github.com/ActionRetro/nugget-linux/releases/tag/v0.5).

## Start it

1. **Start izmac with the diskette, and four megabytes**:

   ```bash
   izmac -ram 4096 linux-plus.dsk
   ```

   Nugget Linux needs all four, and stops with a message on less. The screen
   stays black for about 25 seconds, while the ROM tests the memory, and then
   the diskette starts the machine: Nugget's own loader reads it, with a bar
   that fills as it goes.

   ![Reading the diskette](images/linux/loading.png)

2. **Wait while it unpacks.** The kernel is on the diskette compressed, and
   the loader unpacks it into memory. It says it takes about a minute, and
   it does.

   ![Unpacking](images/linux/unpacking.png)

3. **Watch the kernel start.** It says what it finds as it goes: a
   Macintosh Plus, a 68000 without MMU, and a speed it measures in
   BogoMIPS, under one.

   ![The kernel starting](images/linux/kernel.png)

4. **Wait for the prompt**, a couple of minutes after switching on. The line
   under the name says how the keys of the Macintosh keyboard stand in for
   those Linux expects: Command is Ctrl, and Option is Alt.

   ![The shell](images/linux/shell.png)

   On izmac, Command is the Alt key, or the Windows key on a PC, and Option
   is the Control key. So Linux's Ctrl is your Alt, and its Alt your Control:
   Ctrl-C, which stops a command, is Alt-C here.

## Look around

5. **Type `fetch` and press Return.** Nugget's own fetch, the program that
   sums a system up, shows a kernel of version 7.3.5, a 68000 at 7.83 MHz,
   a screen of 512 by 342 in one bit, and half a megabyte of the memory in
   use.

   ![fetch](images/linux/fetch.png)

   Type `clear` before each of the next commands to start from an empty
   screen.

6. **Type `free`.** The memory in kilobytes: 2540 for Linux to use, of the
   4096 of the machine, and most of it free.

   ![free](images/linux/free.png)

7. **Type `ps`.** Thirteen processes. The names in brackets are the kernel's
   own; `init` started the rest, and `/bin/sh` is the shell you are typing
   at.

   ![ps](images/linux/ps.png)

8. **Type `ls /; ls /bin`.** The top of the files, and the commands. They are
   almost all one program, BusyBox, under many names: a whole set of Unix
   commands that fits in a few hundred kilobytes, on a disk of the kernel's
   that is read only.

   ![ls](images/linux/ls.png)

There is nothing to save before switching off: the files are on a disk that
cannot be written. Close izmac's window when you are done.

## What next

[The Nugget desktop](nugget-desktop.md) starts the second diskette's
desktop, with windows and a mouse, and [Linux on the
Internet](linux-network.md) puts the same Plus on the network.
