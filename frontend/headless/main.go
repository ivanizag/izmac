package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"strings"

	"github.com/ivanizag/izmac"
)

func main() {
	err := run(os.Args[0], os.Args[1:])
	if izmac.IsHelpRequested(err) {
		os.Exit(0)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(name string, args []string) error {
	config := izmac.NewConfiguration()

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	config.AddFlags(fs)

	frames := fs.Uint64("frames", 60,
		"frames to run before reporting")
	pngFile := fs.String("png", "",
		"file to write the screen to as a PNG image")
	disasmFrom := fs.Uint64("disasm", 0,
		"address to disassemble before running, in hex")
	disasmCount := fs.Int("disasmcount", 16,
		"instructions to disassemble")
	watchFrom := fs.Uint64("watch", 0,
		"address of a RAM range to report the writes of, in hex")
	watchLen := fs.Uint64("watchlen", 4,
		"length of the range watched")
	dumpFrom := fs.Uint64("dump", 0,
		"address of memory to hex dump after the run, in hex")
	dumpLen := fs.Uint64("dumplen", 64,
		"length of the memory dumped")
	typed := fs.String("type", "",
		"text to type once the frames have run: \\r is Return, \\e is Clear (escape), "+
			"^x is Command-x")
	typeFrames := fs.Uint64("typeframes", 300,
		"frames to run after typing")
	disasmAfter := fs.Uint64("disasmafter", 0,
		"address to disassemble after the run, in hex")
	modemIn := fs.String("modemin", "",
		"file whose bytes arrive on the modem port, for a program that polls it")
	insert := fs.String("insert", "",
		"diskette image to put in the internal drive once the frames have "+
			"run, before typing: for a program that waits for a disk")
	stopOn := fs.String("stopon", "",
		"stop as soon as what the raw printer wrote contains this text; "+
			"fail if it never does")

	err := fs.Parse(args)
	if err != nil {
		return err
	}

	// What is left over are disk images, as izapple2 takes them. Note that
	// the flag package stops at the first of them, so the options have to
	// come first.
	err = config.AddFiles(fs.Args())
	if err != nil {
		return err
	}

	err = config.Validate()
	if err != nil {
		return err
	}

	m, err := izmac.NewMac(config)
	if err != nil {
		return err
	}

	for _, line := range m.Summary() {
		fmt.Println(line)
	}

	if *disasmFrom != 0 {
		fmt.Print(m.Disasm(uint32(*disasmFrom), *disasmCount))
		return nil
	}

	if *watchFrom != 0 {
		m.WatchWrites(uint32(*watchFrom), uint32(*watchFrom+*watchLen-1))
	}

	if *modemIn != "" {
		data, err := os.ReadFile(*modemIn)
		if err != nil {
			return err
		}
		m.SerialReceive(true, data)
	}

	/*
		With -stopon the frames are run a few at a time and the file the
		raw printer writes is looked at in between, so that a run that has
		said what it had to say ends there instead of running out the time
		it was given.
	*/
	stopped := false
	printerOut := config.PrinterFile
	if printerOut == "" {
		printerOut = "izmac_printer.bin" // what the raw printer defaults to
	}
	runFrames := func(n uint64) {
		if *stopOn == "" {
			m.RunFrames(n)
			return
		}
		for n > 0 && !stopped {
			step := min(n, 30)
			m.RunFrames(step)
			n -= step
			out, _ := os.ReadFile(printerOut)
			stopped = strings.Contains(string(out), *stopOn)
		}
	}

	runFrames(*frames)

	if *insert != "" && !stopped {
		if err := m.InsertDiskette(0, *insert); err != nil {
			return err
		}
	}

	if *typed != "" && !stopped {
		if err := typeText(m, *typed); err != nil {
			return err
		}
		runFrames(*typeFrames)
	}

	// What the machine wrote to a diskette whose motor is still turning
	// has not reached the file yet
	if err := m.FlushDiskettes(); err != nil {
		return err
	}

	fmt.Printf("Ran %v frames, %v cycles, stopped at $%06x\n",
		m.GetFrames(), m.GetCycles(), m.GetPC())

	// With the sadmac tracer on, the run stops as soon as the machine
	// settles on the loop the ROM ends in after a failure
	report, halted := m.GetSadMac()
	if halted {
		// A halt is not always a failure reported by the ROM: a poll of a
		// device that never answers looks the same from here. The screen
		// and the disassembly below tell them apart.
		fmt.Printf("The machine stopped making progress.\n")
		fmt.Printf("Read as a power on failure it would be: %v\n", report)
	}

	fmt.Printf("\n%v\n%v\n", m.DumpRegisters(), m.Disasm(m.GetPC(), 6))

	if *dumpFrom != 0 {
		fmt.Print(hexDump(m, uint32(*dumpFrom), uint32(*dumpLen)))
	}

	if *disasmAfter != 0 {
		fmt.Printf("\n%v", m.Disasm(uint32(*disasmAfter), *disasmCount))
	}

	if *pngFile != "" {
		err = writePng(*pngFile, m)
		if err != nil {
			return err
		}
		fmt.Printf("Screen written to %v\n", *pngFile)
	}

	if *stopOn != "" && !stopped {
		return fmt.Errorf("the printer never wrote %q", *stopOn)
	}
	return nil
}

// hexDump shows memory 16 bytes a line, with the printable characters
func hexDump(m *izmac.Mac, from uint32, length uint32) string {
	out := ""
	for line := from &^ 15; line < from+length; line += 16 {
		hex, text := "", ""
		for i := uint32(0); i < 16; i++ {
			b := m.Peek(line + i)
			hex += fmt.Sprintf("%02x ", b)
			if b >= 32 && b < 127 {
				text += string(rune(b))
			} else {
				text += "."
			}
		}
		out += fmt.Sprintf("$%06x  %v %v\n", line, hex, text)
	}
	return out
}

func writePng(filename string, m *izmac.Mac) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, m.GetImage())
}
