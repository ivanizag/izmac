#!/bin/sh
#
# Builds the test images from the disks they are taken from, with hfsutils,
# python3, unzip and unar. The images are in the repository, and this is only needed
# to make them again or change them; see README.md for what is on each.
#
# The disks they are taken from are downloaded once, from the Internet Archive
# and, for THINK Pascal and MPW, from WinWorld and the Macintosh Repository:
# they are kept in IZMAC_TEST_IMAGES_CACHE, ~/.cache/izmac-test-images unless
# it says otherwise, and checked against the SHA-256 they had when the images
# were first built from them. About 390 MB in all, most of it the supplement
# disk of the MacPack, which is the one place the File Sharing of System 7.1.2
# was found ready to copy.
#
#   macplus.rom     the Macintosh Plus ROM v3, from the Macintosh ROM archive,
#                   the same izmac downloads when it is not given one
#   macpaint.dsk    MacPaint 1.5 with System 2.0, the diskette izmac starts
#                   when nothing is named
#   mac128k.rom, mac512k.rom
#                   the two revisions of the 64K ROM of the Macintosh 128K and
#                   512K, from the same archive, the ones izmac downloads for
#                   -model 128k and -model 512k
#   system1.dsk     the System Disk of January 1984, System 0.97 and Finder
#                   1.0, out of a zip of WinWorld's on the Internet Archive
#   writepaint.dsk  MacWrite and MacPaint 1.0 of January 1984, with the same
#                   System, out of a 7-Zip archive of WinWorld's on the
#                   Internet Archive
#   HD20SC.vhd      the hard disk of the MacPack, a pack of software for the
#                   Macintosh Plus core of MiSTer: System 6.0.8 and System
#                   7.1.2 folders, and Apple's partition map and driver
#   Supplement.vhd  the supplement disk of the MacPack, with the System Extras
#                   of each System, File Sharing among them
#   DSK.zip         the diskettes of the MacPack, the 800K set of System 6.0.8
#                   among them: Utilities 1, with AppleShare installed,
#                   Utilities 2, with the Key Layout and the control panels,
#                   and Printing Tools, with the ImageWriter driver and
#                   TeachText. The four of the set are also kept as they are,
#                   for installing System 6.
#
# And the disks and archives of the activities of doc/activities, kept as
# they were downloaded, each the one a reader is sent to:
#
#   macwrite.dsk    MacWrite 4.5 with System 2.0, the Disk Write diskette
#   multiplan.dsk   Microsoft Multiplan 1.11
#   basic.dsk       Microsoft BASIC 2.0, in DiskCopy 4.2
#   hypercard.dsk   HyperCard 1.1, its Startup diskette, out of a RAR of the
#                   whole set of four with the scans of the box
#   resedit.sit     ResEdit 2.1, the diskette of the book ResEdit Complete in
#                   a StuffIt archive, out of a zip with the scans
#   bolo.sit        Bolo 0.99.7, as the Tucows archive kept it
#   loderunner.dsk  Lode Runner, and darkcastle.dsk Dark Castle 1.2
#   pagemaker.zip   PageMaker 1.2, its two diskettes in DiskCopy 4.2 in a
#                   zip, which izmac opens as the two diskettes
#   crystalquest.dsk
#                   Crystal Quest 2.2.5 and its sounds, moved to an 800K
#                   diskette from the 1.44 MB one the Internet Archive keeps,
#                   which a Plus cannot read
#   mpw3-cdrom.zip  the CD of MPW 3.0 and 3.1, as the Macintosh Repository
#                   keeps it, a zip of its image, which izmac opens as it is
#   asante-installer.hqx
#                   Asante's EtherTalk Installer 5.2.9, with the driver of the
#                   EN/SC, a BinHex of a StuffIt archive of its disk image,
#                   from VintageApple
#   mactcp.dsk      MacTCP 2.0.6, the control panel on an 800K diskette, from
#                   the Macintosh Repository
#   mactcp-ping.sea.bin
#                   MacTCP Ping 2.0.2, a self-extracting archive in MacBinary,
#                   from the Macintosh Repository
#   telnet.sit.hqx  NCSA Telnet 2.6, in StuffIt in BinHex, from the Macintosh
#                   Repository
#   macweb.hqx      MacWeb 0.98a, the browser, in BinHex, from the copy of
#                   evolt.org's archive of browsers on the Internet Archive
#   fetch.sit       Fetch 3.0.3, the FTP program of Dartmouth, in StuffIt,
#                   from the Macintosh Repository
#   turbogopher.bin TurboGopher 1.0.5, the Gopher program of the University
#                   of Minnesota, in MacBinary, from the Info-Mac CD of May
#                   1993 as discmaster.textfiles.com gives its files
#   linux-plus.dsk, linux-plus-set.dsk, linux-plus-set-2.dsk
#                   Nugget Linux 0.5 for the Macintosh Plus, its single
#                   diskette and the two of its set with networking, from its
#                   release on GitHub
#   macminix.sea.hqx
#                   MacMinix 1.5.10.7, MINIX 1.5 for the Macintosh, a
#                   self-extracting Compact Pro archive in BinHex, from the
#                   macminix/MacMinix repository on GitHub
#   cpm68k.dsk      CP/M-68K 1.3 for the Macintosh Plus, its boot diskette,
#                   from the v1.1 release of ivanizag/cpm68kmac on GitHub
#   cpm68k400.dsk   the 400K boot diskette of CP/M-68K for the Macintosh 128K
#                   and 512K, from the v1.1 release of the same repository
#   cpm68ksoft.zip  the software disk of the same release, a hard disk of
#                   six CP/M partitions, 72 MB but nearly empty, in a zip,
#                   which izmac opens as the disk
#   cpm68kdiskmaker.zip
#                   the hard disk of the same release with System 6.0.8 and
#                   CP/M Disk Maker, which writes the boot diskette, zipped
#   thinkpascal-1.dsk, thinkpascal-2.dsk
#                   the first two of the four diskettes of THINK Pascal 4.0,
#                   the application and its interfaces and libraries, out of
#                   the 7-Zip archive WinWorld keeps of the set, which is not
#                   on the Internet Archive
#
# After building, boot each once so the Finder makes its desktop file:
#
#   IZMAC_SETTLE_TEST_IMAGES=1 go test -run TestSettleTestImages ./e2e_tests
#
set -e

