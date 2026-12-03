# A page in PageMaker

[Back to the activities](README.md)

In 1985 Aldus, a small company in Seattle, brought out **PageMaker** for the
Macintosh. With it, a page could be laid out on the screen as it would be
printed: columns of text, pictures, headlines, all moved about with the
mouse, and then printed on Apple's new LaserWriter. Work that had gone to a
typesetter and a paste-up artist could be done at a desk, and it was called
*desktop publishing*. Newsletters, leaflets and magazines moved to the
Macintosh. Aldus took its name from Aldus Manutius, a printer of Venice of the fifteenth century.

This page lays out a page in PageMaker 1.2, of 1986, from the text and the
picture of its Quick Tour, and prints it on the ImageWriter.

## What you need

**PageMaker 1.2**, from the Internet Archive: open
[its page](https://archive.org/details/PageMaker_v12_SanIncCrack) and
download **`PageMaker v1.2 (san inc crack).zip`** from its files, and rename
it **`pagemaker.zip`**. It holds the two diskettes of the program, each as a
DiskCopy image, and izmac opens it as it is.

### On a real Macintosh Plus

Unzip `pagemaker.zip`: it holds the two diskettes as DiskCopy 4.2 images.
PageMaker uses both drives, so write the first, *PageMaker Startup*, on a
real diskette for the internal drive, and put the second on a Floppy Emu or
another diskette. The page prints on a real ImageWriter or ImageWriter II.
[On a real Macintosh Plus](../real-hardware.md) has more.

## Start PageMaker

1. **Start izmac with the zip**:

   ```bash
   izmac pagemaker.zip
   ```

   izmac puts the two diskettes in the two drives:

   ```
   Unpacking pagemaker.zip, a zip archive
     - left out, not disk images: Disinfectant report.txt
     + PageMaker v1.2 (san inc crack) disk 1.dc42, a 409Kb diskette, in memory
     + PageMaker v1.2 (san inc crack) disk 2.dc42, a 409Kb diskette, in memory
   ```

   The first, *PageMaker Startup*, starts the machine with its System; the
   second, *PageMaker Program*, has the program, the *Quick Tour*, a finished
   newsletter to look at, and the text and pictures it is made of, in *QT
   text & graphics*.

   ![The two diskettes](images/pagemaker/diskettes.png)

2. **Double-click PageMaker, and choose *About PageMaker* from the Apple
   menu**, the one at the left of the menu bar. The box has the date of the
   version, the five who wrote it, and the head of Aldus Manutius. Click OK.

   ![About PageMaker](images/pagemaker/about.png)

3. **Choose *New* from the File menu.** PageMaker asks for the paper and the
   margins first: a page in PageMaker is a sheet of paper.

   ![The page setup](images/pagemaker/page-setup.png)

## Lay out the page

4. **Click OK.** The page is shown whole, with its margins in dots, and the
   toolbox beside it. **Choose *Column guides* from the Tools menu, type 2
   and press Return.** The guides split the page in two columns; they are
   only on the screen, and do not print.

   ![Two columns](images/pagemaker/columns.png)

5. **Choose *Place* from the File menu, or press Command-D**, which is the
   Windows key and D on a PC, or Alt and D on either. It lists what can be
   put on the page from the disk, here the three files of the Quick Tour.
   **Click *Story***, a text written in MacWrite.

   ![Place](images/pagemaker/place.png)

6. **Click *Place*.** The pointer becomes a small page of text: what is
   placed goes where the next click is. **Click at the top left of the first
   column.** The text pours into the column, as wide as it is, and stops at
   its end, marked at the bottom.

   ![The story in the first column](images/pagemaker/story.png)

7. **Place *Graphic* the same way, at the top of the second column.** It is a
   picture made in MacPaint.

   ![The picture in the second](images/pagemaker/graphic.png)

8. **Press Command-A**, for *Actual size* in the Page menu, to see the page
   as it will print. Command-F, *Fit in window*, goes back to the whole page.

   ![Actual size](images/pagemaker/actual-size.png)

   The story is the newsletter's own case for PageMaker: an issue cost it
   $960 to have typeset and pasted up, and $90 laid out by its designer in
   PageMaker.

## Print it

9. **Choose *Chooser* from the Apple menu.** It chooses the ImageWriter by
   itself, and says to look at the page setup again; click *Continue*. The
   ImageWriter is on the printer port; the LaserWriter under it is grey,
   since it needs AppleTalk, which is off.
   Close the Chooser with the box at the left of its title.

   ![The Chooser](images/pagemaker/chooser.png)

10. **Choose *Print* from the File menu, and click OK.** The page comes out
    beside izmac as an image, `izmac_page_001.png`, after about a minute,
    in the quality the dialog proposes, *Faster*.

    ![Print](images/pagemaker/print.png)

    ![The printed page](images/pagemaker/printed-page.png)

The diskettes are in memory, out of the zip, and anything saved on them goes
when izmac closes.

## What next

[Printing on the ImageWriter](printing.md) has more on the printer and its
qualities, and [Writing a letter in MacWrite](macwrite.md) is where texts
like the story were written.
