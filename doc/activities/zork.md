# Zork I on CP/M

[Back to the activities](README.md)

**Zork** began at MIT at the end of the seventies, a game of words on a
mainframe: a place described in a few lines of text, and whatever the player
typed in plain English, *open mailbox* or *go north*, understood and
answered. Some of its authors founded Infocom, which sold it, split in three, for
the home computers of the eighties. Infocom wrote the game once, for a
computer of its own invention, and an interpreter of that computer for each
real one, so the same game ran on all of them. CP/M was one.

This page plays the start of Zork I, Infocom's version for CP/M, on CP/M-68K
for the Macintosh Plus. Zork for CP/M is a program for the 8080, and runs
under COM, an emulator of the 8080 for CP/M-68K.

## What you need

**`cpm68kmac_software.hda`**, the software disk of
[cpm68kmac](https://github.com/ivanizag/cpm68kmac), CP/M-68K for the
Macintosh Plus: open [its v1.2
release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) and
download `cpm68kmac_software.hda` from its assets. It is a hard disk with six CP/M
drives of software, and CP/M starts from it. [CP/M-68K on the Macintosh
Plus](cpm.md) has more on CP/M itself.

### On a real Macintosh Plus

`cpm68kmac_software.hda` goes on a BlueSCSI, renamed `HD60_512.hda`, and starts CP/M
with no diskette in the drive. [On a real Macintosh
Plus](../real-hardware.md) has more.

## Play

1. **Start izmac with the disk**:

   ```bash
   izmac cpm68kmac_software.hda
   ```

   The Macintosh starts CP/M from the disk, which lists its drives, C: to
   H:, and waits at `C>`.

2. **Type `H:` and Return**, to go to the games, **then `ZORK1`.** After the
   title and the copyright, the game says where you are, west of a house,
   and what is there, and waits at its own prompt, `>`.

   ![Zork I started](images/zork/started.png)

3. **Type `open mailbox`, Return, then `read leaflet`.** The game takes the
   leaflet first, by itself, to read it: it is Zork's welcome.

   ![The leaflet](images/zork/leaflet.png)

4. **Type `north`, `east`, `open window` and `enter house`**, each with a
   Return. The way in is round the back. Each place has a name, in the
   first line, and a description the first time you are there.

   ![The kitchen](images/zork/kitchen.png)

   From here the game is yours: `look` describes the place again,
   `inventory` lists what you carry, and directions can be shortened to
   `n`, `s`, `e`, `w`, `u` and `d`.

## Save the game

5. **Type `save`, and press Return twice.** The game asks for the name of
   the file, and Return takes the one it proposes, `ZORK1.SAV`; then it asks
   to put the game's disk back, which a diskette computer needed, and
   Return goes on.

6. **Type `quit` and `y`.** The game says your score, and goes back to
   CP/M. **Type `DIR ZORK1.*`**: the saved game is on the drive, beside the
   game. `ZORK1.COM` is Infocom's interpreter for CP/M and `ZORK1.DAT` the
   game itself, the same file on every computer; `ZORK1.68K` is this disk's
   own, a small program that starts `ZORK1.COM` under COM.

   ![Saved](images/zork/saved.png)

7. **Type `ZORK1` again, then `restore`, and Return twice**, as for saving,
   **then `look`.** You are back in the house, where you saved.

   ![Restored](images/zork/restored.png)

The saved game stays on `cpm68kmac_software.hda`. H: has Zork II and III too, and
Enchanter, Infocom's next series, each started by its name.

## What next

[Writing in WordStar](wordstar.md) runs another program of CP/M-80 under
COM, and [Dark Castle](dark-castle.md) is a game of the Macintosh itself.
