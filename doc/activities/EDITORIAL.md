# Writing activities

How the pages in this folder are made, and what makes them good. This is
mainly for the language models that write new activities, and for whoever
reviews their work. Nothing links here on purpose: it is not documentation
for izmac's users.

## What an activity is

An activity is one thing a Macintosh Plus owner really did in the second half
of the eighties. It is walked through step by step, and the reader sees on the
way what the machine showed back then. Its parts are:

- a page, `doc/activities/<name>.md`;
- an entry on [README.md](README.md), with a title, a picture that links to
  the page, and a paragraph;
- its images, in `doc/activities/images/<name>/`. They are made by running the
  machine, never drawn or edited by hand.

The list of activities is linked from the "Things to do" row of
`doc/manual.md`. A new activity only needs an entry in `README.md`.

## How to make one

1. **Propose before writing.** List candidate activities with a line each, and
   let the user choose. Write only the ones chosen.
2. **Do the activity on the emulator first**, in the `activities` package,
   and look at every image it makes. Write the text from what the machine really
   does, not from memory of what it did.
3. **Add a function to the generator**: `<name>Screenshots(t *testing.T)` in
   a file of its own, `activities/<name>_test.go`, run from
   `TestActivityScreenshots` in `activities/activities_test.go` with
   `t.Run`. It makes its machine with `testConfig` and `buildTestMac`, and
   drives it with an `operator.Operator`: `MoveTo`, `Click`,
   `DoubleClickAt`, `Drag`, `ChooseFromMenu`, `PressKey`, `Command`,
   `TypeString`, `WaitForApplication` and the rest, each failure stopped
   with `must`.

   Then it takes pictures into an `Album` of the page: `Screenshot`,
   `ScreenshotOf` (which adds a label), `Write`, or a `Record(...)`
   recording saved with `SaveRecording`. The album, the frame and the
   recorder are exported, for anyone writing activities of their own.
4. **Generate the images:**

   ```bash
   IZMAC_ACTIVITY_SCREENSHOTS=1 go test -count=1 -run 'TestActivityScreenshots/<name>' ./activities
   ```

   Without the variable the test skips itself. It overwrites the images of
   the activities it runs.
5. **Look at every image and every GIF before committing**, every frame of
   the GIFs included. A contact sheet of the frames, made with PIL, is the
   quickest way to check. Then delete any image the pages no longer use, and
   check that every image a page names exists.
6. **Commit the generator, the pages and the images together.** The images
   are not ignored, thanks to the `!doc/activities/images/*/*.png` and `*.gif`
   lines of `.gitignore`.

## Disks and software

**The reader and the generator use the same files.** A page's pictures are
only true if the reader runs what the generator ran. The generator uses only
two sources:
- what izmac downloads by itself: the Plus ROM and the MacPaint diskette,
  and for the 128K and the 512K their ROM and the MacWrite and MacPaint 1.0
  diskette;
- the images committed in `test_images/`.

Anything an activity needs goes in one of those two before the page is
written.

### Where to look

