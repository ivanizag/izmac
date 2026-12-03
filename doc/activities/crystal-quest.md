# Crystal Quest

[Back to the activities](README.md)

**Crystal Quest** is Patrick Buckland's game, published by Casady & Greene,
and it first came out in 1987. It is an arcade game of the simplest kind: a
ship in a field of crystals, the crystals to collect, and a gate at the bottom
of the screen that opens when they are all collected. In the waves after the
first, the portals on either side let in the nasties that make it harder.

What sets it apart is the mouse. The ship has no keys to steer it: moving the
mouse pushes it, and it keeps going in the direction it was pushed until it
is pushed again, as on ice. It was sold for years and kept up to date; this is
its version 2.2.5, of 1994, which still runs on a Plus.

## What you need

- **`system6.img`**, System 6 on a small hard disk, from izmac's repository:
  open
  [test_images/system6.img](https://github.com/ivanizag/izmac/blob/main/test_images/system6.img)
  and click *Download raw file*.
- **`crystalquest.dsk`**, from izmac's repository too: open
  [test_images/crystalquest.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/crystalquest.dsk)
  and click *Download raw file*. It has the game and its sounds, taken from
  the [Crystal Quest disk](https://archive.org/details/CrystalQuest_2_2_5M) of
  the Internet Archive. That disk is a 1.44 MB diskette, a kind the Plus's
  drive cannot read, so they were moved to an 800K one.

### On a real Macintosh Plus

For the System, use the hard disk made in [Installing System 6 on a hard
disk](installing.md) on izmac, on a BlueSCSI, renamed `HD60_512.hda`; its
desktop differs from the pictures. `system6.img` itself is a bare volume,
with no SCSI driver, which izmac makes up: a real Plus takes it only from a
Floppy Emu in hard disk mode, renamed `system6-hd.dsk`, which then holds
nothing else. `crystalquest.dsk` goes on a Floppy Emu, or written on a real
diskette. [On a real Macintosh Plus](../real-hardware.md) has more.

## Play

1. **Start izmac with the System and the diskette**, and open the diskette,
   *Crystal Quest*, under the System's disk:

   ```bash
   izmac system6.img crystalquest.dsk
   ```

   Beside the game, *Crystal Quest Sounds* holds its sounds.

   ![The Crystal Quest diskette](images/crystal-quest/diskette.png)

2. **Double-click Crystal Quest.** It takes the whole screen, with no menu
   bar, and draws its title.

   ![The title](images/crystal-quest/title.png)

3. **Click the mouse button** for the pages of instructions, a click each.
   The first two are the controls: the mouse moves the ship, the mouse button
   or any letter key fires, the space bar sets off a smart bomb, Tab pauses,
   and Command-Q quits. The Command key is the Windows key on a PC, or Alt on
   either.

   The third is how to play: collect the crystals, go through the gate, and
   avoid the mines.

   ![How to play](images/crystal-quest/how-to-play.png)

   And the fourth begins the nasties, each with its name and what it does.

   ![The nasties](images/crystal-quest/nasties.png)

4. **Press Return** to skip the rest of the instructions, to the table of high
   scores, **and then D**, for the demonstration: the game plays its first
   waves by itself. It collects the crystals of the first wave and leaves
   through the gate in five seconds.

   ![The demonstration](images/crystal-quest/demo.gif)

5. **Press a key to stop the demonstration**, which goes back to the table
   of high scores, **and click the mouse button** to play. The ship starts in the middle; move the
   mouse a little at a time, since every movement adds to its speed. Command-Q
   goes back to the Finder.

## What next

[Dark Castle](dark-castle.md), from the year before, is played with the
keyboard and the mouse together, and [Bolo](bolo.md) is a game for two
Macintoshes on a network.
