# Gopher with TurboGopher

[Back to the activities](README.md)

In 1991 the University of Minnesota put its information on the Internet as
**Gopher**: menus of plain text, each line a document or another menu, on
whichever server had it. Gopher was simple to serve and simple to read, and
for a few years universities and libraries all over the world put up
servers and linked to each other's, a web of menus before the Web.
The University of Minnesota wrote the programs to read it as well, and
**TurboGopher** was the one for the Macintosh.

This page serves a folder of your computer as Gopher menus and reads them on
the Plus with TurboGopher 1.0.5, of 1992.

## What you need

- **`system7.img` with the driver and MacTCP set up**, as
  [Putting a Macintosh Plus on Ethernet](mactcp.md) leaves it.
- **`turbogopher.bin`**, TurboGopher 1.0.5, from izmac's repository: open
  [test_images/turbogopher.bin](https://github.com/ivanizag/izmac/blob/main/test_images/turbogopher.bin)
  and click *Download raw file*. It is TurboGopher in MacBinary, from the
  Info-Mac CD of May 1993, a CD of the Info-Mac archive of Macintosh
  software.
- **The Gopher server of this page and what it serves**, in a folder of
  their own: open [gopherserver.py](listings/gopher/gopherserver.py) and
  [Welcome.txt](listings/gopher/Welcome.txt), and save each in the folder;
  then make a folder in it called **`Macintosh`**, and save
  [Plus.txt](listings/gopher/Macintosh/Plus.txt) in that.
- **Python 3** on your computer, to run the server.

### On a real Macintosh Plus

`system7.img` goes on a BlueSCSI, renamed `HD60_512.hda`, and needs a Plus
with four megabytes, as `-ram 4096` gives izmac. TurboGopher goes on a
diskette that `izmac -persist turbogopher.bin` makes, for a Floppy Emu or a
real diskette. The EN/SC has to be a real one, on the SCSI port beside the
BlueSCSI, and the addresses are those of your network: where the page types
izmac's `10.0.2.15` for the Macintosh, `10.0.2.2` for your computer and
router, and `10.0.2.3` for the name server, use a free address of your
network, your computer's, your router's and your name server's. [On a real
Macintosh Plus](../real-hardware.md) has more.

## Serve the folder

1. **Start the server in the folder**, in a terminal of your computer:

   ```bash
   python3 gopherserver.py .
   ```

   It serves the folder, `.`, on the port 7070, to your computer alone: each
   folder is a menu, and each file a document. It prints every menu and
   document the Macintosh asks for.

## Read it on the Plus

2. **Start izmac with the hard disk and the adapter**, as for setting MacTCP
   up:

   ```bash
   izmac -ram 4096 -ethernet nat -appletalk local system7.img
   ```

3. **Close the windows** the Finder opens again, with Command-W, which is the
   Windows key on a PC, or Alt on either. **Then drag `turbogopher.bin` onto
   the window, and double-click the diskette.**

   ![TurboGopher's diskette](images/turbogopher/diskette.png)

4. **Double-click TurboGopher.** It opens its bookmarks, the places it came
   with, and tries to reach its home server. That name has long gone, and
   within a minute or so it says, at the top of the window, that it could
   not find it.

   ![TurboGopher started](images/turbogopher/started.png)

5. **Choose *Another Gopher* from the File menu, type `10.0.2.2` as the
   server name, press Tab, and type the port, `7070`.** `10.0.2.2` is the
   router of izmac's network, which is your computer.

   ![Another Gopher](images/turbogopher/another-gopher.png)

6. **Click OK.** The menu of the server, the folder on your computer: the
   folder *Macintosh*, a menu, and two documents, *Welcome* and the server
   itself. The icon in front of each says which is which.

   ![The menu](images/turbogopher/menu.png)

7. **Double-click *Welcome*.** A document opens in a window of its own.

   ![Welcome](images/turbogopher/welcome.png)

8. **Close it with Command-W, click *Macintosh* and press Return.** A menu
   opens in a window of its own, with what is in the folder. TurboGopher
   opens a menu with Return; a double click on it only chooses it.

   ![The menu Macintosh](images/turbogopher/macintosh.png)

9. **Click *Plus* and press Return.**

   ![Plus](images/turbogopher/plus.png)

   Each menu and each document was a connection of its own to the server:
   the terminal has a line for each, `Asked for '/Macintosh/Plus.txt'` the
   last.

## What next

[Files from the network with Fetch](fetch.md) gets files from a server, the
other half of what the Internet was for, and [The early Web with
MacWeb](macweb.md) is what took Gopher's place.
