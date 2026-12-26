package bridge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ivanizag/izmac"
	"github.com/ivanizag/izmac/storage"
)

/*
The software there is to download: the disks of the activities of the
documentation, from the test images of izmac's repository, which is where the
activities send their readers. They are taken from one commit, so that what an
application already installed asks for does not change nor go away.
*/
const (
	catalogueURL = "https://raw.githubusercontent.com/ivanizag/izmac/" +
		"43c6c6a16517443e23b0e413df3b62b1c02b9075/test_images/"

	// catalogueLimit is well over the biggest of the files
	catalogueLimit = 32 * 1024 * 1024
)

// software is one thing to download, on one or more disks
type software struct {
	// Name is what it is called, and what it is known by
	Name  string `json:"name"`
	Group string `json:"group"`
	About string `json:"about"`

	// Disks are the names its disks get, in the order they come out of Files.
	// They are names of files as well, with nothing in them a file can not have
	Disks []string `json:"disks"`

	// IsDiskette and SizeKb are of the disks, as in Disk
	IsDiskette bool `json:"isDiskette"`
	SizeKb     int  `json:"sizeKb"`

	// Activity is its page of the documentation, with no extension
	Activity string `json:"activity"`

	// NeedsUnar is for what izmac unpacks with a program of the computer,
	// and there is none on a telephone
	NeedsUnar bool `json:"needsUnar"`

	// Source is where it was found, and SourceURL its page there
	Source    string `json:"source"`
	SourceURL string `json:"sourceUrl"`

	// DownloadKb is the size of its files, and Format what they are
	DownloadKb int    `json:"downloadKb"`
	Format     string `json:"format"`

	files []string
}

const (
	groupSystems      = "Systems"
	groupApplications = "Applications"
	groupProgramming  = "Programming"
	groupGames        = "Games"
	groupNetwork      = "Network"
	groupOthers       = "Beyond the Macintosh"
)

// one is a thing that comes in one file and is one disk with its name
func one(group string, name string, about string, sizeKb int, file string) software {
	return software{
		Name: name, Group: group, About: about, Disks: []string{name},
		IsDiskette: sizeKb <= disketteKb, SizeKb: sizeKb, files: []string{file},
	}
}

