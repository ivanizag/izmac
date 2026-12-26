# Test images

The ROM and the disks the end to end tests run on. They are here so that every
test runs on a fresh checkout and none skips for want of a file. They are only
read by the tests, through `testImages_test.go`, never by the program, and no
test changes them: each machine gets a copy of its own.

| Image | Size | What is on it |
|---|---|---|
| `macplus.rom` | 128K | The Macintosh Plus ROM v3, checksum 4D1F8172, the revision izmac targets |
| `system6.dsk` | 800K | A startup diskette of System 6.0.8, with the System of the Utilities 1 diskette, which has the drivers AppleShare needs and only the Chooser for desk accessory. AppleShare, MultiFinder, TeachText and a text file, *Read Me* |
| `system6.img` | 2M | System 6.0.8 on a bare HFS volume, no partition map and no driver, with the desk accessories in its System: Alarm Clock, Calculator, Chooser, Control Panel, Find File, Key Caps and Scrapbook, the Key Layout Key Caps needs, the Keyboard, Mouse and Sound control panels, and the ImageWriter driver. TeachText, *Read Me* and an empty folder |
| `system7.img` | 4M | System 7.1.2 on a partitioned disk with the Apple driver. Chooser, Note Pad, Calculator, Key Caps and Scrapbook; AppleShare and File Sharing, with Sharing Setup and Users & Groups; TeachText, *Read Me* and a folder, *Shared* |
| `macpaint.dsk` | 400K | MacPaint 1.5 with System 2.0 and Finder 4.1, the diskette izmac starts when nothing is named |
| `mac128k.rom`, `mac512k.rom` | 64K each | The two revisions of the 64K ROM of the Macintosh 128K and 512K, checksums 28BA61CE and 28BA4E50, the ones izmac downloads for `-model 128k` and `-model 512k` |
| `system41.dsk` | 800K | System 4.1 and the Finder 5.5, of 1987, on a startup diskette and nothing else |
| `teachtext.bin` | 19K | TeachText in MacBinary, an application as the archives keep them |
| `hddriver.img` | 64K | The start of a disk formatted by Apple's HD SC Setup, its partition map and driver: for the test that a bare volume can borrow the SCSI driver of another disk, as `-scsidriver` does |
| `system-tools.dsk`, `utilities-1.dsk`, `utilities-2.dsk`, `printing-tools.dsk` | 800K each | The four diskettes System 6.0.8 came on, as they were: the Installer, HD SC Setup, Font/DA Mover and the printer drivers |

The disks and archives of the [activities](../doc/activities/README.md) are
kept as they were downloaded, each the one the activity sends its reader to,
so that the pictures it shows are what the reader will see:

