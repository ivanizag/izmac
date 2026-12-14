# Writing in WordStar

[Back to the activities](README.md)

**WordStar**, from MicroPro, was the word processor of CP/M, and one of the best
selling programs of the early eighties. It showed the text on the screen
roughly as it would print, wrapped the lines as they were typed, and did
everything from the keyboard: every command is a Control key, most of them
on the left of it, where a typist's fingers already were. Its keys outlived
it, in other editors that copied them.

This page writes and prints a letter with WordStar 3.0 on CP/M-68K for the
Macintosh Plus. WordStar was written for the 8080, not the 68000, and runs
under COM, an emulator of the 8080 for CP/M-68K.

## What you need

**`cpm68kmac_software.hda`**, the software disk of
[cpm68kmac](https://github.com/ivanizag/cpm68kmac), CP/M-68K for the
Macintosh Plus: open [its v1.2
release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) and
download `cpm68kmac_software.hda` from its assets. It is a hard disk with six CP/M
drives of software, and CP/M starts from it. [CP/M-68K on the Macintosh
Plus](cpm.md) has more on CP/M itself.

### On a real Macintosh Plus

`cpm68kmac_software.hda` goes on a BlueSCSI, renamed `HD60_512.hda`, and starts CP/M
with no diskette in the drive. The letter prints on a real ImageWriter or
ImageWriter II on the printer port. [On a real Macintosh
Plus](../real-hardware.md) has more.

## Start WordStar

1. **Start izmac with the disk**:

   ```bash
   izmac cpm68kmac_software.hda
   ```

   There is no diskette, so the Macintosh starts from the hard disk, which
   starts CP/M. In about twenty seconds it lists the drives it found on the
   disk, C: to H:, each a part of the disk with a name of its own, and waits
   at `C>`.

   ![The drives](images/wordstar/drives.png)

2. **Type `G:` and Return**, to go to the applications, **then `WS`.**
   WordStar says which version it is and how it was installed: for a Heath
   terminal, whose codes this CP/M's screen understands, and for a plain
   printer on CP/M's list device.

   ![WordStar started](images/wordstar/started.png)

   Then comes its menu for when no file is open. Each command is a letter.

## Write a letter

3. **Type `D`**, to open a document, **then the name `LETTER.TXT` and
   Return.** It is a new file. WordStar fills the top of the screen with
   its main menu, the Control keys of the editor, and a ruler with the
   margins; wait for it before typing.

4. **Type the letter.** At the end of a line there is no need for Return:
   WordStar takes the word that does not fit to the next line, and spreads
   the words of the full line to the right margin, as printed books are.
   Return ends a paragraph, and the `<` at the right edge marks where one
   was pressed. Here typed a word at a time:

   ![Typing in WordStar](images/wordstar/typing.gif)

   The line at the top says where the cursor is: the page, the line and
   the column.

5. **Press Command-K, then D**, to save the file and close it. On CP/M it
   is Control-K, and the Command key stands in for Control here: Command is
   the Windows key on a PC, or Alt on either. ^K is the menu of the
   commands for blocks and files, and D is *done*. Back at the menu with no
   file, *LETTER.TXT* is in the list of the files of the drive at the
   bottom.

   ![Saved](images/wordstar/saved.png)

## Print it

6. **Type `P`**, to print a file, **type `LETTER.TXT` and press Return.**
   WordStar asks a question after another, and a Return takes the answer
   it proposes for each. **Press Return to each of them**, until it asks to
   have the printer ready.

   ![Print](images/wordstar/print.png)

7. **Press Return.** CP/M sends the letter to the printer port, where izmac
   has its ImageWriter, and the page comes out beside izmac as an image,
   `izmac_page_001.png`, in the printer's own letters, with the page number
   WordStar puts at the foot of every page.

   ![The printed letter](images/wordstar/printed-page.png)

**Type `X` to leave WordStar**, back to `G>`. The letter stays on
`cpm68kmac_software.hda`.

## What next

[Programming in C on CP/M-68K](alcyon-c.md) uses the same disk, and the
editors on D: include TE, a small editor with WordStar's keys.