ARCHIVE=https://archive.org/download
MACPACK_ZIP=$ARCHIVE/macpack/MacPack-20240308.zip
CACHE=${IZMAC_TEST_IMAGES_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/izmac-test-images}

OUT=$(cd "$(dirname "$0")" && pwd)
WORK=$(mktemp -d)
trap 'humount >/dev/null 2>&1 || true; rm -rf "$WORK"' EXIT
mkdir -p "$CACHE"

sha256() {
	if command -v sha256sum >/dev/null; then
		sha256sum "$1" | cut -d' ' -f1
	else
		shasum -a 256 "$1" | cut -d' ' -f1
	fi
}

# fetch <name> <url> <sha256>: a source, downloaded into the cache the first
# time and checked every time, and a copy of it in the work directory, since
# hfsutils writes to a disk it mounts
fetch() {
	if [ ! -f "$CACHE/$1" ]; then
		echo "Downloading $1 from $2"
		curl -fL --retry 5 --retry-all-errors --retry-delay 5 -o "$CACHE/$1.part" "$2"
		mv "$CACHE/$1.part" "$CACHE/$1"
	fi
	if [ "$(sha256 "$CACHE/$1")" != "$3" ]; then
		echo "$CACHE/$1 is not the file the images were built from; delete it to download it again" >&2
		exit 1
	fi
	cp "$CACHE/$1" "$WORK/$1"
}

