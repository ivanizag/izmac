# A game of Bolo

[Back to the activities](README.md)

**Bolo** was made for the network. Stuart Cheshire wrote it for the BBC Micro
in 1987 and brought it to the Macintosh in 1989, where it was played over
AppleTalk, the network every Macintosh had built in. Each player is a tank on
an island, with pillboxes and bases to take, and alliances to make and to
break. A generation of students played it across the AppleTalk networks of
their universities.

This is a game between two Macintoshes in an office, Ada's and Grace's, both
izmacs on your computer on one emulated LocalTalk: Ada starts a game, and
Grace finds it on the network, joins it and sends Ada a message. The
screenshots of Ada's are on the left of the page and say *Ada's Mac* under
the screen; those of Grace's are on the right, and say *Grace's Mac*.

## What you need

- **`system7.img`**, System 7 on a small hard disk, from izmac's repository:
  open
  [test_images/system7.img](https://github.com/ivanizag/izmac/blob/main/test_images/system7.img)
  and click *Download raw file*. Bolo's AppleTalk game needs a newer AppleTalk
  than System 6 has, and says so; System 7 has it. Rename it to
  **`ada.img`**, and make a copy called **`grace.img`**: each Macintosh needs
  a disk of its own.
- **Bolo**, as the Tucows archive of shareware kept it: open
  [the Bolo page of the Internet Archive](https://archive.org/details/tucows_205988_Bolo)
  and download **`bolojolopak.sit`** from its files. It is Bolo 0.99.7 of
  1998. Both Macintoshes can be given the same file: each unpacks it on a
  disk of its own, in memory.
- For StuffIt archives, **unar**, from The Unarchiver: `brew install unar` on
  macOS, `unar` in the package manager of most Linux distributions.

### On a real Macintosh Plus

Two real Macintosh Plus, each with four megabytes, a BlueSCSI with its own
copy of `system7.img`, renamed `HD60_512.hda`, and a LocalTalk or PhoneNet
connector on its printer port, with a cable between them. Bolo does not fit
on a diskette: `izmac -persist bolojolopak.sit` writes out the disk izmac
unpacks it onto, `izmac_bolo.dsk`, for a Floppy Emu in hard disk mode on
each. [On a real Macintosh Plus](../real-hardware.md) has more.

## Start both

1. **Start Ada's Macintosh**, in a terminal:

   ```bash
   izmac -appletalk host -ram 4096 -pram ada.pram ada.img bolojolopak.sit
   ```

   **and Grace's**, in another:

   ```bash
   izmac -appletalk host -ram 4096 -pram grace.pram grace.img bolojolopak.sit
   ```

   `-appletalk host` puts the printer port of each on a LocalTalk shared by
   all the izmacs started that way on this computer. `-pram` is the file each
   keeps its settings in, its address on the network among them, and the two
   need one each; the files do not have to be there yet. [Two Macs sharing
   files](file-sharing.md) says more of all three.

## Ada starts a game

The steps in this part are on **Ada's** Macintosh.

2. **Open the disk *bolojolopak***, under the System's, **then the folder in
   it, and double-click *Bolo 0.99.7*.** It asks what kind of game, as in
   [Software from the archives](archives.md).

3. **Click *AppleTalk* and OK.** On the left are the zones of the network,
   which only a network joined by routers has; on the right, the Bolo games
   being played. There are none yet. **Type *Ada* in the box under the list**,
   the name the others will see.

   ![AppleTalk Setup](images/bolo/appletalk-setup.png)

4. **Click *New*.** The options of the new game: the map, Everard Island,
   which comes with Bolo, how the tanks are armed, and whether the computer
   plays too.

   ![Game Setup](images/bolo/game-setup.png)

5. **Click OK.** Ada's tank is on the island, alone so far.

   ![Ada in the game](images/bolo/ada-playing.png)

## Grace joins it

The steps in this part are on **Grace's** Macintosh.

6. **Start Bolo the same way, and click *AppleTalk* and OK.** Within half a
   minute Ada's game is in the list on the right: Grace's Macintosh asked
   the network for Bolo games, and Ada's answered. **Click *Ada*, type
   *Grace* in the box under the list**, and:

   <p align="right"><img src="images/bolo/join.png" alt="Ada's game, found on the network"></p>

7. **Click *Join*.** Grace's tank is on the same island.

   <p align="right"><img src="images/bolo/grace-playing.png" alt="Grace in the game"></p>

8. **Open the *Players* menu.** The two of them are in it, each with the
   name of the network after the @; the diamond is the player of this
   Macintosh.

   <p align="right"><img src="images/bolo/players.png" alt="The Players menu"></p>

9. **Choose *Send Message*, or press Command-M**, which is the Windows key
   and M on a PC, or Alt and M on either. **Type a message**, *Hello Ada!*,
   to all the players, which here is Ada, **and press Return.**

   <p align="right"><img src="images/bolo/message.png" alt="A message for Ada"></p>

## Ada gets it

10. On **Ada's** Macintosh, the message is in the box at the bottom, with
    who sent it.

    ![The message](images/bolo/ada-message.png)

From here it is the game: Q, A, O and P drive the tank, as [Software from
the archives](archives.md) shows, the space bar fires, and *Request
Alliance* in the *Bolo* menu asks the others for an alliance. Any other izmac started with
`-appletalk host` and Bolo can join the same game.

## What next

[Two Macs sharing files](file-sharing.md) uses the same LocalTalk for System
7's File Sharing, and [Crystal Quest](crystal-quest.md) is a game for one.