- **The Internet Archive comes first**, because downloads from it can be
  pinned and repeated, and readers can get the same file. The images so far
  come from:
  - the [MacPack](https://archive.org/details/macpack), a pack of Plus
    software for the MiSTer core, with a hard disk, a supplement disk and many
    diskettes;
  - the [Macintosh ROM
    archive](https://archive.org/details/mac_rom_archive_-_as_of_8-19-2011);
  - the [MacPaint diskette](https://archive.org/details/mac_Paint_2).

  Search there by program and version, and look inside the items. Many
  bundle many disks in one zip, which `build.sh` reads one member at a time.
- **Most software comes in archives** rather than as disk images: BinHex,
  MacBinary, StuffIt, zip, 7-Zip. izmac opens these directly ([Disks and
  archives](../disks.md#archives); StuffIt, 7-Zip and RAR need `unar`). So a
  reader can often be sent straight to the archived file, as downloaded,
  without unpacking it first. Use `-persist` when what the Macintosh saves on
  it must last.
- **An archive of the Internet Archive often works as it is**, a zip with the
  scans of the box beside a StuffIt archive of a disk image, say: izmac goes
  through the layers and leaves out what is not a disk. Try the download
  itself before repackaging anything, and send the reader to it if it works.
- **Check that it runs on a Plus**, or on the model the activity is about,
  with `-model` (the 128K, the 512K or the 512Ke, see
  [models.md](../models.md)). On a Plus that means:
  - the 68000;
  - at most 4 MB of memory;
  - System 1 to 7.1;
  - 400K or 800K diskettes, or SCSI disks.

  Many archived programs need a Mac II, color or a 68020. Try them on izmac
  before planning an activity around them.

### What we want on them

- **The software of the time, as Apple shipped it**, so the screen looks the
  way an owner's did. Pick the version a Plus owner would have had for the
  activity: System 2.0 and MacPaint 1.5 for 1985, System 6 for the late
  eighties, System 7.1 for networking. Avoid later utilities, extensions and
  customisations.
- **The smallest image that works.** A 400K or 800K diskette is best. Use a
  hard disk only when the software does not fit: System 7 doesn't fit on a
  diskette the Plus can read.
- **Only what the activity needs.** Every extra file, folder or desk
  accessory moves icons and menu items, and both the activities and the e2e
  tests click on those by position.
- **Names the reader can follow**, such as *Read Me* and *Shared*. Disk
  names may be changed during the activity, as *Ada's Disk* is.
- **Bootable images settled.** Start each bootable image once, so the
  Finder's desktop file is already on it (`TestSettleTestImages`). Without
  that, the first start looks different and is slower.
- **Nothing the reader would have to make.** If an activity needs a
  prepared disk, prepare it in `build.sh` and commit it. Never ask the reader
  to use hfsutils or a disk tool.

### Adding a disk to `test_images/`

1. In `test_images/build.sh`, add the source with `fetch`: a name, its
   `archive.org/download` URL and its SHA-256. Downloads are cached in
   `~/.cache/izmac-test-images`.
2. Build the image from it with the hfsutils helpers already there (`get`,
   `put`, `text`, `blank`). Copy only what is needed.
3. Run `build.sh`, then the settle step:

   ```bash
   IZMAC_SETTLE_TEST_IMAGES=1 go test -run TestSettleTestImages ./e2e_tests
   ```
4. Add a row to the table in `test_images/README.md`, with its size and
   exactly what is on it.
5. Add a constant for it in `testImages_test.go`, and run all the tests: a
   changed image can move what the existing tests look for.

Copyright is not a concern for the files in `test_images/`. They are there
for testing and for these pages, and their sources are public archives.

### Telling the reader where to get it

- **When izmac downloads the files by itself**, say so, and link the Internet
  Archive items it gets them from.
- **When the file is in the repository**, link its page on GitHub and tell
  the reader to click *Download raw file*.
- **When the original archive works as it is**, link the Internet Archive
  item, and say which file in it to download.
- **Say what to rename the file to**, and **when to make copies**: each
  running machine needs a disk of its own, because two machines writing to
  the same file would ruin it.

## The page

- **Start with the history.** One or two paragraphs on what this was in its
  day, and why people did it. Then a paragraph on what this page does.
- **"What you need"** says what to download and from where, as an end user
  would get it:
  - The Internet Archive is preferred.
  - A file from izmac's repository is linked on GitHub, with *Download raw
    file* named as the button to click.
  - Say how to rename or copy a file when the steps need it, for example
    `ada.img` and `grace.img`.
  - When izmac downloads everything by itself, say so and say what it
    downloads.
- **End "What you need" with "On a real Macintosh Plus"**, a `###` with a
  paragraph for the reader with the real machine: which device each file
  goes on, a Floppy Emu or a real diskette, a BlueSCSI renamed
  `HD60_512.hda`; how to make a disk image of an archive or a folder with
  `izmac -persist`; the memory the page needs; and what of the page is
  izmac's own, such as `-share`, `-ethernet nat` and its addresses, or
  printing to an image. It ends linking
  [On a real Macintosh Plus](../real-hardware.md), which has the devices.
  A Plus has one diskette port, so one Floppy Emu: a page that needs a
  hard disk and a diskette puts the hard disk on a BlueSCSI.
- **Number the steps once for the whole page.** The numbering continues
  across the `##` sections; it does not restart in each one.
- **Each step starts with the action in bold**, such as "**Double-click the
  diskette.**". Then comes what happens, then the picture, then the
  explanation of what the picture shows and why it mattered then.
- **Write for someone who has never seen a Macintosh.** Name a button or
  menu item by the words on it, in italics, and say where it is, such as "the
  box at its top left" or "the right one of the sixth row". Explain the
  keyboard mapping when a key is needed: the Command key is Command on a Mac,
  the Windows key on a PC, or Alt on either.
- **Command lines go in `bash` blocks**, followed by a sentence on each
  option that matters.
- **Say when an option's file need not exist yet.** Readers worry about it.
  For example, a `-pram` file is created on the first write.
- **Dates, prices and names are claims too.** Say only what is sure, or
  leave it out: who wrote a program, what year it came out, what it cost.
  Several had to be corrected in the first drafts: a version the Plus
  "came with", who named the fonts, a printer "twice as slow".
- **Every claim must be true of what the emulator shows.** Check versions,
  sizes, names and timings on the machine. Remove claims that cannot be
  checked: a "diskette noise" line and a claim about System 7's memory were
  taken out for that reason.
- **Give the real time of anything slow**, such as "about a minute on a
  Macintosh Plus", especially when a recording shows it faster.
- **When two Macintoshes take part**, name them by their owners, for example
  *Ada's Mac* and *Grace's Mac*. Say at the start of each section which
  machine its steps are on. Show the second machine's pictures on the right
  with `<p align="right"><img src="..." alt="..."></p>`. The first machine's
  pictures stay as normal Markdown images on the left. The label in the frame
  says which machine each picture is from.
- **End with "What next"**, linking to the next activity or to the part of
  the manual that goes deeper.
- **Start each page with a link back**, `[Back to the activities](README.md)`.

## Screenshots

- **Every picture is made by the generator**, from the images committed in
  `test_images/` or from what izmac downloads by itself. Never use anything
  local and uncommitted.
- **The frame is part of the picture.** `Frame` draws a black, CRT-like
  border with rounded corners and leaves the corners outside it transparent.
  Rounding the screen itself looked like cut-off triangles.
- **Label the frame** (`ScreenshotOf` with a label, or `Record(op, label)`)
  only when more than one machine takes part.
- **Take the picture once the screen is finished.**
  - A fixed wait is fine for something quick.
  - For anything that builds up over time, detect the state from the pixels
    and keep the last good frame. MacPaint's page while printing is an
    example: `showsThePage` keeps the last frame with the page on screen,
    drawn whole. A picture taken too early, with the page half drawn, was
    sent back in review.
- **Keep `m.Screenshot()`, not `m.GetImage()`.** `GetImage` returns the same
  buffer on every call, which the machine keeps drawing into; `Screenshot`
  is a copy.
- **Every run makes the same pictures.** `testConfig` starts every machine
  at the same time, `activityStart`, the first of October of 1991 at ten, so
  the clocks show the same time on every run, and what goes by the time
  comes out the same too, as anything random a program does. Pictures change
  only when the emulator, the images or the steps do.
  - Date the files and folders the generator makes on the host for a shared
    folder with `predate`, or the host's own time gets into the machine
    through them.
  - LocalTalk over UDP goes through the host's network, and the two
    machines of an activity that uses it can come out different.
- **The layout must be the same on every run.**
  - The System 7 Finder rearranges the icons of a disk window if it is left a
    while, so open the window as soon as the Finder starts.
  - Do things in the order that keeps icons where the text says they are.
- **Show the result of each important step**, not every step. A picture that
  looks the same as the one before it adds nothing.
- **The main page groups the activities by theme**, each with a picture
  320 pixels wide in an `<img>` tag, a link to the page, and a paragraph.
- **A printed page is kept from its top to half an inch below the printing**
  (the album's `KeepPrintedPage`), outlined, its cut edge in dashes. A whole
  page of eleven inches with a few lines at the top reads as a picture that
  did not finish loading.
- **One picture of one thing.** A GIF that ends on what the next screenshot
  shows makes the screenshot redundant; drop it, unless the main page uses it
  as a thumbnail.
- **One activity per program**, even for short ones such as a game: a page
  of two programs is two pages.
- **Keep the main page's thumbnails as PNGs.** `disk-window.png` is still
  generated because `README.md` uses it, even though the page uses a GIF
  there.

## Animated GIFs

- **Use a GIF when the movement is the point**, such as:
  - the start-up sequence;
  - a window zooming out of its icon;
  - a menu dropping and its items highlighting;
  - an outline dragged to the Trash;
  - a rectangle stretching;
  - the spray can;
  - the blinking question-mark disk;
  - File Sharing starting;
  - the copy dialog counting down.
- **A before-and-after also works**, even when the change is instant. The
  paint bucket fills at once on a Plus, and still makes a satisfying GIF.
- **Use a PNG when what matters is the end result** and the process is long
  and slow. MacPaint's printing was tried as a sped-up GIF and rejected; a
  PNG of the page fully drawn replaced it.
- **The first and the last frame must both be worth looking at.**
  - Before recording, move the pointer, unrecorded, onto what is about to be
    used, so the first frame shows the setup and not the pointer travelling
    across the screen.
  - End on the result: the window open, the menu down with an item
    highlighted, the copied folder inside the opened folder, *Stop* on the
    button.
  - Do anything that would spoil the last frame, such as letting go of a
    menu, after `save`.
- **Skip boring beginnings.** Start-up begins at the question-mark disk
  (`waitForAQuestionMark`), not at the black screen and the memory test.
- **Real speed by default.** Speed up only waits that would be tedious, and
  say so in the text, with the real time. File Sharing starting is recorded at
  five times its speed by running 30 frames per capture of 10 hundredths of a
  second.
- **Still stretches are capped** at `LongestStill`, three seconds, so waits for
  the diskette or the network don't stall the GIF. The last frame gets an
  extra hold, the `hold` of `SaveRecording`, so the result can be seen
  before the loop starts again.
- **Use `Recording.Glide` to move the pointer during a recording.** The
  operator's `MoveTo` jumps between two pictures, while `Glide` moves in small
  steps and captures each one.
  - Use `Press` for the button and `DoubleClick` for a double click, and
    `Run(frames, every)` to let the machine go on while capturing.
  - Capture every 2 frames or more: browsers slow down GIF delays shorter
    than two hundredths of a second.
- **Keep the files small.** The recorder uses four colours and stores only
  the part of the screen that changed. The GIFs so far are 4 to 33 KB.
- **The pointer may not show.** MacPaint hides it while spraying, so only the
  paint shows the movement. Say so if it matters.

## Driving the machine

- **Go down a menu first, then across.** Moving diagonally from the menu bar
  goes over the next menu's title and opens that menu. `ChooseFromMenu`
  already does it in this order. With `Glide`, stay well below the menu bar:
  the pointer can overshoot into the bar when it moves back up.
- **The Finder 4.1 of System 2.0 has no Command-W.** Close windows with
  their close box, for example Get Info's at (24,40).
- **Some windows ask to save when closed.** In System 7, closing a sharing
  window asks for confirmation, and Return answers it.
- **Wait for System 7 to settle** before using the Apple menu: run
  `systemSevenBootFrames` after the Finder starts.
- **Guest access to a System 7.1.2 File Sharing server didn't work.** The
  Chooser greys out Guest even after it is allowed in Users & Groups. Log in
  as the owner, a registered user, instead.
- **For two machines**, give both configurations the same
  `localtalk.NewNetwork()` as `LocalTalkNetwork`. Run the
  first on a goroutine of its own while the second is driven, and stop it
  before taking its pictures.
- **MacPaint 1.5:**
  - Tools are in two columns, at x = 29 and x = 54, with rows at y = 40, 62,
    84, 106, 128, 150, 172, 194, 216 and 238.
  - The paint bucket is at (29,84), the spray can at (54,84), the pencil at
    (54,106), and black, the first pattern, at (127,306).
  - Command-click with the pencil opens FatBits on the place clicked; FatBits
    from the Goodies menu opens it somewhere else.
  - Print Final has no dialog. It draws the page as it prints, which takes
    about forty seconds.
- **The 128K is slow, and loses what is done too early.** The Finder
  ignores clicks while it reads the diskette, and MacPaint throws away a click
  made while it loads a font size. Wait after each step, longer than on a
  Plus, and look at the pictures.
- **Finder 1.0 takes a click on the drawing of an icon**, not on the empty
  corners of its square, nor on its name: aim at the middle of what is drawn,
  MacPaint's at (108,90) on the Write/Paint diskette.
- **A double click does not always register** in an application, ResEdit's
  lists and dialogs for one. Use the menu command for opening instead, or
  select and click the dialog's button.
- **The System 6 Finder has no Command-W for a desk accessory**: Command-W
  is passed to it as a key. Close it with its close box.
- **A paste from the host** is the operator's `Paste`, which runs the machine
  until the Scrap Manager has taken it. Many applications, TeachText among them,
  keep their own clipboard while they run and only read the System's when
  they start; show a paste where it arrives, in the Finder's Show Clipboard.
- **Diskettes are put in with `InsertDiskette`**, and the swapping a
  Macintosh of one drive asks for is the operator's `SwapDiskettes`, which
  puts the other one in whenever the drive is left empty. The Installer asks
  for its diskettes by name and does not give a wrong one back, so
  `FeedDiskettes` gives them in the order it asks for them, found by trying.
  Both take a function they call every half second, for a recording.
- **A file the Mac writes to the host**, a page of the printer or a file on
  `-share`, is waited for by looking at the host: `waitForPages` runs the
  machine until no page has come out for twenty seconds.
- **The share's server is named after the host** unless the configuration's
  `ShareName`, `-sharename` on the command line, says otherwise; the
  generator sets it, so the pictures do
  not show the name of the computer they were made on.
- **Exploring a new program is quicker with a throwaway test** that starts a
  machine and runs a script of clicks, keys and screenshots from a file,
  with a contact sheet of the screenshots at the end. Keep it out of the
  commit.
- **Find coordinates on a screenshot**, then check them in the next image.
  The frame adds 14 pixels on each side, so subtract 14 from coordinates
  measured on a framed image.

## Review

- **The user reviews the style of the first pages and comments on the pull
  request.** Address each comment, regenerate, look again, push, and answer
  on the comment.
- **Points made in review apply to all activities**, not just the one they
  were made on. When one comes up, add it to this file.