# fetch_repository <name> <id> <sha256>: a file of the Macintosh Repository,
# which gives it only to the form of its download page, with the token the
# page carries; then as fetch. The repository lets a guest download one file
# every ten minutes, so a second download waits out the first.
REPOSITORY_DOWNLOADED=
fetch_repository() {
	if [ ! -f "$CACHE/$1" ]; then
		if [ -n "$REPOSITORY_DOWNLOADED" ]; then
			echo "Waiting ten minutes, as the Macintosh Repository asks between downloads"
			sleep 610
		fi
		REPOSITORY_DOWNLOADED=1
		echo "Downloading $1 from the Macintosh Repository"
		page="https://www.macintoshrepository.org/download.php?id=$2"
		token=$(curl -fsL -c "$WORK/cookies" "$page" |
			sed -n 's/.*name="d" value="\([^"]*\)".*/\1/p' | head -n 1)
		curl -fL --retry 5 --retry-delay 5 -b "$WORK/cookies" -e "$page" \
			--data-urlencode "d=$token" -d via_http=1 -o "$CACHE/$1.part" \
			"https://www.macintoshrepository.org/download.php?u=0&id=$2&go=1"
		mv "$CACHE/$1.part" "$CACHE/$1"
	fi
	fetch "$1" "" "$3"
}

fetch macplus.rom "$ARCHIVE/mac_rom_archive_-_as_of_8-19-2011/mac_rom_archive_-_as_of_8-19-2011.zip/4D1F8172%20-%20MacPlus%20v3.ROM" \
	dd908e2b65772a6b1f0c859c24e9a0d3dcde17b1c6a24f4abd8955846d7895e7
fetch macpaint.dsk "$ARCHIVE/mac_Paint_2/Paint_2.dsk" \
	735b0f5c557937f7177ef64b94d85b702074ef59d71f67c6a0c95c099d99e483
fetch mac128k.rom "$ARCHIVE/mac_rom_archive_-_as_of_8-19-2011/mac_rom_archive_-_as_of_8-19-2011.zip/28BA61CE%20-%20Macintosh-128k.ROM" \
	13fe8312cf6167a2bb4351297b48cc1ee29c523b788e58270434742bfeda864c
fetch mac512k.rom "$ARCHIVE/mac_rom_archive_-_as_of_8-19-2011/mac_rom_archive_-_as_of_8-19-2011.zip/28BA4E50%20-%20Macintosh-512k.ROM" \
	fe6a1ceff5b3eefe32f20efea967cdf8cd4cada291ede040600e7f6c9e2dfc0e
fetch System1.zip "$ARCHIVE/apple-mac-os-system-1.0-.-97-finder-1.0-macintosh-system-disk-jan-1984-3.5-400k/Apple%20Mac%20OS%20(System%201.0%20(.97)%20Finder%201.0)%20(Macintosh%20System%20Disk)%20(Jan%201984)%20(3.5-400k).zip" \
	d3e87b4aca4a320206ecedb9b565842fce51b2fed952c7f6ebc1fbbf041ab7df
fetch WritePaint.7z "$ARCHIVE/AppleMacWriteandPaint/Apple%20MacWrite%201.0%20(MacPaint%201.0)%20(Jan%201984)%20(3.5-400k).7z" \
	151a160b8cbf8b9dfc2920a1af3848bc93a443a82cbbdb504969d0ebd17ecb13
fetch HD20SC.vhd "$MACPACK_ZIP/HD20SC.vhd" \
	d4b3d697bf36d1fdb5cc1b529ae9bb67ffd34bd8dbd175bac8cdabc6fa2b71ad
fetch Supplement.vhd "$MACPACK_ZIP/Supplement.vhd" \
	b42502933e869d68f4a28ec30d2fef1571025f1523bac6d13715b9b5fe4ff2e5
fetch DSK.zip "$MACPACK_ZIP/DSK.zip" \
	ff5eca49dd9c3f63bf5e72ba35a897c560cc86e0bb4b93944bb0f5f42f6b2152
fetch macwrite.dsk "$ARCHIVE/mac_Disk_Write_2/Disk_Write_2.dsk" \
	94c4bddf64c5d474342326c0b999ac1cbac8efcf10d7432062707e4a97fa195d
fetch multiplan.dsk "$ARCHIVE/mac_MSMultiplan_1.11/MSMultiplan_1.11.dsk" \
	58b3088be10e2c051103be4feeac99ec00c39f0bc1ef8da5fc88ae8b40ddb064
