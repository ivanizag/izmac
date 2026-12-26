package bridge

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// What the catalogue says of each thing is what its files, which are the test
// images, turn out to be
func TestTheCatalogueIsWhatItSays(t *testing.T) {
	images, err := filepath.Abs("../../../test_images")
	if err != nil {
		t.Fatal(err)
	}
	setUp(t)
	names := map[string]bool{}
	for _, s := range catalogue {
		t.Run(s.Name, func(t *testing.T) {
			page := filepath.Join(images, "../doc/activities", s.Activity+".md")
			if _, err := os.Stat(page); s.Activity == "" || err != nil {
				t.Errorf("there is no page about it: %v", err)
			}

			if s.Source == "" || !strings.HasPrefix(s.SourceURL, "https://") {
				t.Error("it does not say where it comes from")
			}
			size := 0
			for _, file := range s.files {
				info, err := os.Stat(filepath.Join(images, file))
				if err != nil {
					t.Fatal(err)
				}
				size += int(info.Size()+1023) / 1024
			}
			if size != s.DownloadKb || s.Format == "" {
				t.Errorf("it is a download of %vK and says %vK, %q", size, s.DownloadKb, s.Format)
			}

			isArchive := strings.Contains(s.Format, "StuffIt") || strings.Contains(s.Format, "Compact Pro")
			if isArchive != s.NeedsUnar {
				t.Errorf("it is a %v, needing unar is %v", s.Format, s.NeedsUnar)
			}

			// What a telephone can unpack has to be without the programs of
			// a computer
			if !s.NeedsUnar {
				t.Setenv("PATH", "")
			} else if _, err := exec.LookPath("unar"); err != nil {
				t.Skip("there is no unar")
			}

			folder := t.TempDir()
			list, err := s.install(folder, func(file string) ([]uint8, error) {
				return os.ReadFile(filepath.Join(images, file))
			})
			if err != nil {
				t.Fatal(err)
			}
			for i, file := range strings.Split(list, "\n") {
				if names[file] {
					t.Errorf("there are two disks called %v", file)
				}
				names[file] = true

				if name := strings.TrimSuffix(file, filepath.Ext(file)); name != s.Disks[i] {
					t.Errorf("the disk is called %q and not %q", name, s.Disks[i])
				}
				disk, err := ReadDisk(filepath.Join(folder, file))
				if err != nil {
					t.Fatal(err)
				}
				if disk.IsDiskette != s.IsDiskette || disk.SizeKb != s.SizeKb {
					t.Errorf("%v is of %vK, diskette %v", file, disk.SizeKb, disk.IsDiskette)
				}
			}
		})
	}
}

// Software of two diskettes with the second missing leaves nothing behind
func TestHalfADownloadIsNone(t *testing.T) {
	images, err := filepath.Abs("../../../test_images")
	if err != nil {
		t.Fatal(err)
	}
	setUp(t)
	folder := t.TempDir()
	for _, s := range catalogue {
		if len(s.files) < 2 {
			continue
		}
		_, err := s.install(folder, func(file string) ([]uint8, error) {
			if file != s.files[0] {
				return nil, errors.New("no network")
			}
			return os.ReadFile(filepath.Join(images, file))
		})
		if err == nil {
			t.Fatalf("%v was installed by halves", s.Name)
		}
	}
	if left, _ := os.ReadDir(folder); len(left) != 0 {
		t.Errorf("there is %v left", left)
	}
	if left, _ := filepath.Glob(filepath.Join(home, "download*")); len(left) != 0 {
		t.Errorf("there is %v left", left)
	}
}
