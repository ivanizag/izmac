# Programming in C on CP/M-68K

[Back to the activities](README.md)

C came from Bell Labs with Unix, and by the early eighties it was moving to
the microcomputers. Digital Research sold CP/M-68K with a C compiler, made
by the Alcyon Corporation, and with its own assembler and linker: CP/M-68K
itself was written in C with them. Alcyon C is the C of before the ANSI
standard, the language of the first edition of Kernighan and Ritchie's
book.

This page compiles the example of the software disk of CP/M-68K for the
Macintosh Plus, and then writes a program of its own in MicroEMACS,
compiles it and runs it.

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
with no diskette in the drive. [On a real Macintosh
Plus](../real-hardware.md) has more.

## The example

1. **Start izmac with the disk**:

   ```bash
   izmac cpm68kmac_software.hda
   ```

   The Macintosh starts CP/M from the disk, which lists its drives, C: to
   H:, and waits at `C>`.

2. **Type `E:` and Return**, to go to the languages, **then `TYPE
   HELLO.C`.** A program in C, which says hello and counts five squares.

   ![HELLO.C](images/alcyon-c/example.png)

3. **Type `TYPE C.SUB`.** Compiling a program takes five programs, one
   after another, and this file lists them, with `$1` for the name of the
   program to compile:

   - `CP68`, the preprocessor, which reads the `#include` and the other
     lines that start with `#`;
   - `C068` and `C168`, the compiler, in two passes, the second of which
     writes the program in the assembly language of the 68000;
   - `AS68`, the assembler, which makes it machine code;
   - `LO68`, the linker, which puts it together with `S.O`, the code that
     starts a program, and `CLIB`, the library of C, where `printf` is,
     into a program of CP/M, a `68K` file.

   Each step erases what the one before it left, with `ERA`.

   ![C.SUB](images/alcyon-c/submit.png)

4. **Type `SUBMIT C HELLO`.** SUBMIT types the lines of `C.SUB` at the
   prompt, one after another, with `HELLO` for `$1`, as if they were typed
   by hand. It takes under a minute. **Then type `HELLO`**, the program
   just made.

   ![HELLO compiled and run](images/alcyon-c/hello.png)

## A program of your own

5. **Type `D:ME FIB.C`.** ME, MicroEMACS, is on drive D:, with the editors;
   the `D:` in front runs it from there while staying on E:, where the
   file goes. MicroEMACS is a small editor in the manner of Emacs, by Dave
   Conroy. **Type the program**, which writes the Fibonacci numbers, each
   the sum of the two before it, four to a line, with Tab for the indents:

   ```c
   #include <stdio.h>

   main()
   {
   	long a, b, c;
   	int i;

   	a = 0;
   	b = 1;
   	for (i = 1; i <= 32; i++) {
   		printf("%2d %7ld   ", i, b);
   		if (i % 4 == 0)
   			printf("\n");
   		c = a + b;
   		a = b;
   		b = c;
   	}
   }
   ```

   `main()` with no type, and no `return`, was good C then. The numbers
   are `long`, of 32 bits, since they grow into the millions.

   ![MicroEMACS](images/alcyon-c/microemacs.png)

6. **Press Command-X and Command-S, to save it, and Command-X and
   Command-C, to leave.** These are Control-X Control-S and Control-X
   Control-C, Emacs's keys; the Command key stands in for Control here,
   and on izmac Command is the Windows key on a PC, or Alt on either.

7. **Type `SUBMIT C FIB`, and then `FIB`.**

   ![FIB compiled and run](images/alcyon-c/fib.png)

The program stays on E: of `cpm68kmac_software.hda`, as `FIB.C` and `FIB.68K`.

## What next

The same drive has more examples, among them `WUMPUS.C`, Hunt the Wumpus,
and `TTT.C`, tic-tac-toe, and its other user areas have other languages:
`USER 1` goes to CBASIC, `USER 2` to Pascal/MT+. On drive C:, user area
10 has the sources of the BIOS of this CP/M and a `MAKE.SUB`, which
rebuilds CP/M itself with the same compiler. [Writing a game in THINK
Pascal](think-pascal.md) is programming on the Macintosh side.
