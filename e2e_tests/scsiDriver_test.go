package e2e_tests

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ivanizag/izmac/hfs"
)

/*
The SCSI driver of izmac, storage/scsidriver, at work in front of bare volumes.
Every other test on the System 6 disk goes through it too: these are for what
they do not reach.
*/

// The blocks before the volume on a disk Apple's formatter has been through
const partitionedVolumeStart = 96 * 512

// bareSystemSeven is the System 7 disk without its maps and its SCSI driver
func bareSystemSeven(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(testSystemSevenDisk)
	must(t, err)
	return writeFile(t, "bare7.img", data[partitionedVolumeStart:])
}

func writeFile(t *testing.T, name string, data []uint8) string {
	t.Helper()
	filename := filepath.Join(t.TempDir(), name)
	must(t, os.WriteFile(filename, data, 0o600))
	return filename
}

func TestSystemSevenStartsFromABareVolume(t *testing.T) {
	t.Parallel()
	config := testConfig(t)
	config.DiskFiles = []string{bareSystemSeven(t)}
	config.RamSizeKb = 4096
	m := buildTestMac(t, config)

	waitForApplication(t, m, "Finder", 120)
	if volume := startupVolume(m); volume != "System 7 HD" {
		t.Errorf("the machine started from %q, wanted the bare volume", volume)
	}
	m.RunFrames(1200)
	shutDownFromTheFinder(t, m, 215, 240, 139)
	waitForSwitchOff(t, m)
}

// The SCSI driver of another disk can still be borrowed
func TestTheMachineStartsWithABorrowedScsiDriver(t *testing.T) {
	t.Parallel()
	config := testConfig(t)
	config.ScsiDriverFile = testScsiDriver
	config.DiskFiles = []string{testImage(t, testSystemSixDisk)}
	m := buildTestMac(t, config)

	waitForApplication(t, m, "Finder", 60)
	if volume := startupVolume(m); volume != "System 6 HD" {
		t.Errorf("the machine started from %q, wanted the bare volume", volume)
	}
}

// Each bare volume has its own copy of the driver, and the ones the machine did
// not start from are mounted once the Finder runs. One of them is locked.
func TestSeveralBareVolumesMount(t *testing.T) {
	t.Parallel()
	locked := testImage(t, testSystemSixDisk)
	must(t, os.Chmod(locked, 0o400))
	before, err := os.ReadFile(locked)
	must(t, err)

	config := testConfig(t)
	config.DiskFiles = []string{
		testImage(t, testSystemSixDisk), locked,
		bareSystemSeven(t), testImage(t, testSystemSevenDisk),
	}
	config.RamSizeKb = 4096
	m := buildTestMac(t, config)

	waitForApplication(t, m, "Finder", 120)
	m.RunFrames(900)
	if volumes := mountedVolumes(m); len(volumes) != 4 {
		t.Errorf("the machine has %q mounted, wanted the four disks", volumes)
	}
	if after, _ := os.ReadFile(locked); !bytes.Equal(before, after) {
		t.Error("the locked volume was written to")
	}
}

/*
A volume with no System on it goes last on the bus, which is where the ROM
looks first. It has to be passed over for the one that starts the machine, then
mounted, and then hold up to a file being duplicated and to being erased. The
file is longer than what the driver moves in one command, and than the memory
the Finder has to copy it with.
*/
func TestABareVolumeOfFilesIsReadAndWritten(t *testing.T) {
	t.Parallel()
	const (
		iconH, iconV = 472, 110

		// The master directory block, and the count of files in it
		masterDirectoryBlock = 1024
		drFilCnt             = 84
	)

	big := make([]uint8, 3<<20)
	x := uint32(1)
	for i := range big {
		x = x*1664525 + 1013904223
		big[i] = uint8(x >> 24)
	}
	root := &hfs.Folder{Modified: time.Now()}
	root.Add(nil, &hfs.File{
		Name: "Big", Data: big, Modified: time.Now(),
		Type: [4]uint8{'T', 'E', 'X', 'T'}, Creator: [4]uint8{'t', 't', 'x', 't'},
	})
	volume, err := hfs.Build("Data", root, 12<<20)
	must(t, err)
	filename := writeFile(t, "data.img", volume)
	image := func() []uint8 {
		data, err := os.ReadFile(filename)
		must(t, err)
		return data
	}

	config := testConfig(t)
	config.DiskFiles = []string{testImage(t, testSystemSixDisk), filename}
	m := buildTestMac(t, config)
	waitForApplication(t, m, "Finder", 60)
	if volume := startupVolume(m); volume != "System 6 HD" {
		t.Fatalf("the machine started from %q, wanted the one with a System", volume)
	}
	m.RunFrames(900)
	if volumes := mountedVolumes(m); len(volumes) != 2 {
		t.Fatalf("the machine has %q mounted, wanted both disks", volumes)
	}

	// Its window, everything in it, and Duplicate
	doubleClickAt(t, m, iconH, iconV)
	m.RunFrames(300)
	pressCommand(m, "A")
	m.RunFrames(60)
	pressCommand(m, "D")
	m.RunFrames(2400)
	if copies := bytes.Count(image(), big); copies != 2 {
		t.Fatalf("the file is %v times on the disk after being duplicated, wanted 2", copies)
	}

	// Erase Disk, the third item of Special, and Initialize
	pressCommand(m, "W")
	m.RunFrames(120)
	moveMouseTo(t, m, iconH, iconV)
	clickMouse(m)
	m.RunFrames(60)
	dragTo(t, m, 185, 10, 200, 59)
	m.RunFrames(200)
	moveMouseTo(t, m, 345, 160)
	clickMouse(m)
	m.RunFrames(1800)
	if volumes := mountedVolumes(m); len(volumes) != 2 {
		t.Errorf("the machine has %q mounted after erasing one, wanted both disks", volumes)
	}
	// The Finder makes itself a Desktop file, and that is all there is
	files := binary.BigEndian.Uint32(image()[masterDirectoryBlock+drFilCnt:])
	if files > 1 {
		t.Errorf("the disk has %v files after being erased", files)
	}
}