var catalogue = []software{
	one(groupSystems, "System 6 hard disk",
		"System 6.0.8 with its desk accessories, ready to start. For the Plus", 2048, "system6.img"),
	one(groupSystems, "System 6 diskette",
		"System 6.0.8 with MultiFinder, and AppleShare for the shared folder", 800, "system6.dsk"),
	one(groupSystems, "System 7 hard disk",
		"System 7.1.2 with AppleShare and File Sharing. For a Plus with 4 MB", 4144, "system7.img"),
	{
		Name: "System 6 installation", Group: groupSystems,
		About:      "The four diskettes it was sold on, to install it on an empty hard disk",
		Disks:      []string{"System Tools", "Utilities 1", "Utilities 2", "Printing Tools"},
		IsDiskette: true, SizeKb: 800,
		files: []string{"system-tools.dsk", "utilities-1.dsk", "utilities-2.dsk", "printing-tools.dsk"},
	},
	one(groupSystems, "System 4.1", "The System and the Finder of 1987", 800, "system41.dsk"),
	one(groupSystems, "System 1", "The System Disk of January 1984, for the 128K and the 512K", 400, "system1.dsk"),

	one(groupApplications, "MacWrite 4.5", "Write a letter. It starts the Macintosh", 400, "macwrite.dsk"),
	one(groupApplications, "Multiplan 1.11",
		"The spreadsheet of Microsoft. It starts the Macintosh", 400, "multiplan.dsk"),
	{
		Name: "PageMaker 1.2", Group: groupApplications,
		About:      "Lay out a page. It uses both drives, and starts the Macintosh with the first",
		Disks:      []string{"PageMaker 1.2 Startup", "PageMaker 1.2 Program"},
		IsDiskette: true, SizeKb: 400, files: []string{"pagemaker.zip"},
	},
	one(groupApplications, "HyperCard 1.1", "Cards, stacks and scripts. It starts the Macintosh", 800, "hypercard.dsk"),

	one(groupProgramming, "Microsoft BASIC 2.0", "With its sample programs. It starts the Macintosh", 400, "basic.dsk"),
	one(groupProgramming, "ResEdit 2.1", "Change the resources of a program. It needs a System", 800, "resedit.sit"),
	{
		Name: "THINK Pascal 4.0", Group: groupProgramming,
		About:      "To install on a hard disk. It needs a System",
		Disks:      []string{"THINK Pascal 1", "THINK Pascal 2"},
		IsDiskette: true, SizeKb: 800, files: []string{"thinkpascal-1.dsk", "thinkpascal-2.dsk"},
	},
	one(groupProgramming, "MPW 3.0 and 3.1",
		"The CD of Apple's workshop. It needs a System, a hard disk and 4 MB", 19481, "mpw3-cdrom.zip"),

	one(groupGames, "Dark Castle 1.2", "It starts the Macintosh", 800, "darkcastle.dsk"),
	one(groupGames, "Lode Runner", "It starts the Macintosh", 400, "loderunner.dsk"),
	one(groupGames, "Crystal Quest 2.2.5", "It needs a System", 800, "crystalquest.dsk"),
	one(groupGames, "Bolo 0.99.7", "Tanks, over AppleTalk. It needs System 7", 4096, "bolo.sit"),

	one(groupNetwork, "Asante EN-SC installer",
		"The driver of the Ethernet adapter. It needs a System", 800, "asante-installer.hqx"),
	one(groupNetwork, "MacTCP 2.0.6", "TCP/IP, over the driver of the adapter", 800, "mactcp.dsk"),
	one(groupNetwork, "MacTCP Ping 2.0.2", "It needs MacTCP", 800, "mactcp-ping.sea.bin"),
	one(groupNetwork, "NCSA Telnet 2.6", "It needs MacTCP", 800, "telnet.sit.hqx"),
	one(groupNetwork, "MacWeb 0.98a", "A browser of the first Web. It needs MacTCP", 800, "macweb.hqx"),
	one(groupNetwork, "Fetch 3.0.3", "Files by FTP. It needs MacTCP", 3072, "fetch.sit"),
	one(groupNetwork, "TurboGopher 1.0.5", "The menus of Gopher. It needs MacTCP", 800, "turbogopher.bin"),

	one(groupOthers, "Nugget Linux 0.5", "Linux on one diskette. It needs a Plus with 4 MB", 800, "linux-plus.dsk"),
	{
		Name: "Nugget Linux 0.5 with a desktop", Group: groupOthers,
		About:      "With networking too, on two diskettes. It needs a Plus with 4 MB",
		Disks:      []string{"Nugget Linux set 1", "Nugget Linux set 2"},
		IsDiskette: true, SizeKb: 800, files: []string{"linux-plus-set.dsk", "linux-plus-set-2.dsk"},
	},
	one(groupOthers, "MacMinix 1.5", "MINIX, as an application. It needs System 6", 16384, "macminix.sea.hqx"),
	{
		Name: "CP/M-68K", Group: groupOthers,
		About: "It starts the Macintosh Plus", Disks: []string{"CPM-68K"},
		IsDiskette: true, SizeKb: 800, files: []string{"cpm68kmac.dsk"},
	},
	{
		Name: "CP/M-68K for the 128K", Group: groupOthers,
		About: "It starts the 128K and the 512K", Disks: []string{"CPM-68K for the 128K"},
		IsDiskette: true, SizeKb: 400, files: []string{"cpm68kmac_400.dsk"},
	},
	{
		Name: "CP/M-68K software", Group: groupOthers,
		About:  "Zork, WordStar, Alcyon C and more. It starts the Macintosh Plus by itself",
		Disks:  []string{"CPM-68K software"},
		SizeKb: 73832, files: []string{"cpm68kmac_software.zip"},
	},
	{
		Name: "CP/M Disk Maker", Group: groupOthers,
		About: "Writes the CP/M diskette from System 6, which it starts", Disks: []string{"CPM Disk Maker"},
		SizeKb: 20528, files: []string{"cpm68kmac_diskmaker.zip"},
	},
}

