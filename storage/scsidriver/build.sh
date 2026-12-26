#!/bin/sh
# Assembles scsidriver.s into the scsidriver.bin that is embedded in izmac. The
# binary is in the repository, so this is only needed to change the driver. It
# takes the binutils for the 68000: binutils-m68k-linux-gnu on Debian and
# Ubuntu, or another set named by CROSS. An argument is where to write instead.
set -e
cd "$(dirname "$0")"
CROSS=${CROSS:-m68k-linux-gnu-}
OUT=${1:-scsidriver.bin}
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
"${CROSS}as" -m68000 --register-prefix-optional -o "$WORK/driver.o" scsidriver.s
"${CROSS}objcopy" -O binary -j .text "$WORK/driver.o" "$OUT"