| Image | Size | What is on it |
|---|---|---|
| `macwrite.dsk` | 400K | MacWrite 4.5 with System 2.0, *About MacWrite* and a *Sample Memo* |
| `multiplan.dsk` | 400K | Microsoft Multiplan 1.11, with its help file |
| `basic.dsk` | 400K | Microsoft BASIC 2.0 and its sample programs, in DiskCopy 4.2 |
| `hypercard.dsk` | 800K | HyperCard 1.1, its Startup diskette, which starts it with no Finder |
| `resedit.sit` | 426K | ResEdit 2.1, the diskette of the book *ResEdit Complete*, in StuffIt |
| `bolo.sit` | 731K | Bolo 0.99.7, the tank game, in StuffIt, as the Tucows archive kept it |
| `loderunner.dsk` | 400K | Lode Runner |
| `darkcastle.dsk` | 800K | Dark Castle 1.2, which starts the game with no Finder |
| `pagemaker.zip` | 339K | PageMaker 1.2, of 1986, its two 400K diskettes in DiskCopy 4.2 in a zip, which izmac opens as the two diskettes: *PageMaker Startup*, with the System, and *PageMaker Program*, with the Quick Tour and its text and graphics |
| `crystalquest.dsk` | 800K | Crystal Quest 2.2.5 and *Crystal Quest Sounds*, moved by `build.sh` from the 1.44 MB diskette the Internet Archive keeps, which a Plus cannot read |
| `mpw3-cdrom.zip` | 5.6M | The CD of MPW 3.0 and 3.1, of 1989, a zip of its image as the Macintosh Repository keeps it, which izmac opens as it is |
| `thinkpascal-1.dsk`, `thinkpascal-2.dsk` | 800K each | The first two of the four diskettes of THINK Pascal 4.0: the application, and the archive of its interfaces and libraries |
| `asante-installer.hqx` | 637K | Asante's EtherTalk Installer 5.2.9, with the driver of the EN/SC, the disk image of its diskette in StuffIt in BinHex, which izmac opens as the diskette |
| `mactcp.dsk` | 800K | MacTCP 2.0.6, the control panel, on a diskette of its own |
| `mactcp-ping.sea.bin` | 42K | MacTCP Ping 2.0.2, a self-extracting archive in MacBinary |
| `telnet.sit.hqx` | 168K | NCSA Telnet 2.6, in StuffIt in BinHex, which izmac opens as a diskette with its files |
| `macweb.hqx` | 244K | MacWeb 0.98a, the browser of EINet, in BinHex |
| `fetch.sit` | 480K | Fetch 3.0.3, the FTP program of Dartmouth College, in StuffIt, which izmac unpacks onto a disk of its own |
| `system1.dsk` | 400K | The System Disk of January 1984, System 0.97 and Finder 1.0, as WinWorld keeps it |
| `writepaint.dsk` | 400K | MacWrite and MacPaint 1.0, of January 1984, with the same System, the diskette sold with the Macintosh 128K, and the one izmac starts on the 128K and the 512K when nothing is named |
| `cpm68kmac.dsk` | 800K | CP/M-68K 1.3 for the Macintosh Plus, the boot diskette of the v1.2 release of [cpm68kmac](https://github.com/ivanizag/cpm68kmac), with DRI's utilities, MicroEMACS and TE |
| `cpm68kmac_400.dsk` | 400K | CP/M-68K 1.3 for the Macintosh 128K and 512K, the 400K boot diskette of the v1.2 release of cpm68kmac, with PIP, STAT, ED, DDT, DUMP, SD, INIT, MORE, FIND, SETUP and EJECT |
| `cpm68kmac_software.zip` | 3.0M | the software disk of the same release, `cpm68kmac_software.hda`, a bootable 72M hard disk of six CP/M partitions, zipped: DRI's tools, editors, languages, WordStar, dBASE II and games |
| `cpm68kmac_diskmaker.zip` | 620K | the hard disk of the same release, `cpm68kmac_diskmaker.hda`, 20M, zipped: System 6.0.8 and CP/M Disk Maker, which writes the CP/M boot diskette on an 800K floppy |
| `turbogopher.bin` | 257K | TurboGopher 1.0.5, of 1992, the Gopher program of the University of Minnesota, in MacBinary, from the Info-Mac CD of May 1993 |
| `linux-plus.dsk` | 800K | Nugget Linux 0.5, its single diskette, which starts a shell |
| `linux-plus-set.dsk`, `linux-plus-set-2.dsk` | 800K each | Nugget Linux 0.5, the two diskettes of its set with networking and the desktop |
| `macminix.sea.hqx` | 5.2M | MacMinix 1.5.10.7, MINIX 1.5 for the Macintosh, a self-extracting Compact Pro archive in BinHex, which izmac unpacks onto a disk of its own |

The System 6 hard disk is bare and the System 7 one partitioned on purpose,
so that both ways a disk reaches the bus are tested. System 7 does not fit on
a diskette the Plus can read, which is why it is on a hard disk at all.

The bootable ones made here, the System disks, have been started once and
shut down, so the Finder's desktop file is already on them and the tests do
not wait for it to be built. Those kept as they were downloaded have not.

## Making them again

`build.sh` makes them with hfsutils, python3, unzip and unar, from disks it
downloads from the Internet Archive: the Plus ROM of the Macintosh ROM
archive, the MacPaint diskette izmac itself starts, and the hard disk, the
supplement disk and the diskettes of the
[MacPack](https://archive.org/details/macpack), a pack of software for the
Macintosh Plus core of MiSTer. The software of the activities comes from the
Internet Archive too, its Macintosh software and its copy of the Tucows
archive, but for THINK Pascal, which comes from WinWorld, MPW, MacTCP, MacTCP
Ping and NCSA Telnet, which come from the Macintosh Repository, Asante's
driver, from VintageApple, and Nugget Linux, from its release on GitHub. The
Macintosh Repository lets a guest download a file every ten minutes, and
`build.sh` waits as long between them. The downloads, about 495 MB, are kept in
`~/.cache/izmac-test-images` and checked against the SHA-256 they had when the
images were made. Then each image is started once, in place:

```bash
test_images/build.sh
IZMAC_SETTLE_TEST_IMAGES=1 go test -run TestSettleTestImages ./e2e_tests
```

The positions the tests click at depend on what is on the disks: a desk
accessory more in a System, or a file more on a disk, moves things the tests
look for. After making them again, run all the tests.
