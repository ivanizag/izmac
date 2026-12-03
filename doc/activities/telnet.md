# Talking to another computer with NCSA Telnet

[Back to the activities](README.md)

Telnet is one of the oldest things the Internet does: it opens a connection
to another computer and passes what is typed one way and what comes back the
other, so that a terminal here works a computer there. In the late eighties
and early nineties that was how a Macintosh on a campus network reached the
university's Unix machines, its library catalogue and the bulletin boards.
**NCSA Telnet**, from the National Center for Supercomputing Applications,
was the Telnet of the Macintosh, and it was free.

This page connects the Plus to your own computer with it. On your side the
other end is `nc`, netcat, a small program that listens on a port and shows
what arrives: what is typed on either computer shows on the other.

## What you need

- **`system7.img` with the driver and MacTCP set up**, as
  [Putting a Macintosh Plus on Ethernet](mactcp.md) leaves it.
- **`telnet.sit.hqx`**, NCSA Telnet 2.6, from izmac's repository: open
  [test_images/telnet.sit.hqx](https://github.com/ivanizag/izmac/blob/main/test_images/telnet.sit.hqx)
  and click *Download raw file*. It is a StuffIt archive in BinHex, as the
  [Macintosh Repository](https://www.macintoshrepository.org/83-ncsa-telnet-2-x)
  keeps it, and izmac opens it with `unar`.
- **`nc`** on your computer. macOS and most Linux have it; on Windows,
  `ncat` comes with [Nmap](https://nmap.org/).

### On a real Macintosh Plus

`system7.img` goes on a BlueSCSI, renamed `HD60_512.hda`, and needs a Plus
with four megabytes, as `-ram 4096` gives izmac. NCSA Telnet goes on a
diskette that `izmac -persist telnet.sit.hqx` makes, for a Floppy Emu or a
real diskette. The EN/SC has to be a real one, on the SCSI port beside the
BlueSCSI, and the addresses are those of your network: where the page types
izmac's `10.0.2.15` for the Macintosh, `10.0.2.2` for your computer and
router, and `10.0.2.3` for the name server, use a free address of your
network, your computer's, your router's and your name server's. [On a real
Macintosh Plus](../real-hardware.md) has more.

## Listen on your computer

1. **Start netcat listening on the port 2323**, in a terminal of your
   computer:

   ```bash
   nc -l 2323
   ```

   Some versions of netcat on Linux want `nc -l -p 2323`. It waits, and shows
   nothing until something connects.

## Connect from the Plus

2. **Start izmac with the hard disk and the adapter**, as for setting
   MacTCP up:

   ```bash
   izmac -ram 4096 -ethernet nat -appletalk local system7.img
   ```

3. **Close the windows** the Finder opens again, with Command-W, which is
   the Windows key on a PC, or Alt on either. **Then drag
   `telnet.sit.hqx` onto the window, and double-click the diskette.** izmac
   took the archive apart and put what was in it on a diskette of its own: a
   folder.

   ![The diskette](images/telnet/telnet-disk.png)

4. **Double-click the folder.** NCSA Telnet is in it, with its read me and
   two keyboard layouts.

   ![NCSA Telnet](images/telnet/telnet-folder.png)

5. **Double-click NCSA Telnet.** It starts with no window, only its menus:
   *Session*, *Network* and *Connections* are its own.

   ![Started](images/telnet/started.png)

6. **Choose Open Connection from the File menu**, or press Command-O, and
   type **`10.0.2.2 2323`** in *Host/Session Name*. `10.0.2.2` is the
   router of izmac's network, which is your computer, and the number after
   the space is the port; without it, NCSA Telnet would use the port of
   Telnet, 23.

   ![Open Connection](images/telnet/open-connection.png)

7. **Click Connect.** A window opens for the connection, named after the
   address and the number of the session, and waits.

## Talk

8. **Type a line in the terminal of your computer**, and press Return:

   ```
   Hello from my computer. Who is there?
   ```

   It shows in the window on the Plus.

   ![Hello from the computer](images/telnet/hello.png)

9. **Type an answer on the Plus**, and press Return:

   ```
   A Macintosh Plus, through NCSA Telnet and MacTCP.
   ```

   NCSA Telnet shows what you type as you type it, and sends the line. It
   arrives in the terminal of your computer, after a few odd characters: NCSA
   Telnet asked, in Telnet's own language, how the session should run, and
   netcat speaks no Telnet and prints the question.

10. **Answer from your computer again.** The conversation goes on as long as
    you like, a line at a time each way.

    ![The conversation](images/telnet/chat.png)

## Close it

11. **Choose Close from the File menu**, or press Command-W, and **click OK**
    when NCSA Telnet asks whether you are certain.

    ![Closing the connection](images/telnet/closing.png)

    The window goes, and netcat on your computer ends, the connection gone
    from both ends.

    ![Closed](images/telnet/closed.png)

## What next

[MacWeb](macweb.md) takes the same connection further, to the Web. NCSA
Telnet also connects to the port 23 of anything that serves Telnet, which is
what it was made for.