fetch basic.dsk "$ARCHIVE/mac_MSBASIC_2/MSBASIC_2.dsk" \
	71ff985e69d11cf75a92320a9c02f566b8d0f5f5e5ba3c86c51341e8974e7183
fetch HyperCard11.rar "$ARCHIVE/apple-hyper-card-1.1-1987-english-3.5-800-kb/Apple%20HyperCard%201.1%20(1987)%20%5BEnglish%5D%20(3.5''-800KB).rar" \
	75e3a303f5046ea497563e8756c0202d5dc203a34e285854d1a0afc5172878e4
fetch ResEdit21.zip "$ARCHIVE/apple-res-edit-2.1-for-mac-addison-wesley-edition-2.1-1990-12-english-3.5-800-k/Apple%20ResEdit%202.1%20for%20Mac%20Addison-Wesley%20Edition%20(2.1)%20(1990-12)%20%5BEnglish%5D%20(3.5''-800K).zip" \
	3fb12c2deef58a69d74dc15f81534b2d03acb818c8c034a178a70ab236ac0742
fetch bolo.sit "$ARCHIVE/tucows_205988_Bolo/bolojolopak.sit" \
	70836d2474a0c66ead15148e31252b9601bb40463b09197bd65c0e56ae693d4c
fetch loderunner.dsk "$ARCHIVE/mac_Lode_Runner/Lode_Runner.dsk" \
	2d9a85fc60c4bdc62b4e2f4aa9d81ad0a0a7de2c19a71ce0698c89b7517230f1
fetch darkcastle.dsk "$ARCHIVE/mac_DarkCastle_1_2/DarkCastle_1_2.dsk" \
	102e644bb7aa85b28efe362d9fe94f58fa721988ed9939762b3f51ec83f0a0b1
fetch pagemaker.zip "$ARCHIVE/PageMaker_v12_SanIncCrack/PageMaker%20v1.2%20(san%20inc%20crack).zip" \
	2b5d589ce4ac407f1b673bf6c19b8ad76c9be7559dab8fd70d9c5e9940d2c24c
fetch CrystalQuest_2_2_5M.img "$ARCHIVE/CrystalQuest_2_2_5M/CrystalQuest_2_2_5M.img" \
	2df667e62ce12d223e3a09f9494e4cb641c45d8542115663144ef8009459c0d4
fetch ThinkPascal40.7z "https://winworldpc.com/download/3295d3eb-1e78-11ec-ad33-0200008a0da4/from/c39ac2af-c381-c2bf-1b25-11c3a4e284a2" \
	51faeb5c80e1b949d373039686e48a2e8d3eb716a5d4385f5a67ae96c1ba9584
fetch_repository mpw3-cdrom.zip 2185 \
	1c12702f45e345679a2133cc0e22917c46107be9a27137ded6e26fce94d6feba
fetch asante-installer.hqx "https://vintageapple.org/macdrivers/nic/asant-installer-529.hqx" \
	cc5a3234eaa1a5e36d32f8a99fc17de58a39d4d8e349ad468256974ac25be119
fetch_repository mactcp.dsk 24908 \
	320f894750ee7cd7c56ecdbb591ba98cb9e205155826240547ff61bc66f74d4d
fetch_repository mactcp-ping.sea.bin 41352 \
	ea8aad8e439c729b0a69d256c09d35eed97739de13d09a98356f0656f7a1cb0f
fetch_repository telnet.sit.hqx 138 \
	e91c4dd0a550a0e189436e85639c99048fcae0d8a7996a43696a4779df448f59
fetch macweb.hqx "$ARCHIVE/macweb-evolt_browsers/0.98a/MacWeb_0_98a.hqx" \
	48a2fd6ee199b17a5aeeca9f8c24884d50ab92b6599e6f8e48ba16501ae1693d
fetch_repository fetch.sit 72107 \
	059de514bc5648cd9044784c744624986209e6b5c03596b57a820ace3ee94197
