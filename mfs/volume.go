// Package mfs builds volumes of the Macintosh File System, the flat one of the
// first diskettes and of the 64K ROM, out of files, knowing nothing of the
// emulator they are made for.
package mfs

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"github.com/ivanizag/izmac/hfs"
)

/*
A new MFS volume, laid out as Inside Macintosh II-119 describes it and as the
Finder lays out a 400K diskette it has just initialized:

	block 0-1     boot blocks, zeros: the volume does not start a machine
	block 2-3     the master directory block, and right after it the block
	              map, twelve bits for each allocation block
	block 4-15    the file directory, its entries never across two blocks
	block 16-     the allocation blocks, of 1024 bytes on a diskette

There are no folders. The folders the Finder shows on such a disk are its own,
kept in its Desktop file, which it makes when it first sees the disk, so the
files of the folders of the host come out together in the window of the disk.
A file's forks are each in a run of blocks, chained in the map as the File
Manager chains them.
*/

const (
	// BlockSize is the size of a logical block
	BlockSize = 512

	signature = 0xd2d7

	directoryStart  = 4
	directoryBlocks = 12
	allocationStart = 16

	allocationBlockSize = 1024
	clumpSize           = 8 * allocationBlockSize

	// The map numbers the allocation blocks from two, and a one marks the
	// last of a file
	firstAllocationBlock = 2
	lastOfFile           = 1

	// entryUsed is the bit of flFlags every entry in use has set
	entryUsed = 0x80

	// entryFixedSize is an entry without its name
	entryFixedSize = 50

	// maxNameLength is the longest name the Finder lets a file have, which
	// is shorter than the directory takes
	maxNameLength       = 63
	maxVolumeNameLength = 27

	// hasBeenInited and isOnDesk are Finder flags, cleared as the HFS
	// volumes clear them, so that the Finder places each file
	hasBeenInited = 0x0100
	isOnDesk      = 0x0001
)

// NoRoomError says the files do not fit on the volume asked for
type NoRoomError struct {
	Needed int64
	Size   int64
}

func (e *NoRoomError) Error() string {
	return fmt.Sprintf("the files take %vK and the volume has %vK", e.Needed/1024, e.Size/1024)
}

// entry is a file as it goes in the directory
type entry struct {
	file *hfs.File
	name []uint8

	number        uint32
	dataStart     uint16
	resourceStart uint16
}

/*
Build lays out a volume of the given size with the files of a folder and of
the folders inside it, and returns its image
*/
func Build(volumeName string, root *hfs.Folder, size int64) ([]uint8, error) {
	blocks := size / BlockSize
	// The last two blocks are left out of the allocation blocks, as the
	// Finder leaves them: 391 on a 400K diskette
	allocationBlocks := int((blocks - allocationStart - 2) * BlockSize / allocationBlockSize)
	if allocationBlocks <= 0 || size%BlockSize != 0 {
		return nil, fmt.Errorf("a volume of %v bytes is no size for MFS", size)
	}

	var files []*hfs.File
	flatten(root, &files)

	// The directory first: every entry has to fit in its blocks
	entries := make([]*entry, 0, len(files))
	var taken [][]uint8
	for i, f := range files {
		name := unique(hfs.MacName(f.Name, maxNameLength), &taken)
		entries = append(entries, &entry{file: f, name: name, number: uint32(i + 1)})
	}
	directory, err := directoryImage(entries)
	if err != nil {
		return nil, err
	}

	// Then the forks, one after the other
	needed := 0
	for _, e := range entries {
		needed += blocksFor(len(e.file.Data)) + blocksFor(len(e.file.Resource))
	}
	if needed > allocationBlocks {
		return nil, &NoRoomError{
			Needed: int64(allocationStart*BlockSize + needed*allocationBlockSize),
			Size:   size,
		}
	}

	image := make([]uint8, size)
	chain := make([]uint16, allocationBlocks)
	next := 0
	place := func(fork []uint8) uint16 {
		count := blocksFor(len(fork))
		if count == 0 {
			return 0
		}
		start := next
		for i := 0; i < count; i++ {
			chain[start+i] = uint16(start + i + 1 + firstAllocationBlock)
		}
		chain[start+count-1] = lastOfFile
		copy(image[allocationStart*BlockSize+start*allocationBlockSize:], fork)
		next += count
		return uint16(start + firstAllocationBlock)
	}
	for _, e := range entries {
		e.dataStart = place(e.file.Data)
		e.resourceStart = place(e.file.Resource)
	}

	// The directory again, now that the forks have their blocks
	directory, _ = directoryImage(entries)
	copy(image[directoryStart*BlockSize:], directory)

	mdb := masterDirectoryBlock(volumeName, root.Modified, len(entries), allocationBlocks,
		allocationBlocks-next, uint32(len(entries)+1), chain)
	copy(image[2*BlockSize:], mdb)

	return image, nil
}

// flatten gathers the files of a folder and of the folders inside it
func flatten(folder *hfs.Folder, files *[]*hfs.File) {
	*files = append(*files, folder.Files...)
	for _, f := range folder.Folders {
		flatten(f, files)
	}
}