// activities are the pages of the documentation about each thing
var activities = map[string]string{
	"System 6 hard disk":              "desk-accessories",
	"System 6 diskette":               "floppies",
	"System 7 hard disk":              "file-sharing",
	"System 6 installation":           "installing",
	"System 4.1":                      "systems",
	"System 1":                        "systems",
	"MacWrite 4.5":                    "macwrite",
	"Multiplan 1.11":                  "spreadsheet",
	"PageMaker 1.2":                   "pagemaker",
	"HyperCard 1.1":                   "hypercard",
	"Microsoft BASIC 2.0":             "basic",
	"ResEdit 2.1":                     "resedit",
	"THINK Pascal 4.0":                "think-pascal",
	"MPW 3.0 and 3.1":                 "mpw",
	"Dark Castle 1.2":                 "dark-castle",
	"Lode Runner":                     "lode-runner",
	"Crystal Quest 2.2.5":             "crystal-quest",
	"Bolo 0.99.7":                     "bolo",
	"Asante EN-SC installer":          "mactcp",
	"MacTCP 2.0.6":                    "mactcp",
	"MacTCP Ping 2.0.2":               "mactcp",
	"NCSA Telnet 2.6":                 "telnet",
	"MacWeb 0.98a":                    "macweb",
	"Fetch 3.0.3":                     "fetch",
	"TurboGopher 1.0.5":               "turbogopher",
	"Nugget Linux 0.5":                "linux",
	"Nugget Linux 0.5 with a desktop": "nugget-desktop",
	"MacMinix 1.5":                    "minix",
	"CP/M-68K":                        "cpm",
	"CP/M-68K for the 128K":           "cpm-128k",
	"CP/M-68K software":               "zork",
	"CP/M Disk Maker":                 "cpm-disk-maker",
}