fetch turbogopher.bin "https://discmaster.textfiles.com/file/14747/Info-Mac_II_May_1993.to_/Info-Mac%20II%20(May%201993).toast/Communication/TurboGopher/TurboGopher" \
	dbe41cda6364cc6994af880841339b21145c691478e704a31acb5a47031f08be
NUGGET=https://github.com/ActionRetro/nugget-linux/releases/download/v0.5
fetch linux-plus.dsk "$NUGGET/linux-plus.dsk" \
	2aea182c06317242ecf244b7e2aa9752f9e06e3d456a35851d21e837776572d7
fetch linux-plus-set.dsk "$NUGGET/linux-plus-set.dsk" \
	0eea8d7e897be606da064710ba3d56a5d86d7da7d3171f41de5f16661dad41be
fetch linux-plus-set-2.dsk "$NUGGET/linux-plus-set-2.dsk" \
	a3f7e4e1066c04ab02bd454f4aa3235f2fd3b61237c81ba86d710c1acee72c01
CPM68K=https://github.com/ivanizag/cpm68kmac/releases/download/v1.1
fetch cpm68k.dsk "$CPM68K/cpm68k.dsk" \
	30f44a49174e926ce1d9d3b7b2812771f19b2499afb1c28bf4834490c0e52b70
fetch cpm68k400.dsk "$CPM68K/cpm68k400.dsk" \
	2e1ac65a677c53175bee5418ffe88f5e03dbd6865a5bb5449c93c4a8a559bdd5
fetch cpm68ksoft.hda "$CPM68K/cpm68ksoft.hda" \
	91f2d21c094390fa29fc7dee109b9be8f8922367fa8b85c6dea37bc71dddb6b1
fetch cpm68kdiskmaker.hda "$CPM68K/cpm68kdiskmaker.hda" \
	f709e537fcb17a81494bebe7b89f39d485246a606db097798da5190bedda9a31
fetch macminix.sea.hqx "https://raw.githubusercontent.com/macminix/MacMinix/12262051184fb2fe10ad0a2156546454e38a3e57/distrib/MacMinix_1.5.10.7.sea.hqx" \
	e634e8e26ab43568fb45d07fda99d69fe0f63303ceb6a8855863c035ad697606

MACPACK="$WORK/HD20SC.vhd"
SUPPLEMENT="$WORK/Supplement.vhd"
UTILITIES="$WORK/utilities1.dsk"
UTILITIES2="$WORK/utilities2.dsk"
PRINTING="$WORK/printingtools.dsk"
TOOLS="$WORK/systemtools.dsk"
unzip -p "$WORK/DSK.zip" "800K/System608/Utilities 1.dsk" >"$UTILITIES"
unzip -p "$WORK/DSK.zip" "800K/System608/Utilities 2.dsk" >"$UTILITIES2"
unzip -p "$WORK/DSK.zip" "800K/System608/Printing Tools.dsk" >"$PRINTING"
unzip -p "$WORK/DSK.zip" "800K/System608/System Tools.dsk" >"$TOOLS"

# The archives of the activities: HyperCard's Startup diskette out of its RAR,
# and ResEdit's StuffIt archive out of its zip
unar -q -o "$WORK/hypercard" "$WORK/HyperCard11.rar" "*/IMG/HyperCard Startup.img" >/dev/null
find "$WORK/hypercard" -name "HyperCard Startup.img" -exec cp {} "$WORK/hypercard.dsk" \;
unzip -p "$WORK/ResEdit21.zip" "*/IMG/ResEdit 2.1.sit" >"$WORK/resedit.sit"

# The two diskettes of January 1984, out of their zip and 7-Zip archive
unzip -p "$WORK/System1.zip" "*/System Disk.img" >"$WORK/system1.dsk"
unar -q -o "$WORK/writepaint" "$WORK/WritePaint.7z" "*/Write Paint.img" >/dev/null
find "$WORK/writepaint" -name "Write Paint.img" -exec cp {} "$WORK/writepaint.dsk" \;

