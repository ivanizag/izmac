package mfs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ivanizag/izmac/hfs"
)

const diskette = 400 * 1024

// readFile is a file as it reads back from the volume
type readFile struct {
	name     string
	fileType string
	data     []uint8
	resource []uint8
}

// readVolume reads the volume back as the File Manager would: the master
// directory block, the map, and each entry of the directory with its forks
// followed along the chain of the map
func readVolume(t *testing.T, image []uint8) (string, int, []readFile) {
	t.Helper()
	mdb := image[2*BlockSize:]
	if binary.BigEndian.Uint16(mdb) != signature {
		t.Fatalf("the signature is $%04x", binary.BigEndian.Uint16(mdb))
	}
	files := int(binary.BigEndian.Uint16(mdb[12:]))
	dirStart := int(binary.BigEndian.Uint16(mdb[14:]))
	dirBlocks := int(binary.BigEndian.Uint16(mdb[16:]))
	blockSize := int(binary.BigEndian.Uint32(mdb[20:]))
	allocStart := int(binary.BigEndian.Uint16(mdb[28:]))
	free := int(binary.BigEndian.Uint16(mdb[34:]))
	name := string(mdb[37 : 37+int(mdb[36])])

	entryOf := func(n int) int {
		at := 64 + (n-2)*3/2
		if n%2 == 0 {
			return int(mdb[at])<<4 | int(mdb[at+1])>>4
		}
		return int(mdb[at]&0x0f)<<8 | int(mdb[at+1])
	}
	fork := func(start int, length int) []uint8 {
		var out []uint8
		for n := start; n != 0 && n != lastOfFile; n = entryOf(n) {
			at := (allocStart * BlockSize) + (n-2)*blockSize
			out = append(out, image[at:at+blockSize]...)
			if len(out) > len(image) {
				t.Fatal("the chain of the map loops")
			}
		}
		return out[:length]
	}

	var found []readFile
	for block := 0; block < dirBlocks; block++ {
		at := (dirStart + block) * BlockSize
		end := at + BlockSize
		for at < end && image[at]&entryUsed != 0 {
			r := image[at:]
			nameLength := int(r[50])
			found = append(found, readFile{
				name:     string(r[51 : 51+nameLength]),
				fileType: string(r[2:6]),
				data: fork(int(binary.BigEndian.Uint16(r[22:])),
					int(binary.BigEndian.Uint32(r[24:]))),
				resource: fork(int(binary.BigEndian.Uint16(r[32:])),
					int(binary.BigEndian.Uint32(r[34:]))),
			})
			size := entryFixedSize + 1 + nameLength
			at += size + size%2
		}
	}
	if len(found) != files {
		t.Errorf("the volume says it has %v files and %v are in the directory", files, len(found))
	}
	return name, free, found
}

func someFiles() *hfs.Folder {
	root := &hfs.Folder{Modified: time.Date(1984, 1, 24, 10, 0, 0, 0, time.UTC)}
	root.Add(nil, &hfs.File{Name: "Read Me", Data: []uint8("Hello\r"), Type: [4]uint8{'T', 'E', 'X', 'T'}})
	root.Add([]string{"Inside"}, &hfs.File{
		Name:     "Program",
		Data:     bytes.Repeat([]uint8{1}, 3000),
		Resource: bytes.Repeat([]uint8{2}, 5000),
		Type:     [4]uint8{'A', 'P', 'P', 'L'},
	})
	root.Add([]string{"Other"}, &hfs.File{Name: "read me", Data: []uint8("Again\r")})
	return root
}

// What goes on the volume reads back: the files of the folders together, the
// forks along their chains, and a name taken twice made different
func TestAVolumeReadsBack(t *testing.T) {
	image, err := Build("Notes", someFiles(), diskette)
	if err != nil {
		t.Fatal(err)
	}
	if len(image) != diskette {
		t.Fatalf("the volume is %v bytes", len(image))
	}

	name, free, files := readVolume(t, image)
	if name != "Notes" {
		t.Errorf("the volume is named %q", name)
	}
	if len(files) != 3 {
		t.Fatalf("%v files read back, wanted 3", len(files))
	}

	byName := map[string]readFile{}
	for _, f := range files {
		byName[f.name] = f
	}
	if f := byName["Read Me"]; string(f.data) != "Hello\r" || f.fileType != "TEXT" {
		t.Errorf("Read Me reads back as %+v", f)
	}
	if f := byName["Program"]; len(f.data) != 3000 || f.data[2999] != 1 ||
		len(f.resource) != 5000 || f.resource[4999] != 2 {
		t.Errorf("the forks of Program do not read back")
	}
	if f, ok := byName["read me 2"]; !ok || string(f.data) != "Again\r" {
		t.Errorf("the second read me is not there under a name of its own: %v", byName)
	}

	// One block for each small file, three and five for the forks of the
	// program, of the 391 of a diskette
	if free != 391-1-1-3-5 {
		t.Errorf("%v blocks are free, wanted %v", free, 391-10)
	}
}

// More than fits is refused, and says how much it needed
func TestTooMuchForTheVolumeSaysHowMuch(t *testing.T) {
	root := &hfs.Folder{}
	root.Add(nil, &hfs.File{Name: "Big", Data: make([]uint8, 500*1024)})
	_, err := Build("Big", root, diskette)

	var noRoom *NoRoomError
	if !errors.As(err, &noRoom) || noRoom.Needed <= diskette {
		t.Errorf("500K on a 400K diskette gave %v", err)
	}
}

// A directory of a diskette has room for some files, not for any number
func TestTooManyFilesForTheDirectory(t *testing.T) {
	root := &hfs.Folder{}
	for i := 0; i < 200; i++ {
		root.Add(nil, &hfs.File{Name: strings.Repeat("x", 40) + string(rune('A'+i%26)) + string(rune('a'+i/26))})
	}
	if _, err := Build("Many", root, diskette); err == nil {
		t.Error("200 files of long names fit in the twelve blocks of the directory")
	}
}
