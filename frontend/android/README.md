# izmac for Android

[izmac](../../README.md) on Android: the same machine as on a computer, in an
application with its own screen, keyboard and list of disks. It needs Android 11 or newer
and a 64 bit processor. There are no releases yet, so it has to be built.

## The Macintoshes

The application opens on the list of your Macintoshes. There are two to begin
with, a Plus and a 128K, and *New Macintosh* adds more. **Tap one to turn it
on**; the button at its right opens its settings. They are to the application
what the [command line options](../../doc/options.md) are on a computer, and each
Macintosh keeps its own:

| | |
|---|---|
| Name, model and memory | [the models](../../doc/models.md), and as much memory as each can have |
| Internal and external drive | the diskettes that are in when it is turned on. With no disk at all it starts with MacPaint, or with MacWrite and MacPaint on the first models |
| Hard disks | up to seven, on the Plus. It starts from the last of the list that has a System, unless its Control Panel says otherwise |
| Speed | the real one, twice, four times, or as fast as the telephone can |
| Date it starts at | today, or another for the software that needs it |
| Clipboard and [printer](../../doc/printing.md) | shared with Android, and saved as pictures |
| [AppleTalk](../../doc/appletalk.md) | off, on, or with other emulators on the same Wi-Fi |
| Shared folder | below |
| [Ethernet](../../doc/ethernet.md) | the Internet, for a System with the driver of the adapter and MacTCP |
| ROM | downloaded the first time it is needed, or taken from a file of yours |

What you change is saved as you change it. If that Macintosh is on, or where you
left it, it is used when it restarts, and the application offers to do that as you leave.

Leaving the application stops the Macintosh where it is, and it goes on from
there when you return, even if Android has needed the memory meanwhile and ended
the application. Its clock is on time all the same. **Shut Down** on the
Macintosh turns it off and goes to the list.

One runs at a time, but you can go from one to another: the one you leave stays
in the list as *Where you left it*. Two that share a disk are the exception,
since only one can have it, and the application asks which. While a Macintosh
is there its disks are its own, and can not be renamed nor deleted.

What can not wait is what is on the network: a shared folder that was open says
that its connection has closed down, and is opened again from the Chooser. And
an update of the application may not be able to go on from where another version
left off. It says so, and the Macintosh starts from the beginning, so save
before you update.

## The disks

The other half of the first screen is *Disks*, with all there are and the
Macintosh each is in. There are three ways to have more:

- *Download software…* has the disks of the [activities](../../doc/activities/README.md):
  Systems, applications, languages, games, network programs, Linux and CP/M.
  The button at the end of each says where it comes from, what it is and how
  big, with a link to its activity. A
  few are in grey: they are StuffIt and Compact Pro archives, which izmac
  leaves to `unar`, a program for computers.
- *Add from Files* takes from the telephone whatever izmac takes on the
  command line: disk images, archives with images or software in them, and
  loose files, which are put on a disk of their own. What is added is **a
  copy**, that the Macintosh writes to; your file is never touched.
- *New disk* makes an empty one, a diskette or a hard disk, already formatted.

Tap a disk to make a Macintosh with it, read what to do with it, duplicate it,
rename it, delete it, or *Export a copy…*, which takes it out with everything
saved on it. The name is the one of the list: the one on the desktop of the
Macintosh is changed there. A disk in use can not be renamed nor deleted.
Deleting the application deletes its disks.

Wherever a disk is asked for, in the settings of a Macintosh or as it runs, the
list that opens has all there are, with the ones that do not fit there or are
in a drive already in grey, and the same three ways to have another. MacPaint
1.5, and the MacWrite and MacPaint of the first models, are always on it, and
are downloaded when they are first chosen.

## With the Macintosh on

**Touch the screen and the machine points there, with the button down.** Pull a
menu down and let go on the line you want, drag an icon, tap twice to open one.
Fingers are wide and these screens are small, so there is another way: with
the trackpad button on the finger pushes the pointer from wherever
it is, a tap clicks, and a tap followed by a drag drags. A mouse plugged in
points by itself.

**Two fingers** make the screen larger, up to five times, and move it.

The lights on the bottom left are the disks in use: green for the diskettes, red
for the hard disks.

The seven buttons are, in order:

| | |
|---|---|
| Disks | what is in the drives, to insert a diskette or eject it |
| Keyboard | show or hide the keyboard. It is lit while it is shown |
| Paste | put the text on the clipboard of Android on the one of the Macintosh. The other way there is nothing to press: what is copied on the Macintosh is on both |
| Trackpad | the touch as a trackpad, as above. It is lit while it is on |
| Fast forward | full speed for as long as it is held |
| Turn off | asks first. It is better to choose *Shut Down* in the *Special* menu |
| More | full speed until it is chosen again, a screenshot, the printed pages, the settings, restarting, and the list of Macintoshes |

Eject a diskette by dragging it to the Trash, as always; the button is for
when the Macintosh can not. Hard disks are changed in the settings, and
the machine has to restart to see them.

The keyboard is the one the model came with. Shift, option and command can be
held as you type with another finger, or tapped, and then stay down for the
next key; the keys show the signs they type with shift. The keypad is there when the telephone is on its side. A keyboard
plugged in works too, with the keys paired as [on a
computer](../../doc/controls.md).

Screenshots and printed pages go to *Pictures/izmac*. *Printed pages*, in the
menu and on the first screen, has them by jobs, to send the ones you choose as
one PDF, which is also left in *Download/izmac*.

## The shared folder

With *Shared folder* on, a folder of the telephone is a file server for the
Macintosh. On the side of Android it is *izmac* in the Files application,
among the places to copy to and from. On the Macintosh it is in the Chooser,
under AppleShare, with the name of the telephone: log in as a guest. The
System has to have [AppleShare](../../doc/appletalk.md) installed.

## What it does not have

The tracers, and the rest of the [command line options](../../doc/options.md) that are
not named above.

## Building it

You need [Go](https://go.dev/dl/) 1.26 or newer, a JDK of version 17 or newer,
and the Android SDK, with its licences accepted, in `ANDROID_HOME`. The first
build downloads the rest: Gradle, and the platform, the build tools and the NDK
of the SDK if they are not there.

From this folder:

```bash
./gradlew installDebug      # build it and put it on the telephone connected
./gradlew assembleDebug     # only build it, in app/build/outputs/apk/debug
go test ./bridge            # the tests of the bridge
```

It is a Go module of its own, for what it needs not to be asked of who builds the
rest of izmac, and is in two parts:

- `bridge`, a Go package that offers the machine in the few types that cross
  from Go to Android. Gradle runs
  [gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile), at the
  version pinned in `go.mod`, to make an Android library of it.
- `app`, the application, in Kotlin with nothing but what Android has.
