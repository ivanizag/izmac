# The Nugget desktop

[Back to the activities](README.md)

The second diskette of Nugget Linux brings a desktop: windows, a menu bar,
icons and a mouse, drawn by Nano-X, a small windowing system for machines
with little memory, with a look borrowed from the Macintosh, the Lisa and
NeXT. Its makers call it the Nugget Advanced Desktop System. It has a file
manager that reads Macintosh diskettes, a terminal, an editor, a system
monitor, a few games and a web browser, and all of it runs on the Plus's 68000
in four megabytes.

This page starts it from the shell of the two-diskette set, opens a few of
its programs, and quits back to the shell.

## What you need

- **`linux-plus-set.dsk` and `linux-plus-set-2.dsk`**, the two diskettes of
  the set of Nugget Linux 0.5, from izmac's repository: open
  [test_images/linux-plus-set.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/linux-plus-set.dsk)
  and
  [test_images/linux-plus-set-2.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/linux-plus-set-2.dsk),
  and click *Download raw file* on each.

### On a real Macintosh Plus

The two diskettes go on a Floppy Emu, or written on a real diskettes, in a
Plus with four megabytes. [On a real Macintosh Plus](../real-hardware.md)
has more.

## Start the desktop

1. **Start izmac with the first diskette, and four megabytes**:

   ```bash
   izmac -ram 4096 linux-plus-set.dsk
   ```

2. **Drag `linux-plus-set-2.dsk` onto the window when it asks for it**,
   after about a minute, and wait for the prompt, a few minutes after
   switching on. The loader looks for the second diskette in the internal
   drive only; starting izmac with both does not do.

3. **Type `desktop` and press Return.** The screen clears to a desktop, with
   the menu bar at the top and the disks down the right: Nugget itself, the
   RAM disk, and the diskette.

   ![The desktop](images/nugget-desktop/desktop.png)

   **Click on izmac's window to use the mouse.** izmac puts the pointer of a
   Macintosh where yours is by writing into the Macintosh System's memory,
   which Linux does not use; it sees Linux, says so on the console, and
   moves the pointer the way the hardware does instead, by the movement of
   yours. Your pointer is captured by the window, and a right click gives it
   back.

## Some of its programs

4. **Pull down the Apps menu**, the way the Macintosh's are pulled down: hold
   the button on the title.

   ![The Apps menu](images/nugget-desktop/apps-menu.png)

5. **Choose Terminal**, and **type `uname -a`** in it. It is the shell again,
   in a window.

   ![Terminal](images/nugget-desktop/terminal.png)

6. **Choose NugMon from the Apps menu.** The system monitor: how busy the
   68000 is, and how much memory is free.

   ![NugMon](images/nugget-desktop/nugmon.png)

7. **Choose Doubles.** A game of sliding numbered tiles: the arrow keys slide
   them all one way, and two that meet become one, worth the two together.

   ![Doubles](images/nugget-desktop/doubles.png)

8. **Press the arrow keys a few times.** The score is what the tiles that
   met were worth.

   ![Playing Doubles](images/nugget-desktop/doubles-played.png)

## About, and out

9. **Pull down the menu of the triangle**, at the left of the menu bar. It
   is the desktop's own, as the Apple menu was the Macintosh's.

   ![The triangle menu](images/nugget-desktop/triangle-menu.png)

10. **Choose About Nugget Linux.** Who made it, and what it is running on.

    ![About Nugget Linux](images/nugget-desktop/about.png)

11. **Click OK, and choose Quit Desktop from the triangle menu.** The
    programs close and the shell comes back, saying as much.

    ![Back to the shell](images/nugget-desktop/quit.png)

## What next

[Linux on the Internet](linux-network.md) brings up the network of the same
diskettes, and FrogSurf, the browser in the Apps menu, uses it.