# And the first two diskettes of THINK Pascal out of its 7-Zip archive
unar -q -o "$WORK/thinkpascal" "$WORK/ThinkPascal40.7z" "*/disk01.img" "*/disk02.img" >/dev/null
find "$WORK/thinkpascal" -name disk01.img -exec cp {} "$WORK/thinkpascal-1.dsk" \;
find "$WORK/thinkpascal" -name disk02.img -exec cp {} "$WORK/thinkpascal-2.dsk" \;

# The MacPack disk has its HFS volume after the partition map and the driver,
# 96 blocks in; the first two blocks of a volume are its boot blocks
MACPACK_VOLUME=96

# get <image> <path> <file>: a file taken out with both forks, as MacBinary
get() {
	hmount "$1" >/dev/null
	hcopy -m "$2" "$WORK/$3"
	humount >/dev/null
}

# put <path> <file>: a file put in with both forks, on the mounted volume
put() {
	hcopy -m "$WORK/$2" "$1"
}

# text <path> <words>: a TeachText document, with a carriage return at the end
text() {
	printf '%s\r' "$2" >"$WORK/text.txt"
	hcopy -t "$WORK/text.txt" "$1"
	hattrib -t TEXT -c ttxt "$1"
}

# blank <image> <kilobytes> <name>: an empty HFS volume
blank() {
	dd if=/dev/zero of="$1" bs=1024 count="$2" 2>/dev/null
	hformat -l "$3" "$1" >/dev/null
}

echo "Taking the files out of the disks they are on"
get "$UTILITIES" ":System Folder:System" u1-system
get "$UTILITIES" ":System Folder:Finder" u1-finder
get "$UTILITIES" ":System Folder:AppleShare" u1-appleshare
get "$UTILITIES" ":System Folder:DA Handler" u1-dahandler
get "$UTILITIES" ":System Folder:Multifinder" u1-multifinder
get "$PRINTING" ":Apple Color:TeachText" teachtext
get "$PRINTING" ":ImageWriter" imagewriter
for f in "Key Layout" Keyboard Mouse Sound; do
	get "$UTILITIES2" ":System Folder Additions:$f" "u2-$f"
done
for f in System Finder General "Startup Device" "Scrapbook File" "Clipboard File"; do
	get "$MACPACK" ":System 4.1:$f" "s41-$f"
done
for f in System Finder MultiFinder General "Startup Device" "Scrapbook File" Backgrounder; do
	get "$MACPACK" ":System 6.0.8:$f" "s6-$f"
done
S7=":System 7.1.2"
for f in System Finder "Scrapbook File"; do
	get "$MACPACK" "${S7}:$f" "s7-$f"
done
for f in Calculator Chooser "Key Caps" "Note Pad" Scrapbook; do
	get "$MACPACK" "${S7}:Apple Menu Items:$f" "s7-ami-$f"
done
for f in "General Controls" Keyboard Mouse "Startup Disk" Views; do
	get "$MACPACK" "${S7}:Control Panels:$f" "s7-cp-$f"
done
for f in "Sound Manager" "System Update"; do
	get "$MACPACK" "${S7}:Extensions:$f" "s7-ext-$f"
done
for f in Chicago Geneva Monaco; do
	get "$MACPACK" "${S7}:Fonts:$f" "s7-font-$f"
done
X=":System Extras:7.1.2 Extras"
for f in AppleShare "File Sharing Extension" "Network Extension"; do
	get "$SUPPLEMENT" "${X}:Extensions:$f" "s7-ext-$f"
done
for f in "Sharing Setup" "Users & Groups"; do
	get "$SUPPLEMENT" "${X}:Control Panels:$f" "s7-cp-$f"
done

echo "system6.dsk: System 6.0.8 on an 800K diskette"
blank "$WORK/system6.dsk" 800 "System 6"
dd if="$UTILITIES" of="$WORK/system6.dsk" bs=512 count=2 conv=notrunc 2>/dev/null
hmount "$WORK/system6.dsk" >/dev/null
hmkdir ":System Folder"
put ":System Folder:System" u1-system
put ":System Folder:Finder" u1-finder
put ":System Folder:AppleShare" u1-appleshare
put ":System Folder:DA Handler" u1-dahandler
put ":System Folder:MultiFinder" u1-multifinder
put ":TeachText" teachtext
text ":Read Me" "This is a text file on the System 6 test diskette."
hattrib -b ":System Folder"
humount >/dev/null