// sources are where each thing was found, as the activities tell
var sources = map[string][2]string{
	"System 6 hard disk":              {"the MacPack, on the Internet Archive", "https://archive.org/details/macpack"},
	"System 6 diskette":               {"the MacPack, on the Internet Archive", "https://archive.org/details/macpack"},
	"System 7 hard disk":              {"the MacPack, on the Internet Archive", "https://archive.org/details/macpack"},
	"System 6 installation":           {"the MacPack, on the Internet Archive", "https://archive.org/details/macpack"},
	"System 4.1":                      {"the MacPack, on the Internet Archive", "https://archive.org/details/macpack"},
	"System 1":                        {"the Internet Archive", "https://archive.org/details/apple-mac-os-system-1.0-.-97-finder-1.0-macintosh-system-disk-jan-1984-3.5-400k"},
	"MacWrite 4.5":                    {"the Internet Archive", "https://archive.org/details/mac_Disk_Write_2"},
	"Multiplan 1.11":                  {"the Internet Archive", "https://archive.org/details/mac_MSMultiplan_1.11"},
	"PageMaker 1.2":                   {"the Internet Archive", "https://archive.org/details/PageMaker_v12_SanIncCrack"},
	"HyperCard 1.1":                   {"the Internet Archive", "https://archive.org/details/apple-hyper-card-1.1-1987-english-3.5-800-kb"},
	"Microsoft BASIC 2.0":             {"the Internet Archive", "https://archive.org/details/mac_MSBASIC_2"},
	"ResEdit 2.1":                     {"the Internet Archive", "https://archive.org/details/apple-res-edit-2.1-for-mac-addison-wesley-edition-2.1-1990-12-english-3.5-800-k"},
	"THINK Pascal 4.0":                {"WinWorld", "https://winworldpc.com/product/think-pascal"},
	"MPW 3.0 and 3.1":                 {"the Macintosh Repository", "https://www.macintoshrepository.org/545-macintosh-programmer-s-workshop-mpw-3-x"},
	"Dark Castle 1.2":                 {"the Internet Archive", "https://archive.org/details/mac_DarkCastle_1_2"},
	"Lode Runner":                     {"the Internet Archive", "https://archive.org/details/mac_Lode_Runner"},
	"Crystal Quest 2.2.5":             {"the Internet Archive", "https://archive.org/details/CrystalQuest_2_2_5M"},
	"Bolo 0.99.7":                     {"the Tucows archive, on the Internet Archive", "https://archive.org/details/tucows_205988_Bolo"},
	"Asante EN-SC installer":          {"VintageApple", "https://vintageapple.org/macdrivers/network.shtml"},
	"MacTCP 2.0.6":                    {"the Macintosh Repository", "https://www.macintoshrepository.org/2612-mactcp-2-06"},
	"MacTCP Ping 2.0.2":               {"the Macintosh Repository", "https://www.macintoshrepository.org/2612-mactcp-2-06"},
	"NCSA Telnet 2.6":                 {"the Macintosh Repository", "https://www.macintoshrepository.org/83-ncsa-telnet-2-x"},
	"MacWeb 0.98a":                    {"the browsers of evolt.org, on the Internet Archive", "https://archive.org/details/macweb-evolt_browsers"},
	"Fetch 3.0.3":                     {"the Macintosh Repository", "https://www.macintoshrepository.org/754-fetch"},
	"TurboGopher 1.0.5":               {"the Info-Mac CD of May 1993, on DiscMaster", "https://discmaster.textfiles.com/browse/14747"},
	"Nugget Linux 0.5":                {"its release on GitHub", "https://github.com/ActionRetro/nugget-linux/releases/tag/v0.5"},
	"Nugget Linux 0.5 with a desktop": {"its release on GitHub", "https://github.com/ActionRetro/nugget-linux/releases/tag/v0.5"},
	"MacMinix 1.5":                    {"its repository on GitHub", "https://github.com/macminix/MacMinix"},
	"CP/M-68K":                        {"cpm68kmac, on GitHub", "https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2"},
	"CP/M-68K for the 128K":           {"cpm68kmac, on GitHub", "https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2"},
	"CP/M-68K software":               {"cpm68kmac, on GitHub", "https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2"},
	"CP/M Disk Maker":                 {"cpm68kmac, on GitHub", "https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2"},
}

// fileKinds are the size of each file, in Kb, and what it is
var fileKinds = map[string]struct {
	sizeKb int
	format string
}{
	"system6.img":             {2048, "image of a bare HFS volume"},
	"system6.dsk":             {800, "plain disk image"},
	"system7.img":             {4144, "image of a partitioned disk"},
	"system-tools.dsk":        {800, "plain disk image"},
	"utilities-1.dsk":         {800, "plain disk image"},
	"utilities-2.dsk":         {800, "plain disk image"},
	"printing-tools.dsk":      {800, "plain disk image"},
	"system41.dsk":            {800, "plain disk image"},
	"system1.dsk":             {400, "plain disk image"},
	"macwrite.dsk":            {400, "plain disk image"},
	"multiplan.dsk":           {400, "plain disk image"},
	"pagemaker.zip":           {339, "DiskCopy 4.2 images in a zip"},
	"hypercard.dsk":           {800, "plain disk image"},
	"basic.dsk":               {410, "DiskCopy 4.2 image"},
	"resedit.sit":             {426, "StuffIt archive"},
	"thinkpascal-1.dsk":       {800, "plain disk image"},
	"thinkpascal-2.dsk":       {800, "plain disk image"},
	"mpw3-cdrom.zip":          {5695, "image of a CD in a zip"},
	"darkcastle.dsk":          {800, "plain disk image"},
	"loderunner.dsk":          {400, "plain disk image"},
	"crystalquest.dsk":        {800, "plain disk image"},
	"bolo.sit":                {731, "StuffIt archive"},
	"asante-installer.hqx":    {637, "StuffIt archive in BinHex"},
	"mactcp.dsk":              {800, "plain disk image"},
	"mactcp-ping.sea.bin":     {43, "StuffIt archive in MacBinary"},
	"telnet.sit.hqx":          {168, "StuffIt archive in BinHex"},
	"macweb.hqx":              {245, "StuffIt archive in BinHex"},
	"fetch.sit":               {481, "StuffIt archive"},
	"turbogopher.bin":         {258, "program in MacBinary"},
	"linux-plus.dsk":          {800, "plain disk image"},
	"linux-plus-set.dsk":      {800, "plain disk image"},
	"linux-plus-set-2.dsk":    {800, "plain disk image"},
	"macminix.sea.hqx":        {5278, "Compact Pro archive in BinHex"},
	"cpm68kmac.dsk":           {800, "plain disk image"},
	"cpm68kmac_400.dsk":       {400, "plain disk image"},
	"cpm68kmac_software.zip":  {3096, "image of a partitioned disk, in a zip"},
	"cpm68kmac_diskmaker.zip": {621, "image of a partitioned disk, in a zip"},
}

