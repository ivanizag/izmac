# Files from the network with Fetch

[Back to the activities](README.md)

Before the Web, software and documents on the Internet were kept on FTP
servers, the archives of the universities and of Apple among them, and
copied from there with FTP, the File Transfer Protocol. On the Macintosh the
program for it was **Fetch**, written by Jim Matthews at Dartmouth College:
a window with the files of the server, a button to get one, and a dog for
its icon.

This page serves a folder of your computer by FTP and gets a file from it on
the Plus with Fetch 3.0.3.

## What you need

- **`system7.img` with the driver and MacTCP set up**, as
  [Putting a Macintosh Plus on Ethernet](mactcp.md) leaves it.
- **`fetch.sit`**, Fetch 3.0.3, from izmac's repository: open
  [test_images/fetch.sit](https://github.com/ivanizag/izmac/blob/main/test_images/fetch.sit)
  and click *Download raw file*. It is a StuffIt archive, from the
  [Macintosh Repository](https://www.macintoshrepository.org/754-fetch).
- **unar**, from The Unarchiver, for StuffIt: `brew install unar` on macOS,
  `unar` in the package manager of most Linux distributions.
- **The FTP server of this page and a file for it to serve**, in a folder of
  their own: open [ftpserver.py](listings/fetch/ftpserver.py) and
  [hello.txt](listings/fetch/hello.txt), and save each.
- **Python 3** on your computer, to run the server.

### On a real Macintosh Plus

`system7.img` goes on a BlueSCSI, renamed `HD60_512.hda`, and needs a Plus
with four megabytes, as `-ram 4096` gives izmac. Fetch does not fit on a
diskette: `izmac -persist fetch.sit` writes out the disk izmac unpacks it
onto, `izmac_fetch.dsk`, for a Floppy Emu in hard disk mode. The EN/SC has
to be a real one, on the SCSI port beside the BlueSCSI, and the addresses
are those of your network: where the page types izmac's `10.0.2.15` for the
Macintosh, `10.0.2.2` for your computer and router, and `10.0.2.3` for the
name server, use a free address of your network, your computer's, your
router's and your name server's. [On a real Macintosh
Plus](../real-hardware.md) has more.

## Serve the folder

1. **Start the server in the folder of the two files**, in a terminal of your
   computer:

   ```bash
   python3 ftpserver.py .
   ```

   It serves the folder, `.`, on the port 2121, to your computer alone, and
   prints what the Macintosh asks for and what it answers.

## Fetch a file

2. **Start izmac with the hard disk, the adapter and the archive**:

   ```bash
   izmac -ram 4096 -ethernet nat -appletalk local system7.img fetch.sit
   ```

   Fetch, unpacked, does not fit on a diskette, so izmac puts it on a disk of
   its own, *fetch*, under the System's.

3. **Close the windows** the Finder opens again, with Command-W, which is the
   Windows key on a PC, or Alt on either. **Then open the disk *fetch*, and
   the folder in it.** The dog is Fetch.

   ![Fetch's folder](images/fetch/fetch-folder.png)

4. **Double-click Fetch 3.0.3.** It asks at once where to connect, and lists
   behind its dialog the servers it knew of: Apple's, Dartmouth's, the
   Info-Mac archive of Macintosh software and the University of Michigan's.
   **Click *Cancel***: there is a setting to change first.

   ![Fetch started](images/fetch/started.png)

5. **Choose *Preferences* from the Customize menu, and click the *Firewall*
   tab.** Fetch has no box for the port of a server: it connects to the
   port of FTP, 21, which on many computers only a program with special
   permission can listen on. But Fetch can go through a proxy server, as on the networks of a university behind a
   firewall, and a proxy can be on any port: the server of this page plays
   the proxy too.

   **Tick *Use passive mode transfers*, and *Use proxy FTP server*, and type
   in the box beside it the address and the port of the server**, with a
   space between them:

   ```
   10.0.2.2 2121
   ```

   `10.0.2.2` is the router of izmac's network, which is your computer.
   Passive mode has the Macintosh open the connection each file comes on,
   which izmac's network lets out, rather than the server, which it would not
   let in.

   ![The Firewall preferences](images/fetch/firewall.png)

6. **Click OK, and press Command-N** for a new connection. **Type
   `10.0.2.2` over the host, and delete what is in *Directory*.** With no
   user ID, Fetch logs in as *anonymous*, as everyone did on a public
   archive.

   ![New connection](images/fetch/new-connection.png)

7. **Click OK.** The window has the files of the folder on your computer,
   with their sizes and dates. The terminal shows the conversation, the
   commands of the Macintosh and the numbered answers of the server:

   ```
   > USER anonymous@10.0.2.2
     331 Any password will do.
   > PASS ****
     230 Logged in.
   ```

   ![Connected](images/fetch/connected.png)

8. **Click *hello.txt*, then *Get File*.** Fetch asks where to save it,
   in its own folder unless told otherwise.

   ![Where to save it](images/fetch/save.png)

9. **Click *Save*.** The file comes, and Fetch says how many bytes it was.

   ![Got it](images/fetch/got.png)

10. **Press Command-Q to quit Fetch.** *hello.txt* is in its folder, a
    document of TeachText.

    ![The file in Fetch's folder](images/fetch/in-the-folder.png)

11. **Double-click *hello.txt*.** What was on your computer a moment ago, on
    the Plus.

    ![hello.txt](images/fetch/hello.png)

## What next

[Gopher with TurboGopher](turbogopher.md) is the other way of finding things
on the Internet of the early nineties, and [The early Web with
MacWeb](macweb.md) the way that won.