// blocksFor is how many allocation blocks a fork takes
func blocksFor(length int) int {
	return (length + allocationBlockSize - 1) / allocationBlockSize
}

/*
unique makes a name different from the ones already taken, which the File
Manager compares without minding the case: a file of the same name in another
folder of the host is the same name here, where there are no folders
*/
func unique(name []uint8, taken *[][]uint8) []uint8 {
	candidate := name
	for n := 2; isTaken(candidate, *taken); n++ {
		suffix := []uint8(fmt.Sprintf(" %v", n))
		base := name
		if len(base)+len(suffix) > maxNameLength {
			base = base[:maxNameLength-len(suffix)]
		}
		candidate = append(append([]uint8{}, base...), suffix...)
	}
	*taken = append(*taken, candidate)
	return candidate
}

func isTaken(name []uint8, taken [][]uint8) bool {
	for _, t := range taken {
		if bytes.EqualFold(t, name) {
			return true
		}
	}
	return false
}

// directoryImage writes the entries into the blocks of the directory, none of
// them across the end of a block
func directoryImage(entries []*entry) ([]uint8, error) {
	out := make([]uint8, directoryBlocks*BlockSize)
	block, at := 0, 0
	for _, e := range entries {
		record := e.record()
		if at+len(record) > BlockSize {
			block++
			at = 0
		}
		if block >= directoryBlocks {
			return nil, fmt.Errorf("%v files are more than the directory of a diskette holds",
				len(entries))
		}
		copy(out[block*BlockSize+at:], record)
		at += len(record)
	}
	return out, nil
}

// record is the directory entry of a file
func (e *entry) record() []uint8 {
	size := entryFixedSize + 1 + len(e.name)
	size += size % 2
	r := make([]uint8, size)
	f := e.file

	r[0] = entryUsed
	r[1] = 0
	copy(r[2:], f.Type[:])
	copy(r[6:], f.Creator[:])
	binary.BigEndian.PutUint16(r[10:], f.Flags&^(hasBeenInited|isOnDesk))
	// The location and the folder of the Finder stay zero: in the window
	// of the disk, wherever the Finder puts it

	binary.BigEndian.PutUint32(r[18:], e.number)
	binary.BigEndian.PutUint16(r[22:], e.dataStart)
	binary.BigEndian.PutUint32(r[24:], uint32(len(f.Data)))
	binary.BigEndian.PutUint32(r[28:], uint32(blocksFor(len(f.Data))*allocationBlockSize))
	binary.BigEndian.PutUint16(r[32:], e.resourceStart)
	binary.BigEndian.PutUint32(r[34:], uint32(len(f.Resource)))
	binary.BigEndian.PutUint32(r[38:], uint32(blocksFor(len(f.Resource))*allocationBlockSize))
	binary.BigEndian.PutUint32(r[42:], hfs.MacTime(f.Modified))
	binary.BigEndian.PutUint32(r[46:], hfs.MacTime(f.Modified))
	r[50] = uint8(len(e.name))
	copy(r[51:], e.name)
	return r
}

// masterDirectoryBlock is the volume information followed by the block map
func masterDirectoryBlock(volumeName string, modified time.Time, files int,
	allocationBlocks int, free int, nextFile uint32, chain []uint16) []uint8 {
	out := make([]uint8, 2*BlockSize)
	created := hfs.MacTime(modified)

	binary.BigEndian.PutUint16(out[0:], signature)
	binary.BigEndian.PutUint32(out[2:], created)
	binary.BigEndian.PutUint32(out[6:], created)
	binary.BigEndian.PutUint16(out[10:], 0)
	binary.BigEndian.PutUint16(out[12:], uint16(files))
	binary.BigEndian.PutUint16(out[14:], directoryStart)
	binary.BigEndian.PutUint16(out[16:], directoryBlocks)
	binary.BigEndian.PutUint16(out[18:], uint16(allocationBlocks))
	binary.BigEndian.PutUint32(out[20:], allocationBlockSize)
	binary.BigEndian.PutUint32(out[24:], clumpSize)
	binary.BigEndian.PutUint16(out[28:], allocationStart)
	binary.BigEndian.PutUint32(out[30:], nextFile)
	binary.BigEndian.PutUint16(out[34:], uint16(free))

	name := hfs.MacName(volumeName, maxVolumeNameLength)
	if len(strings.TrimSpace(string(name))) == 0 {
		name = []uint8("Untitled")
	}
	out[36] = uint8(len(name))
	copy(out[37:], name)

	// Twelve bits for each block, two blocks to every three bytes
	const mapStart = 64
	for i, value := range chain {
		at := mapStart + i*3/2
		if i%2 == 0 {
			out[at] = uint8(value >> 4)
			out[at+1] = out[at+1]&0x0f | uint8(value<<4)
		} else {
			out[at] = out[at]&0xf0 | uint8(value>>8)
			out[at+1] = uint8(value)
		}
	}
	return out
}
