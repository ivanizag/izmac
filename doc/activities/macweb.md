# The early Web with MacWeb

[Back to the activities](README.md)

The World Wide Web reached the Macintosh in the early nineties as pages of
text with links in them, and a Macintosh Plus could read them. The browsers
grew heavier with every version, but **MacWeb**, from EINet, stayed small
enough for a 68000 with System 7 and MacTCP, and was given away. Its first
public release was version 0.98a, of 31 May 1994.

This page serves a small site from your computer, the way any computer on a
network could serve pages, and reads it on the Plus with MacWeb 0.98a.

## What you need

- **`system7.img` with the driver and MacTCP set up**, as
  [Putting a Macintosh Plus on Ethernet](mactcp.md) leaves it.
- **`macweb.hqx`**, MacWeb 0.98a, from izmac's repository: open
  [test_images/macweb.hqx](https://github.com/ivanizag/izmac/blob/main/test_images/macweb.hqx)
  and click *Download raw file*. It is from the copy of evolt.org's archive
  of browsers on the [Internet
  Archive](https://archive.org/details/macweb-evolt_browsers).
- **The two pages of the site**, in a folder of their own: open
  [index.html](listings/macweb/index.html) and
  [links.html](listings/macweb/links.html), and save each.
- **Python 3** on your computer, for its small web server.

### On a real Macintosh Plus

`system7.img` goes on a BlueSCSI, renamed `HD60_512.hda`, and needs a Plus
with four megabytes, as `-ram 4096` gives izmac. MacWeb goes on a diskette
that `izmac -persist macweb.hqx` makes, for a Floppy Emu or a real diskette.
The EN/SC has to be a real one, on the SCSI port beside the BlueSCSI, and
the addresses are those of your network: where the page types izmac's
`10.0.2.15` for the Macintosh, `10.0.2.2` for your computer and router, and
`10.0.2.3` for the name server, use a free address of your network, your
computer's, your router's and your name server's. [On a real Macintosh
Plus](../real-hardware.md) has more.

## Serve the site

1. **Start a web server in the folder of the two pages**, in a terminal of
   your computer:

   ```bash
   python3 -m http.server 8000 --bind 127.0.0.1
   ```

   It serves the folder on the port 8000, to your computer alone, and prints
   a line for every page it is asked for.

## Read it on the Plus

2. **Start izmac with the hard disk and the adapter**, as for setting MacTCP
   up:

   ```bash
   izmac -ram 4096 -ethernet nat -appletalk local system7.img
   ```

3. **Close the windows** the Finder opens again, with Command-W, which is the
   Windows key on a PC, or Alt on either. **Then drag `macweb.hqx` onto the
   window, and double-click the diskette.** MacWeb is the only thing on it;
   all a browser needed then fitted on a diskette.

   ![MacWeb's diskette](images/macweb/macweb-disk.png)

4. **Double-click MacWeb.** It opens a window and tries to read its home
   page, the issues of the Macintosh newsletter TidBITS, and says at the
   bottom that it could not: the address no longer answers a browser of
   1994.

   ![MacWeb started](images/macweb/started.png)

5. **Click in the box beside *URL*, press Command-A to select what is in
   it, and type the address of the site**:

   ```
   http://10.0.2.2:8000/
   ```

   `10.0.2.2` is the router of izmac's network, which is your computer, and
   `8000` the port the server listens on.

   ![The address](images/macweb/address.png)

6. **Press Return.** MacWeb asks your computer for the page, shows it as it
   comes, and says *Data Transfer Complete* at the bottom when it has all of
   it. The server in the terminal prints the request: `GET / HTTP/1.0`.

   ![The page](images/macweb/page.png)

   This page has no pictures, and on a Plus MacWeb would show none: it needs
   the Color QuickDraw of the later Macintoshes for them, which a black and
   white Mac SE/30 has and a Plus does not.

7. **Click the underlined words, *links to other pages*.** That is a link,
   and MacWeb asks for the page it names and shows it.

   ![Following a link](images/macweb/link.png)

8. **Click the arrow pointing left**, at the top left of the window. MacWeb
   goes back to the first page.

   ![Back](images/macweb/back.png)

## The Web of today

MacWeb asks for a page with HTTP/1.0 and does not say which site it wants,
only which page, the way the first servers expected. Most sites of today run
many sites on one address and refuse a request like that, so MacWeb cannot
read them. A few servers still answer it, those that keep one site to an
address: [textfiles.com](http://textfiles.com/) is one, and MacWeb reads it
from the Plus.

## What next

[Talking to another computer with NCSA Telnet](telnet.md) is the other thing
a Macintosh on a network did, [Files from the network with Fetch](fetch.md)
and [Gopher with TurboGopher](turbogopher.md) are what came before the Web,
and [Linux on a Macintosh Plus](linux.md) is what the same machine runs
today.
