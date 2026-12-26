package storage

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// attachVolume dresses a bare volume of the given size, the way the bus gets
// one
func attachVolume(t *testing.T, blocks int) (BlockDisk, string) {
	t.Helper()

	scsiDriver, err := ReadScsiDriver(writeDonor(t))
	if err != nil {
		t.Fatal(err)
	}

	filename := writeVolume(t, blocks)
	disk, err := NewBlockDisk(filename, scsiDriver, false)
	if err != nil {
		t.Fatal(err)
	}
	return disk, filename
}

/*
The machine has to see a disk the ROM can boot: a driver descriptor map where
it looks for one, sending it to a SCSI driver that is really there.
*/
func TestABareVolumeComesUpLookingPartitioned(t *testing.T) {
	disk, _ := attachVolume(t, 40)

	block0, err := disk.Read(0)
	if err != nil {
		t.Fatal(err)
	}
	if binary.BigEndian.Uint16(block0) != driverDescriptorSignature {
		t.Fatalf("block 0 of a dressed volume is %x, not a driver descriptor map",
			binary.BigEndian.Uint16(block0))
	}

	// The descriptor has to name a SCSI driver of the type the Plus ROM loads
	if got := binary.BigEndian.Uint16(block0[24:]); got != macintoshDriverType {
		t.Errorf("the descriptor is of type %v, which no Macintosh loads", got)
	}

	// And what it points at has to be the SCSI driver
	at := binary.BigEndian.Uint32(block0[18:])
	scsiDriverBlock, err := disk.Read(at)
	if err != nil {
		t.Fatal(err)
	}
	if scsiDriverBlock[1] != 1 {
		t.Errorf("block %v is not the SCSI driver, it starts %v", at, scsiDriverBlock[:4])
	}
}

/*
The map the machine reads has to describe the volume that is really behind
it, or the SCSI driver goes looking in the wrong place.
*/
func TestTheMadeUpMapDescribesTheVolume(t *testing.T) {
	const blocks = 40
	disk, _ := attachVolume(t, blocks)

	// The volume entry is the third of the three built
	entry, err := disk.Read(partitionMapStart + 2)
	if err != nil {
		t.Fatal(err)
	}

	if binary.BigEndian.Uint16(entry) != partitionSignature {
		t.Fatal("the third map entry is not one")
	}
	if got := binary.BigEndian.Uint32(entry[8:]); got != volumeStart {
		t.Errorf("the volume entry starts at %v, the volume is at %v", got, volumeStart)
	}
	if got := binary.BigEndian.Uint32(entry[12:]); got != blocks {
		t.Errorf("the volume entry is %v blocks, the volume is %v", got, blocks)
	}
	if kind := strings.TrimRight(string(entry[48:80]), "\x00"); kind != "Apple_HFS" {
		t.Errorf("the volume entry is of type %q", kind)
	}
}

/*
The SCSI driver's entry says more about it than this package knows how to
write, so it is carried over whole from wherever the SCSI driver came from.
Building it from the documented fields alone leaves the SCSI driver loading
and then going quiet, which is a long way to find a missing word.
*/
func TestTheScsiDriverEntryIsCarriedOverWhole(t *testing.T) {
	disk, _ := attachVolume(t, 40)

	// The SCSI driver entry is the second of the three
	entry, err := disk.Read(partitionMapStart + 1)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(entry[136:136+len(scsiDriverMagic)], scsiDriverMagic) {
		t.Errorf("the SCSI driver entry lost what was past the fields built here: %v",
			entry[136:136+len(scsiDriverMagic)])
	}
	if got := strings.TrimRight(string(entry[120:136]), "\x00"); got != "68000" {
		t.Errorf("the SCSI driver entry names the processor %q", got)
	}
	// Where it sits is still this package's to say
	if got := binary.BigEndian.Uint32(entry[8:]); got != scsiDriverStart {
		t.Errorf("the SCSI driver entry covers block %v, the driver is at %v",
			got, scsiDriverStart)
	}
}

