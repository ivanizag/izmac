# MINIX on the Macintosh

[Back to the activities](README.md)

In 1987 Andrew Tanenbaum, at the Vrije Universiteit in Amsterdam, published
**MINIX**, a small Unix written from scratch to teach how an operating system
works, with all its source code in his book. It spread through the
universities and the comp.os.minix newsgroup, and in 1991 a student in
Helsinki who used it, Linus Torvalds, started writing a kernel of his own.

MINIX was ported to the 68000 machines, the Atari ST, the Amiga and the
Macintosh. The Macintosh port, by Joseph Pickert, published by Prentice Hall,
is the odd one: it does not take the machine over, but runs as an application
of the Macintosh System, which draws its windows and menus and keeps its
disks, the MINIX file systems being files of the Macintosh's. It runs on any
Macintosh with a megabyte, the Plus included.

This page starts MacMinix 1.5.10.7, its last version, on System 6, takes a
look around, and writes, compiles and runs a program in C.

## What you need

- **`system6.img`**, System 6 on a small hard disk, from izmac's repository:
  open
  [test_images/system6.img](https://github.com/ivanizag/izmac/blob/main/test_images/system6.img)
  and click *Download raw file*.
- **`macminix.sea.hqx`**, MacMinix 1.5.10.7, from izmac's repository too:
  open
  [test_images/macminix.sea.hqx](https://github.com/ivanizag/izmac/blob/main/test_images/macminix.sea.hqx)
  and click *Download raw file*. It is the archive of the
  [MacMinix repository](https://github.com/macminix/MacMinix) on GitHub,
  under another name: a self-extracting Compact Pro archive, in BinHex.
- **unar**, from The Unarchiver, for the Compact Pro inside: `brew install
  unar` on macOS, `unar` in the package manager of most Linux distributions.
- **The manual**, to go further: the chapter
  [MINIX on the Apple Macintosh](https://github.com/macminix/MacMinix/blob/master/docs/pdf/macint.pdf)
  of the reference manual of MINIX 1.5, and the rest of the
  [documentation](https://github.com/macminix/MacMinix/tree/master/docs) in
  the same repository.

### On a real Macintosh Plus

For the System, use the hard disk made in [Installing System 6 on a hard
disk](installing.md) on izmac, on a BlueSCSI, renamed `HD60_512.hda`; its
desktop differs from the pictures. `system6.img` itself is a bare volume,
with no SCSI driver, which izmac makes up: a real Plus takes it only from a
Floppy Emu in hard disk mode, renamed `system6-hd.dsk`, which then holds
nothing else. `izmac -persist` with the archive writes out the disk it
unpacks it onto, `izmac_macminix.dsk`, for a Floppy Emu in hard disk mode.
[On a real Macintosh Plus](../real-hardware.md) has more.

## Start MINIX

1. **Start izmac with the System and the archive**, and four megabytes:

   ```bash
   izmac -ram 4096 system6.img macminix.sea.hqx
   ```

   izmac unpacks the archive and puts what was in it on a disk of its own:

   ```
   Unpacking macminix.sea.hqx, a BinHex file
     Packing 32 files on a new volume, macminix
     + macminix, a bare HFS volume of 16384Kb, in memory
   ```

2. **Open the disk *macminix***, under the System's. *MacBoot* is MINIX's
   application. *ROOT* and *USR* are the two MINIX file systems, with the
   commands and the C compiler in USR's ten megabytes, and *ROOT.small* a
   smaller root.

   ![The disk of MacMinix](images/minix/disk.png)

3. **Double-click *MacBoot*.** It loads MINIX's kernel, its memory manager
   and its file system, and opens a window, TTY 0, the console. MINIX copies
   ROOT into a RAM disk, mounts USR, and asks you to log in. The *Printer
   error* can be ignored: MINIX goes on without a printer.

   ![MINIX booting](images/minix/booting.gif)

4. **Choose *About MacMINIX…* from the Apple menu.** MINIX was the book's
   before it was anything else: the box sends you to Tanenbaum's
   *Operating Systems: Design and Implementation*, which printed its source
   code. Click OK.

   ![About MacMINIX](images/minix/about.png)

## Option as Control

MINIX, as any Unix, uses the Control key: Control-C stops a program,
Control-D ends what is typed. The Plus's keyboard has no Control key, and
MINIX can take Option for it, but this copy comes with that turned off.

5. **Choose *Configuration…* from the File menu**, tick **Remap option to
   control**, and click OK.

   ![The configuration](images/minix/configuration.png)

6. **Click OK to the warning.** MacBoot keeps the change, and MINIX reads it
   as it starts.

   ![You must restart](images/minix/restart.png)

7. **Choose *Quit* from the File menu**, which goes back to the Finder, and
   **double-click *MacBoot* again.** Nothing has been written yet, so
   nothing is lost.

   On izmac, Option is your Control key, so Control is Control again.

## Look around

8. **Log in as `root`, with the password `Geheim`**, the capital G
   included, the way the manual says.

   ![Logged in](images/minix/login.png)

   Type `clr` before each of the next commands to start from an empty
   window; it is MINIX's name for `clear`.

9. **Type `ls -l /`.** The top of the files: the commands in `bin`, the
   devices in `dev`, and `usr`, where USR is mounted.

   ![ls](images/minix/ls.png)

10. **Type `ps -ax`.** This is what makes MINIX MINIX. Its kernel does
    little more than pass messages, and the drivers of the terminal, the
    printer, the hard disk (*WINCHE*, for Winchester), the floppies, the RAM
    disk and the clock are tasks of their own, with the memory manager *MM*
    and the file system *FS* as processes beside them. A design of the kind
    is called a microkernel, and Tanenbaum and Torvalds argued about it in
    public in 1992.

    ![ps](images/minix/ps.png)

11. **Type `df`.** The two file systems: USR, ten thousand blocks of a
    kilobyte, and the RAM disk, 512.

    ![df](images/minix/df.png)

## A program in C

12. **Type a program into a file**, with `cat`, ending it with Control-D:

    ```
    cd /tmp
    cat > hello.c
    main()
    {
            printf("Hello from MINIX\n");
    }
    ```

    and press Control-D on a line of its own.

13. **Compile it with `cc -o hello hello.c`**, and wait about fifteen
    seconds. The compiler is ACK, the Amsterdam Compiler Kit, from
    Tanenbaum's own university. The line it prints is the memory the program
    gets for its stack and its data: with no memory management unit to grow
    them, it is fixed when the program is made.

14. **Run it with `./hello`.**

    ![Hello from MINIX](images/minix/hello.png)

## Leave MINIX

15. **Type `sync`**, which writes to the disk what MINIX still keeps in
    memory, **and choose *Quit* from the File menu.** The manual is firm
    about it: quitting without `sync`, or logging out, which does it too,
    garbles the file system.

    ![Back to the Finder](images/minix/quit.png)

What was written is on the disk izmac made in memory, and goes when izmac
closes. Start izmac with `-persist` to keep it, as
[Software from the archives](archives.md) explains.

## What next

[Linux on a Macintosh Plus](linux.md) is what came of the student in
Helsinki, thirty-five years later, on the same machine, and [CP/M-68K on
the Macintosh Plus](cpm.md) another system that starts in place of the
Macintosh's own.