// packed are the files in StuffIt and Compact Pro, which izmac leaves to unar
var packed = map[string]bool{
	"resedit.sit": true, "bolo.sit": true, "fetch.sit": true, "telnet.sit.hqx": true,
	"asante-installer.hqx": true, "mactcp-ping.sea.bin": true, "macweb.hqx": true,
	"macminix.sea.hqx": true,
}

func init() {
	for i := range catalogue {
		s := &catalogue[i]
		s.Activity = activities[s.Name]
		s.Source, s.SourceURL = sources[s.Name][0], sources[s.Name][1]
		for _, file := range s.files {
			s.NeedsUnar = s.NeedsUnar || packed[file]
			s.DownloadKb += fileKinds[file].sizeKb
			s.Format = fileKinds[file].format
		}
		if len(s.files) > 1 {
			s.Format += "s"
		}
	}
}

// Catalogue is the software there is to download, in JSON: a list of objects
// with the fields of software
func Catalogue() string {
	list, err := json.Marshal(catalogue)
	if err != nil {
		panic(err) // there is nothing in it that can not be written
	}
	return string(list)
}

/*
DownloadSoftware fetches one of the catalogue, by its name, and puts its disks
in a folder. It returns the names of their files, one to a line. All of them
arrive or none does.
*/
func DownloadSoftware(name string, folder string) (string, error) {
	for _, s := range catalogue {
		if s.Name == name {
			return s.install(folder, func(file string) ([]uint8, error) {
				return storage.Download(catalogueURL+file, catalogueLimit, name)
			})
		}
	}
	return "", fmt.Errorf("there is no %v to download", name)
}

// install unpacks the files of the software in a folder of its own, and moves
// the disks where they go once they are all there
func (s *software) install(folder string, fetch func(file string) ([]uint8, error)) (string, error) {
	work, err := os.MkdirTemp(home, "download")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	var disks []string
	for i, file := range s.files {
		data, err := fetch(file)
		if err != nil {
			return "", err
		}

		// Each in a folder of its own, for what comes out of one not to
		// be written on another
		from := filepath.Join(work, fmt.Sprint(i))
		to := filepath.Join(from, "disks")
		if err := os.MkdirAll(to, 0o700); err != nil {
			return "", err
		}
		image := filepath.Join(from, file)
		if err := os.WriteFile(image, data, 0o600); err != nil {
			return "", err
		}
		unpacked, err := izmac.Unpack(image, to, os.Stdout)
		if err != nil {
			return "", err
		}
		disks = append(disks, unpacked...)
	}
	if len(disks) != len(s.Disks) {
		return "", fmt.Errorf("%v came with %v disks and not %v", s.Name, len(disks), len(s.Disks))
	}

	names := make([]string, len(disks))
	for i, disk := range disks {
		file, err := createNew(folder, s.Disks[i], filepath.Ext(disk))
		if err == nil {
			file.Close()
			names[i] = filepath.Base(file.Name())
			err = os.Rename(disk, file.Name())
		}
		if err != nil {
			for _, name := range names[:i+1] {
				if name != "" {
					os.Remove(filepath.Join(folder, name))
				}
			}
			return "", err
		}
	}
	return strings.Join(names, "\n"), nil
}
