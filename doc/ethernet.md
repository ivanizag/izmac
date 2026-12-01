# Ethernet

[Back to the manual](manual.md)

The Macintosh Plus has no Ethernet, and the way one was given it was through
the SCSI port: an adapter that sat on the bus like a disk and carried frames
instead of blocks. izmac has one of those, the Asante EN/SC, a DP8390 network
chip behind a SCSI interface, and a network on the other end of its wire.

What it is for today is Linux.
[Nugget Linux](https://github.com/ActionRetro/nugget-linux) drives the EN/SC
with a driver of its own, and with it the machine gets a TCP/IP of its own:
`ping`, `wget`, `nc`, `telnet` and the name lookups.
Asante's driver for Mac OS speaks to the same adapter, but it has not been
tried here.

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
