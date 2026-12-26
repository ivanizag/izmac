package e2e_tests

import (
	"bytes"
	"os"
	"slices"
	"testing"

	"github.com/ivanizag/izmac"
)

/*
A machine saved while it is in use is the same one when it is loaded in
another, with its disks as they were, and goes on: it does the same as the
first with the same input, and shuts down with its disk in order.
*/
func TestAMachineGoesOnFromItsState(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		setUp   func(t *testing.T, config *izmac.Configuration)
		started uint64
	}{
		{"system 6 on a hard disk", func(t *testing.T, config *izmac.Configuration) {
			config.DiskFiles = []string{testImage(t, testSystemSixDisk)}
			config.Diskettes = []string{testImage(t, testMacWriteDiskette)}
		}, 1500},
		{"system 7", func(t *testing.T, config *izmac.Configuration) {
			config.DiskFiles = []string{testImage(t, testSystemSevenDisk)}
			config.RamSizeKb = 4096
		}, 3000},
		{"macpaint from a diskette", func(t *testing.T, config *izmac.Configuration) {
			config.Diskettes = []string{testImage(t, testPaintDiskette)}
		}, 1500},
		{"macintosh 128K", func(t *testing.T, config *izmac.Configuration) {
			config.Model = izmac.Model128K
			config.RomFile = testSmallRom
			config.Diskettes = []string{testImage(t, testWritePaintDiskette)}
		}, 1500},
		// In the middle of starting up, with the disks being read
		{"system 6 starting", func(t *testing.T, config *izmac.Configuration) {
			config.DiskFiles = []string{testImage(t, testSystemSixDisk)}
		}, 620},
		{"macpaint starting", func(t *testing.T, config *izmac.Configuration) {
			config.Diskettes = []string{testImage(t, testPaintDiskette)}
		}, 620},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			config := testConfig(t)
			test.setUp(t, config)
			a := buildTestMac(t, config)
			a.RunFrames(test.started)
			var state bytes.Buffer
			if err := a.SaveState(&state); err != nil {
				t.Fatal(err)
			}

			// The second has copies of the disks as they are, for the two to
			// go on side by side. They keep the time they were written at,
			// by which the state knows them.
			disks := slices.Concat(config.DiskFiles, config.Diskettes)
			aside := map[string][]uint8{}
			for _, name := range disks {
				content, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				aside[name] = content
			}
			use := func(m *izmac.Mac) *bytes.Buffer {
				m.MoveMouse(40, 30)
				m.RunFrames(60)
				m.SetMouseButton(true)
				m.RunFrames(8)
				m.SetMouseButton(false)
				m.RunFrames(900)
				var after bytes.Buffer
				after.Write(m.Screenshot().Pix)
				for i := range uint32(1024 * 1024) {
					after.WriteByte(m.Peek(i))
				}
				return &after
			}
			times := map[string]os.FileInfo{}
			for _, name := range disks {
				times[name], _ = os.Stat(name)
			}
			wanted := use(a)
			a.Close()
			for _, name := range disks {
				if err := os.WriteFile(name, aside[name], 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chtimes(name, times[name].ModTime(), times[name].ModTime()); err != nil {
					t.Fatal(err)
				}
			}

			b := buildTestMac(t, config)
			if _, err := b.LoadState(&state); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(use(b).Bytes(), wanted.Bytes()) {
				t.Error("it does not go on as the one that was saved")
			}
		})
	}
}
