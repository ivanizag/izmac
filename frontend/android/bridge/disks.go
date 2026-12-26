package bridge

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/hfs"
	"github.com/ivanizag/izmac/mfs"
	"github.com/ivanizag/izmac/storage"
)

// Disk is what there is to say of a disk image
type Disk struct {
	// IsDiskette tells the ones for the drives from the ones for the bus
	IsDiskette bool

	// SizeKb is what fits in it, 400 or 800 for a diskette
	SizeKb int
}

// ReadDisk looks at a disk image, and fails with what is none
func ReadDisk(filename string) (*Disk, error) {
	kind, err := storage.Classify(filename)
	if err != nil {
		return nil, err
	}

	if kind == storage.KindFloppy {
		diskette, err := storage.NewFloppyDisk(filename, true)
		if err != nil {
			return nil, err
		}
		return &Disk{IsDiskette: true, SizeKb: 400 * diskette.Sides()}, nil
	}

	info, err := os.Stat(filename)
	if err != nil {
		return nil, err
	}
	return &Disk{SizeKb: int(info.Size() / 1024)}, nil
}

// DownloadDisk fetches one of the diskettes izmac starts with by itself, if it
// is not there yet
func DownloadDisk(filename string) error {
	return izmac.DownloadStartupDiskette(filename)
}

/*
ImportDisks puts the disk images a file holds in a folder, each as a plain
image the machine can write to, and returns their names there, one to a line.
The file is anything izmac takes: a disk image, an archive of them, or loose
files, which go on a new volume.
*/
func ImportDisks(filename string, folder string) (string, error) {
	paths, err := izmac.Unpack(filename, folder, os.Stdout)

	names := make([]string, len(paths))
	for i, path := range paths {
		names[i] = filepath.Base(path)
	}
	return strings.Join(names, "\n"), err
}

// disketteKb is the most a diskette holds, and disketteFlatKb the size of the
// ones with the first file system, that every model reads
const (
	disketteKb     = 800
	disketteFlatKb = 400
)

/*
CreateDisk makes an empty disk with a name, ready to use with no need to
initialize it, and returns the name of its file. A size of 400 or 800 is a
diskette and anything bigger a hard disk.
*/
func CreateDisk(folder string, name string, sizeKb int) (string, error) {
	root := &hfs.Folder{Modified: time.Now()}
	size := int64(sizeKb) * 1024

	build, extension := hfs.Build, ".img"
	if sizeKb <= disketteKb {
		extension = ".dsk"
	}
	if sizeKb == disketteFlatKb {
		build = mfs.Build
	}
	image, err := build(name, root, size)
	if err != nil {
		return "", err
	}

	file, err := createNew(folder, name, extension)
	if err != nil {
		return "", err
	}
	_, err = file.Write(image)
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return filepath.Base(file.Name()), nil
}

// RenameDisk gives a disk image another name, with the extension it had, and
// returns the one it got: a number is added if there is one like it
func RenameDisk(filename string, name string) (string, error) {
	extension := filepath.Ext(filename)
	if fileNameFor(name)+extension == filepath.Base(filename) {
		return filepath.Base(filename), nil
	}
	file, err := createNew(filepath.Dir(filename), name, extension)
	if err != nil {
		return "", err
	}
	file.Close()
	if err := os.Rename(filename, file.Name()); err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return filepath.Base(file.Name()), nil
}

// fileNameFor is a name for a file out of what somebody has typed
func fileNameFor(name string) string {
	const longest = 80
	clean := strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, strings.TrimSpace(name))
	if runes := []rune(clean); len(runes) > longest {
		clean = string(runes[:longest])
	}
	if clean = strings.TrimLeft(clean, "."); clean == "" {
		return "Untitled"
	}
	return clean
}

// createNew creates a file that was not there
func createNew(folder string, name string, extension string) (*os.File, error) {
	name = fileNameFor(name)
	for i := 1; i < 1000; i++ {
		numbered := name
		if i > 1 {
			numbered = fmt.Sprintf("%v %v", name, i)
		}
		file, err := os.OpenFile(filepath.Join(folder, numbered+extension),
			os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if !errors.Is(err, fs.ErrExist) {
			return file, err
		}
	}
	return nil, fmt.Errorf("there are too many disks named %v", name)
}