echo "system6.img: System 6.0.8 on a bare 2 MB volume"
blank "$WORK/system6.img" 2048 "System 6 HD"
dd if="$MACPACK" of="$WORK/system6.img" bs=512 skip=$MACPACK_VOLUME count=2 conv=notrunc 2>/dev/null
hmount "$WORK/system6.img" >/dev/null
hmkdir ":System Folder"
for f in System Finder MultiFinder General "Startup Device" "Scrapbook File" Backgrounder; do
	put ":System Folder:$f" "s6-$f"
done
put ":System Folder:ImageWriter" imagewriter
for f in "Key Layout" Keyboard Mouse Sound; do
	put ":System Folder:$f" "u2-$f"
done
put ":TeachText" teachtext
text ":Read Me" "This is a text file on the System 6 test disk."
hmkdir ":Empty Folder"
hattrib -b ":System Folder"
humount >/dev/null

echo "system7.img: System 7.1.2 on a partitioned 4 MB disk"
blank "$WORK/system7.hfs" 4096 "System 7 HD"
dd if="$MACPACK" of="$WORK/system7.hfs" bs=512 skip=$MACPACK_VOLUME count=2 conv=notrunc 2>/dev/null
hmount "$WORK/system7.hfs" >/dev/null
F=":System Folder"
hmkdir "$F"
for d in "Apple Menu Items" "Control Panels" Extensions Fonts Preferences "Startup Items"; do
	hmkdir "${F}:$d"
done
for f in System Finder "Scrapbook File"; do
	put "${F}:$f" "s7-$f"
done
for f in Calculator Chooser "Key Caps" "Note Pad" Scrapbook; do
	put "${F}:Apple Menu Items:$f" "s7-ami-$f"
done
for f in "General Controls" Keyboard Mouse "Startup Disk" Views "Sharing Setup" "Users & Groups"; do
	put "${F}:Control Panels:$f" "s7-cp-$f"
done
for f in "Sound Manager" "System Update" AppleShare "File Sharing Extension" "Network Extension"; do
	put "${F}:Extensions:$f" "s7-ext-$f"
done
for f in Chicago Geneva Monaco; do
	put "${F}:Fonts:$f" "s7-font-$f"
done
put ":TeachText" teachtext
text ":Read Me" "This is a text file on the System 7 test disk."
hmkdir ":Shared"
hattrib -b "$F"
humount >/dev/null

# The partition map and the driver of the MacPack disk, before the volume, with
# the sizes in the map made the volume's
python3 - "$MACPACK" "$WORK/system7.hfs" "$WORK/system7.img" <<'PYTHON'
import struct, sys
macpack = open(sys.argv[1], 'rb').read()
volume = open(sys.argv[2], 'rb').read()
start, blocks = 96, len(volume) // 512
disk = bytearray(macpack[:start * 512])
struct.pack_into('>I', disk, 4, start + blocks)
for i in range(1, 8):
    entry = i * 512
    if disk[entry:entry + 2] != b'PM':
        break
    if bytes(disk[entry + 48:entry + 80]).split(b'\0')[0] == b'Apple_HFS':
        assert struct.unpack('>I', disk[entry + 8:entry + 12])[0] == start
        struct.pack_into('>I', disk, entry + 12, blocks)
        struct.pack_into('>I', disk, entry + 84, blocks)
open(sys.argv[3], 'wb').write(disk + volume)
PYTHON

echo "system41.dsk: System 4.1 and the Finder 5.5 on an 800K diskette"
blank "$WORK/system41.dsk" 800 "System 4.1"
dd if="$MACPACK" of="$WORK/system41.dsk" bs=512 skip=$MACPACK_VOLUME count=2 conv=notrunc 2>/dev/null
hmount "$WORK/system41.dsk" >/dev/null
hmkdir ":System Folder"
for f in System Finder General "Startup Device" "Scrapbook File" "Clipboard File"; do
	put ":System Folder:$f" "s41-$f"
