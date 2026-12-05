package storage

import (
	"os"
	"path/filepath"
	"testing"
)

// buildTestRom returns a ROM image of the right size whose stored checksum
// matches its contents. The words after the checksum are filled until they
// add up to the value wanted, which lets the tests build an image that
// identifies as any of the known revisions without shipping a copyrighted
// ROM.
func buildTestRom(checksum uint32) []uint8 {
	return buildSizedTestRom(RomSize, checksum)
}

// buildSizedTestRom is buildTestRom for a ROM of another size, the 64K one of
// the 128K and the 512K
func buildSizedTestRom(size int, checksum uint32) []uint8 {
	data := make([]uint8, size)

	data[0] = uint8(checksum >> 24)
	data[1] = uint8(checksum >> 16)
	data[2] = uint8(checksum >> 8)
	data[3] = uint8(checksum)

	remaining := checksum
	for i := 4; i+1 < len(data) && remaining != 0; i += 2 {
		word := remaining
		if word > 0xffff {
			word = 0xffff
		}
		data[i] = uint8(word >> 8)
		data[i+1] = uint8(word)
		remaining -= word
	}

	return data
}

func writeTestRom(t *testing.T, data []uint8) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "rom.bin")
	err := os.WriteFile(filename, data, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	return filename
}

func TestBuildTestRomChecksums(t *testing.T) {
	for _, v := range PlusRomVersions() {
		data := buildTestRom(v.Checksum)
		computed := romChecksum(data)
		if computed != v.Checksum {
			t.Errorf("%v: built a ROM with the checksum 0x%08x, wanted 0x%08x",
				v.Nickname, computed, v.Checksum)
		}
	}
}

func TestLoadRomIdentifiesTheRevisions(t *testing.T) {
	for _, v := range PlusRomVersions() {
		filename := writeTestRom(t, buildTestRom(v.Checksum))

		r, err := LoadRom(filename)
		if err != nil {
			t.Fatalf("%v: %v", v.Nickname, err)
		}
		if r.Version().Nickname != v.Nickname {
			t.Errorf("identified 0x%08x as '%v', wanted '%v'",
				v.Checksum, r.Version().Nickname, v.Nickname)
		}
	}
}

func TestLoadRomRejectsAnUnknownChecksum(t *testing.T) {
	filename := writeTestRom(t, buildTestRom(0x01020304))

	_, err := LoadRom(filename)
	if err == nil {
		t.Error("an unknown ROM revision was accepted")
	}
}

func TestLoadRomRejectsACorruptImage(t *testing.T) {
	data := buildTestRom(PlusRomVersions()[2].Checksum)
	data[100] ^= 0xff

	_, err := LoadRom(writeTestRom(t, data))
	if err == nil {
		t.Error("a ROM not matching its own checksum was accepted")
	}
}

func TestLoadRomRejectsTheWrongSize(t *testing.T) {
	_, err := LoadRom(writeTestRom(t, make([]uint8, 32*1024)))
	if err == nil {
		t.Error("a ROM of the wrong size was accepted")
	}
}

// The two revisions of the 64K ROM, of the 128K and the 512K, are known too,
// and told apart from those of the Plus
func TestLoadRomIdentifiesTheSmallRoms(t *testing.T) {
	for _, v := range SmallRomVersions() {
		r, err := LoadRom(writeTestRom(t, buildSizedTestRom(SmallRomSize, v.Checksum)))
		if err != nil {
			t.Fatalf("%v: %v", v.Machine, err)
		}
		if !r.Version().Small || r.Version().Machine != v.Machine {
			t.Errorf("identified 0x%08x as %+v, wanted the ROM of the %v",
				v.Checksum, r.Version(), v.Machine)
		}
	}
}

// A checksum of the 64K ROM on an image of 128K is not that ROM
func TestLoadRomTakesTheSizeWithTheChecksum(t *testing.T) {
	data := buildTestRom(SmallRomVersions()[0].Checksum)
	if _, err := LoadRom(writeTestRom(t, data)); err == nil {
		t.Error("a 128K image with the checksum of the 64K ROM was accepted")
	}
}

// And the real ones, which are in the test images
func TestTheSmallRomsOfTheTestImages(t *testing.T) {
	for name, machine := range map[string]string{
		"../test_images/mac128k.rom": "Macintosh 128K",
		"../test_images/mac512k.rom": "Macintosh 512K",
	} {
		r, err := LoadRom(name)
		if err != nil {
			t.Fatal(err)
		}
		if r.Version().Machine != machine {
			t.Errorf("%v is the ROM of the %v, wanted the %v", name, r.Version().Machine, machine)
		}
	}
}