/*
The volume itself has to come back from where the partition map says it is,
and unchanged. Everything the machine reads of the disk beyond the made up
blocks is the file, 96 blocks earlier.
*/
func TestTheVolumeIsReadThroughTheOffset(t *testing.T) {
	const blocks = 40
	disk, filename := attachVolume(t, blocks)

	file, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if disk.Blocks() != volumeStart+blocks {
		t.Errorf("the disk is %v blocks, wanted the volume's %v plus the %v in front",
			disk.Blocks(), blocks, volumeStart)
	}

	for _, block := range []uint32{0, 2, 17, blocks - 1} {
		got, err := disk.Read(volumeStart + block)
		if err != nil {
			t.Fatal(err)
		}
		want := file[block*BlockSize : (block+1)*BlockSize]
		if !bytes.Equal(got, want) {
			t.Errorf("block %v of the volume came back wrong through the offset", block)
		}
	}
}

// A read off the end is an error rather than a made up block
func TestReadingPastTheEndOfADressedVolumeFails(t *testing.T) {
	disk, _ := attachVolume(t, 40)

	if _, err := disk.Read(volumeStart + 40); err == nil {
		t.Error("a block past the end of the volume was read")
	}
}

/*
A write lands in the file at the offset the machine never sees, which is what
makes the disk usable rather than just bootable.
*/
func TestAWriteReachesTheVolume(t *testing.T) {
	const blocks = 40
	disk, filename := attachVolume(t, blocks)

	data := make([]uint8, BlockSize)
	for i := range data {
		data[i] = 0xa5
	}
	if err := disk.Write(volumeStart+9, data); err != nil {
		t.Fatal(err)
	}

	file, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file[9*BlockSize:10*BlockSize], data) {
		t.Error("a write to the disk did not reach block 9 of the volume")
	}
	if len(file) != blocks*BlockSize {
		t.Errorf("the file grew to %v blocks", len(file)/BlockSize)
	}
}

/*
The made up blocks are not the file's, so a write to them has to stay in
memory. Letting one through would put a partition map on the front of a
volume that has no room for one and overwrite the boot blocks.
*/
func TestAWriteToTheMadeUpBlocksStaysInMemory(t *testing.T) {
	disk, filename := attachVolume(t, 40)

	before, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	data := make([]uint8, BlockSize)
	for i := range data {
		data[i] = 0x5a
	}
	if err := disk.Write(1, data); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("a write to the partition map reached the file")
	}

	// It is remembered, though, rather than dropped
	got, err := disk.Read(1)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Error("a write to the partition map was not remembered")
	}
}

// A partitioned disk needs none of this and goes on the bus untouched
func TestAPartitionedDiskIsNotDressed(t *testing.T) {
	donor := writeDonor(t)

	disk, err := NewBlockDisk(donor, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if disk.Blocks() != scsiDriverStart+donorScsiDriverBlocks {
		t.Errorf("a partitioned disk came up %v blocks, it was not left alone",
			disk.Blocks())
	}
}

// With no SCSI driver given the volume gets the one izmac carries, described in
// the maps the way the ROM and the formatters look for it
func TestABareVolumeGetsTheScsiDriverOfIzmac(t *testing.T) {
	disk, err := NewBlockDisk(writeVolume(t, 40), nil, false)
	if err != nil {
		t.Fatal(err)
	}

	scsiDriver, err := readScsiDriverAt(bytes.NewReader(readAll(t, disk)), "the disk")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(scsiDriver.code, ownScsiDriver) {
		t.Error("the SCSI driver on the disk is not the one of izmac")
	}
	if scsiDriver.Processor != "68000" {
		t.Errorf("the SCSI driver is for %q", scsiDriver.Processor)
	}
}

func readAll(t *testing.T, disk BlockDisk) []uint8 {
	t.Helper()
	var data []uint8
	for i := uint32(0); i < disk.Blocks(); i++ {
		block, err := disk.Read(i)
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, block...)
	}
	return data
}

// The driver embedded has to be the one the source makes. The assembler is not
// something every machine has, so without it there is nothing to compare.
func TestTheScsiDriverIsTheOneOfItsSource(t *testing.T) {
	if _, err := exec.LookPath("m68k-linux-gnu-as"); err != nil {
		t.Skip("there is no assembler for the 68000 here")
	}

	built := filepath.Join(t.TempDir(), "driver.bin")
	if out, err := exec.Command("scsidriver/build.sh", built).CombinedOutput(); err != nil {
		t.Fatalf("the SCSI driver does not build: %v\n%s", err, out)
	}
	data, err := os.ReadFile(built)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, ownScsiDriver) {
		t.Error("scsidriver.bin is not what scsidriver.s makes, run scsidriver/build.sh")
	}
}