done
hattrib -b ":System Folder"
humount >/dev/null

echo "crystalquest.dsk: Crystal Quest and its sounds on an 800K diskette"
get "$WORK/CrystalQuest_2_2_5M.img" ":Crystal Quest" crystalquest
get "$WORK/CrystalQuest_2_2_5M.img" ":Crystal Quest Sounds" crystalquest-sounds
blank "$WORK/crystalquest.dsk" 800 "Crystal Quest"
hmount "$WORK/crystalquest.dsk" >/dev/null
put ":Crystal Quest" crystalquest
put ":Crystal Quest Sounds" crystalquest-sounds
humount >/dev/null
# The two icons side by side in the window, where the Finder would otherwise
# put them so close that their names run into each other: the place in the
# Finder information of each file's catalog record, and the flag that says
# it has been placed
python3 - "$WORK/crystalquest.dsk" <<'PYTHON'
import struct, sys
image = bytearray(open(sys.argv[1], 'rb').read())
for kind, v, h in ((b'APPLCYQS', 20, 70), (b'QSSNCYQS', 20, 210)):
    record = image.find(b'\x02\x00\x00\x00' + kind)
    flags, = struct.unpack_from('>H', image, record + 12)
    struct.pack_into('>Hhh', image, record + 12, flags | 0x0100, v, h)
open(sys.argv[1], 'wb').write(image)
PYTHON

echo "cpm68ksoft.zip and cpm68kdiskmaker.zip"
# Zipped with a fixed date, so that each zip comes out the same every time
for disk in cpm68ksoft cpm68kdiskmaker; do
	python3 - "$WORK/$disk.hda" "$WORK/$disk.zip" <<'PYTHON'
import os, sys, zipfile
info = zipfile.ZipInfo(os.path.basename(sys.argv[1]), (2026, 1, 1, 0, 0, 0))
info.compress_type = zipfile.ZIP_DEFLATED
info.external_attr = 0o644 << 16
with zipfile.ZipFile(sys.argv[2], 'w') as archive, open(sys.argv[1], 'rb') as disk:
    archive.writestr(info, disk.read(), compresslevel=9)
PYTHON
done

echo "The rest as they are"
cp "$TOOLS" "$WORK/system-tools.dsk"
cp "$UTILITIES" "$WORK/utilities-1.dsk"
cp "$UTILITIES2" "$WORK/utilities-2.dsk"
cp "$PRINTING" "$WORK/printing-tools.dsk"
cp "$WORK/teachtext" "$WORK/teachtext.bin"

# The partition map and the driver of the MacPack disk, cut short, for the test
# of a bare volume borrowing the SCSI driver of another disk
head -c 65536 "$CACHE/HD20SC.vhd" >"$WORK/hddriver.img"

for f in system6.dsk system6.img system7.img macplus.rom hddriver.img macpaint.dsk teachtext.bin \
	mac128k.rom mac512k.rom system1.dsk writepaint.dsk \
	system41.dsk system-tools.dsk utilities-1.dsk utilities-2.dsk printing-tools.dsk \
	macwrite.dsk multiplan.dsk basic.dsk hypercard.dsk resedit.sit bolo.sit \
	loderunner.dsk darkcastle.dsk crystalquest.dsk pagemaker.zip thinkpascal-1.dsk thinkpascal-2.dsk mpw3-cdrom.zip \
	asante-installer.hqx mactcp.dsk mactcp-ping.sea.bin telnet.sit.hqx macweb.hqx fetch.sit turbogopher.bin \
	linux-plus.dsk linux-plus-set.dsk linux-plus-set-2.dsk macminix.sea.hqx cpm68k.dsk cpm68ksoft.zip cpm68kdiskmaker.zip \
	cpm68k400.dsk; do
	cp "$WORK/$f" "$OUT/$f"
	chmod 644 "$OUT/$f"
done
echo "Done, now settle them: IZMAC_SETTLE_TEST_IMAGES=1 go test -run TestSettleTestImages ./e2e_tests"
