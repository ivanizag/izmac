# Putting a Macintosh Plus on Ethernet

[Back to the activities](README.md)

The Macintosh Plus came with LocalTalk, the slow network of the printer port,
and nothing else. By the early nineties offices and universities had
Ethernet, and a Plus could join it through its only fast port, the SCSI port:
adapters such as the **Asante EN/SC** sat on the bus like a disk and carried
network frames instead of blocks. On top of the adapter's driver went
**MacTCP**, Apple's TCP/IP, a control panel sold on its own before System 7.5
came with it. With the two in place, the Plus could reach the Internet.

izmac has an EN/SC, and a network of its own behind it that reaches the
Internet through your computer. This page installs Asante's driver and MacTCP
2.0.6 on System 7.1, sets MacTCP up for izmac's network, and pings the router
to see the Plus is on it.

## What you need

- **`system7.img`**, System 7.1 on a hard disk, from izmac's repository: open
  [test_images/system7.img](https://github.com/ivanizag/izmac/blob/main/test_images/system7.img)
  and click *Download raw file*. The driver and MacTCP are installed on it,
  so keep it: the [Telnet](telnet.md) and [MacWeb](macweb.md) activities
  start from it.
- **Three downloads**, from the same place, each opened and *Download raw
  file* clicked:
  - [asante-installer.hqx](https://github.com/ivanizag/izmac/blob/main/test_images/asante-installer.hqx),
    Asante's EtherTalk Installer 5.2.9, with the driver of the EN/SC, as
    [VintageApple](https://vintageapple.org/macdrivers/network.shtml) keeps
    it;
  - [mactcp.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/mactcp.dsk),
    MacTCP 2.0.6 on a diskette;
  - [mactcp-ping.sea.bin](https://github.com/ivanizag/izmac/blob/main/test_images/mactcp-ping.sea.bin),
    MacTCP Ping 2.0.2.

  The last two are from the [Macintosh
  Repository](https://www.macintoshrepository.org/2612-mactcp-2-06).
- **`unar`**, which izmac opens StuffIt archives with, and two of these are.
  It comes with The Unarchiver, and most package managers carry it as `unar`.

### On a real Macintosh Plus

`system7.img` goes on a BlueSCSI, renamed `HD60_512.hda`, and needs a Plus
with four megabytes, as `-ram 4096` gives izmac. `mactcp.dsk` is a diskette
already; the other two downloads go on the diskettes `izmac -persist` makes
of each. All three go on a Floppy Emu or real diskettes. The EN/SC has to be
a real one, on the SCSI port beside the BlueSCSI, and the addresses are
those of your network: where the page types izmac's `10.0.2.15` for the
Macintosh, `10.0.2.2` for your computer and router, and `10.0.2.3` for the
name server, use a free address of your network, your computer's, your
router's and your name server's. [On a real Macintosh
Plus](../real-hardware.md) has more.

## Install the driver

1. **Start izmac with the hard disk, the installer and the adapter**:

   ```bash
   izmac -ram 4096 -ethernet nat -appletalk local system7.img asante-installer.hqx
   ```

   `-ethernet nat` puts the EN/SC on the SCSI bus, with izmac's network on
   its wire. `-appletalk local` turns AppleTalk on: the control panel of
   MacTCP takes for granted that it is, and with it off the Finder can stop
   with an address error when the panel is closed. izmac takes the
   installer's diskette out of its archive and puts it in the drive.

   ![The desktop](images/mactcp/desktop.png)

2. **Double-click the diskette, and then the Installer on it.**

   ![The installer's diskette](images/mactcp/installer-disk.png)

3. **Click OK** on the welcome of Asante's Installer.

   ![The welcome of the Installer](images/mactcp/welcome.png)

4. **Look at what the Easy Install says.** The Installer has looked for its
   adapters on the bus, and would say here that it found none if it had not
   found the EN/SC. What it says is that it would install AppleTalk too, and
   the one on the diskette is older than the AppleTalk of System 7.1, so it
   will not.

   ![The Easy Install refusing](images/mactcp/easy-install.png)

5. **Click Customize, scroll the list down, and click *Asanté EN/SC software
   only*.** That is the driver alone, 7K of it, version 5.2.8, which leaves
   AppleTalk as it is.

   ![The driver alone](images/mactcp/customize.png)

6. **Click Install**, and **Restart** when it is done. The Macintosh ejects
   the diskette as it restarts.

   ![Installed](images/mactcp/installed.png)

## Install MacTCP

7. **Drag `mactcp.dsk` onto the window, and double-click it.** Its window has
   one control panel, MacTCP.

   ![The MacTCP diskette](images/mactcp/mactcp-disk.png)

8. **Double-click *System 7 HD*.** Its window opens over the diskette's.

   ![The hard disk](images/mactcp/hard-disk.png)

9. **Drag the diskette's window by its title to the bottom right**, so that
   MacTCP and the System Folder are both in sight.

   ![Both in sight](images/mactcp/arranged.png)

10. **Drag MacTCP onto the System Folder.** The Finder of System 7 knows
    where a control panel goes, and asks.

    ![Into Control Panels](images/mactcp/control-panels-question.png)

11. **Click OK.** MacTCP is copied into the Control Panels folder.

    ![Copied](images/mactcp/copied.png)

## Set MacTCP up

12. **Double-click the System Folder, and then Control Panels in it.**

    ![The control panels](images/mactcp/control-panels.png)

13. **Double-click MacTCP.** On the left is LocalTalk, the printer port; on
    the right *Ethernet Built-In*, which is how MacTCP calls the adapter the
    driver gives it.

    ![MacTCP](images/mactcp/mactcp-panel.png)

14. **Click *Ethernet Built-In*, and then More...** This is where MacTCP is
    told how it gets its address: from a server, from the network, or
    typed in.

    ![More](images/mactcp/more.png)

15. **Fill it in for izmac's network**, and click OK:
    - *Obtain Address*: **Manually**.
    - *Gateway Address*, the router: **`10.0.2.2`**. Click in the box, delete
      what is in it with the Backspace key, and type.
    - *Domain Name Server Information*: **`.`** for the domain, which is all
      of them, **`10.0.2.3`** for its address, and the button under
      *Default* clicked.

    ![Filled in](images/mactcp/more-filled.png)

16. **Type the address of the Macintosh, `10.0.2.15`,** in the box at the
    bottom of the control panel, after deleting the zeros.

    ![The address](images/mactcp/address.png)

17. **Close the control panel with the box at its top left.** MacTCP takes
    new settings only as the machine starts, and says so.

    ![A restart needed](images/mactcp/restart-needed.png)

18. **Click OK, and choose Restart from the Special menu.**

## Ping the router

19. **Close the two folder windows** the restart opened again, with
    Command-W, which is the Windows key on a PC, or Alt on either. **Then drag
    `mactcp-ping.sea.bin` onto the window, and double-click it.** It was a
    self-extracting archive; izmac took the program out of it.

    ![MacTCP Ping](images/mactcp/ping-window.png)

20. **Double-click MacTCP Ping.** It is a program that does one thing: it
    sends a ping, a small packet a machine on the network answers, and says
    whether the answer came back and how long it took.

    ![MacTCP Ping open](images/mactcp/ping-started.png)

21. **Click in *Ping Host Address*, type `10.0.2.2`, and click Start Ping.**
    Five pings go to the router, and five answers come back, each in a tick
    or less, a sixtieth of a second.

    ![The router answers](images/mactcp/pinged.png)

    The Plus is on the network. Everything from the adapter up is the
    software of the time; from the router on it is izmac, and your computer.

## What next

[Telnet](telnet.md) logs in to another computer over the network, and
[MacWeb](macweb.md) takes the Plus to the Web. [Ethernet](../ethernet.md) in
izmac's manual says more about the adapter and the network.
