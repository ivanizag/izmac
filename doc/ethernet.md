# Ethernet

[Back to the manual](manual.md)

The Macintosh Plus has no Ethernet, and the way one was given it was through
the SCSI port: an adapter that sat on the bus like a disk and carried frames
instead of blocks. izmac has one of those, the Asante EN/SC, a DP8390 network
chip behind a SCSI interface, and a network on the other end of its wire.

Two systems drive it. [Nugget Linux](https://github.com/ActionRetro/nugget-linux)
has a driver of its own, and with it the machine gets `ping`, `wget`, `nc`,
`telnet` and the name lookups. Mac OS has Asante's own driver, and with
MacTCP the programs of the time that speak TCP/IP (see [Mac OS](#mac-os)).

The adapter is off unless you ask for it:

```bash
izmac -ram 4096 -ethernet nat linux-plus-set.dsk
```

That is the first diskette of the two-disk set of Nugget Linux, the one with
networking; the single diskette has none. When it ejects that one and asks for
the second, **drop `linux-plus-set-2.dsk` on the window**, which puts it in the
internal drive where it is looked for (see
[Disks and diskettes](disks.md#putting-one-in)). Starting with the second one
in the external drive does not do: it is only looked for in the internal one.

The adapter takes the SCSI id 6, so with it on the bus takes six disks rather
than seven.

## The network

`nat` is a network of izmac's own, the way QEMU's user networking is one: a
router that takes what the machine sends and carries it out through the
ordinary sockets of your computer. It needs no privileges and nothing set up.

| Address | What is there |
|---|---|
| `10.0.2.15` | the machine |
| `10.0.2.2` | the router, which is also your computer |
| `10.0.2.3` | the name server |

Bring the network up in Nugget Linux with all three:

```bash
eth-up 10.0.2.15 10.0.2.2 10.0.2.3
```

`eth-up` takes the router to be the address of the machine with a `.1` at the
end unless it is told otherwise, which is not where it is here.

Then it is on the Internet:

```bash
ping 10.0.2.2
wget -O - http://example.com/
```

What goes through:

- **TCP**, every connection the machine opens. Each one is ended at the router
  and opened again from your computer, so the far end sees your computer
  connect.
- **UDP**, every conversation, out of a socket of your computer's.
- **Names**, asked of `10.0.2.3`, are looked up with your computer's own
  resolver, whatever it uses. Only IPv4 addresses come back.
- **Ping** of the router is answered by the router. A ping further out goes
  from your computer through the ping sockets a program can open without
  privileges. macOS has them; on Linux they are often off, and without them
  only the router answers. They are turned on for every user with
  `sudo sysctl net.ipv4.ping_group_range="0 2147483647"`.

**`10.0.2.2` is your computer.** A connection to it reaches what your computer
serves on its own loopback: a web server started with
`python3 -m http.server 8000 --bind 127.0.0.1` is
`http://10.0.2.2:8000/` to the machine.

**Nothing comes in.** The machine reaches out and the answers come back, but
nothing outside can open a connection to it, as with a computer behind a home
router.

## Mac OS

Asante's driver comes on the disk of the
[EtherTalk Installer 5.2.9](https://vintageapple.org/macdrivers/nic/asant-installer-529.hqx),
for System 6.0.7 and later. A BinHex file of a StuffIt archive, it needs
`unar` to be opened; the disk image inside, `EtherTalk Installer.5.2.9.image`,
goes in a drive as it is.

1. Start the machine with the adapter on, and AppleTalk on as well:

   ```bash
   izmac -ram 4096 -ethernet nat -appletalk local System.img
   ```

   The control panel of MacTCP takes for granted that AppleTalk is on, even
   for the Ethernet: it reads AppleTalk's variables without looking whether
   AppleTalk has any, and with it off the Finder can stop with an address
   error when the panel is closed, as it would on a real Plus. Once MacTCP is
   set up, it runs without AppleTalk.
2. Run the **Installer** on the disk. The Easy Install refuses on a System 7
   that has a later AppleTalk than the one on the disk; choose **Customize**
   and **Asanté EN/SC software only**, which puts in the driver and leaves
   AppleTalk alone, then restart.
3. Put **MacTCP** in the System Folder; it is a control panel of its own,
   2.0.6 the last of it. Open it, choose **Ethernet Built-In**, which is the
   EN/SC, and in **More...** obtain the address **Manually**, with the
   gateway `10.0.2.2` and a name server `10.0.2.3` for the domain `.`, set as
   the default. Back in the control panel, the address is `10.0.2.15`.
   Restart.

From then on a program that speaks TCP/IP has the machine on the network:
MacTCP Ping pings the router, and NCSA Telnet 2.6 opens connections, to
`10.0.2.2` and a port, written after the address with a space, among them.

The Web is there too, as far as a browser of 1995 gets with it. MacWeb
1.00A3.2 runs on the Plus and shows pages, links and all, though not their
images. Its requests are HTTP/1.0 without the name of the site in them, which
most servers of today refuse; those that keep one site to an address answer,
[textfiles.com](http://textfiles.com/) for one, and so does a server of your
own on `10.0.2.2`. MacWeb comes on a 1.44Mb disk image, which the Plus cannot
read; its files, less the PowerPC copy of the application, fit on an 800Kb
one. The driver tests the adapter in loopback the first
time a program asks for it, and only then does the network come up.
