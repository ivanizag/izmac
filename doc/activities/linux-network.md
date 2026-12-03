# Linux on the Internet

[Back to the activities](README.md)

The second diskette of Nugget Linux is what the first has no room for: a
kernel with networking, the driver of the Asante EN/SC and the commands of a
machine on a network. With the two of them and the adapter, the Plus brings
up Ethernet with one command and talks TCP/IP with the same programs any
Linux has, from a shell on a 68000.

This page starts the two-diskette set with izmac's EN/SC on the bus, brings
the network up, and reaches your computer with `ping`, `wget` and `nc`.

## What you need

- **`linux-plus-set.dsk` and `linux-plus-set-2.dsk`**, the two diskettes of
  the set of Nugget Linux 0.5, from izmac's repository: open
  [test_images/linux-plus-set.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/linux-plus-set.dsk)
  and
  [test_images/linux-plus-set-2.dsk](https://github.com/ivanizag/izmac/blob/main/test_images/linux-plus-set-2.dsk),
  and click *Download raw file* on each.
- **The two pages of the [MacWeb](macweb.md) activity**,
  [index.html](listings/macweb/index.html) and
  [links.html](listings/macweb/links.html), in a folder of their own, and
  **Python 3** to serve them.
- **`nc`** on your computer, which macOS and most Linux have.

### On a real Macintosh Plus

The two diskettes go on a Floppy Emu, or written on a real diskettes, in a
Plus with four megabytes. The EN/SC has to be a real one, on the SCSI port,
and the addresses are those of your network rather than izmac's `10.0.2.x`.
[On a real Macintosh Plus](../real-hardware.md) has more.

## Start it with the adapter

1. **Start izmac with the first diskette, the adapter, and four
   megabytes**:

   ```bash
   izmac -ram 4096 -ethernet nat linux-plus-set.dsk
   ```

   `-ethernet nat` puts the EN/SC on the SCSI bus, with izmac's network on
   its wire.

2. **Drag `linux-plus-set-2.dsk` onto the window when it asks for it**,
   after about a minute. The loader ejects the first diskette, and looks for
   the second in the internal drive only; starting izmac with both does not
   do.

3. **Wait for the prompt**, a few minutes after switching on. This kernel
   found the adapter as it started, and says so in its messages, as
   `eth0: Asante EN/SC (ENSC-02) at SCSI ID 6`.

   ![The shell](images/linux-network/shell.png)

## Bring the network up

4. **Type `eth-up 10.0.2.15 10.0.2.2 10.0.2.3`**, and press Return. That is
   the address of the machine, the router and the name server of izmac's
   network. `eth-up` would take the router to be the address with `.1` at
   the end if it were not told, which is not where it is.

   ![The network up](images/linux-network/eth-up.png)

   Type `clear` before each of the next commands to start from an empty
   screen.

5. **Type `ping -c 3 10.0.2.2`.** Three pings to the router, three answers.
   The times, a tenth of a second or more, are the Linux driver asking the
   adapter whether anything has arrived: it has no interrupt to say so, and
   is asked a few dozen times a second.

   ![The router answers](images/linux-network/ping.png)

## Reach your computer

6. **Serve the folder of the two pages**, in a terminal of your computer, in
   that folder:

   ```bash
   python3 -m http.server 8000 --bind 127.0.0.1
   ```

7. **Type `wget -O - http://10.0.2.2:8000/` on the Plus.** `10.0.2.2` is your
   computer, as seen from izmac's network. `wget` fetches the page and, with
   `-O -`, prints it instead of saving it: the HTML as it comes.

   ![The page](images/linux-network/wget.png)

8. **Listen with netcat on your computer**, in another terminal:

   ```bash
   nc -l 2323
   ```

   Some versions of netcat on Linux want `nc -l -p 2323`.

9. **Type `nc 10.0.2.2 2323` on the Plus**, the same program the other way
   round, connecting rather than listening. Then type a line at either end,
   with Return, and it shows at the other.

   ![A line each way](images/linux-network/nc.png)

10. **Press Ctrl-C on the Plus to stop it**, which on izmac is Alt-C, or
    the Windows key and C on a PC. The connection closes at both ends.

## What next

[The Nugget desktop](nugget-desktop.md) is the other half of the second
diskette. [Ethernet](../ethernet.md) in izmac's manual says more about the
adapter and izmac's network, and how to reach the Internet beyond your
computer: `wget` and the names of the Internet work from here too.
