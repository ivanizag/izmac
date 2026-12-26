| izmac's own SCSI driver, for the bare HFS volumes that come without one.
|
| It is ordinary Macintosh code: it reaches the disk through the SCSI Manager
| of the ROM and knows nothing of the emulator. It was written from what Inside
| Macintosh documents (the Device Manager, the Disk Driver and the SCSI
| Manager) and from doc/scsiboot.md, and holds no code of Apple's driver.
|
| The ROM loads the whole of it into a block of the system heap and calls the
| first byte, with the SCSI id of the disk in D5. What runs then, install, finds
| the HFS partition, puts the driver in the unit table, adds a drive to the
| drive queue. The block is never freed: the driver runs from it, and keeps its
| variables at the end of it.
|
| Build it with build.sh, which leaves scsidriver.bin for Go to embed.

| Traps
        .equ    _Open,          0xa000
        .equ    _HLock,         0xa029
        .equ    _PostEvent,     0xa02f
        .equ    _DrvrInstall,   0xa03d
        .equ    _AddDrive,      0xa04e
        .equ    _NewPtrSysClear,0xa71e
        .equ    _SCSIDispatch,  0xa815

| Low memory
        .equ    UTableBase,     0x11c
        .equ    DrvQHdr,        0x308
        .equ    VCBQHdr,        0x356
        .equ    JIODone,        0x8fc

| The parameter block
        .equ    ioTrap,         6
        .equ    ioBuffer,       32
        .equ    ioReqCount,     36
        .equ    ioActCount,     40
        .equ    ioNamePtr,      18
        .equ    csCode,         26
        .equ    csParam,        28
        .equ    ioPBSize,       50
        .equ    noQueueBit,     1       | of the high byte of ioTrap

| The device control entry
        .equ    dCtlDriver,     0
        .equ    dCtlFlags,      4
        .equ    dCtlPosition,   16
        .equ    dNeedTime,      5       | of the high byte of dCtlFlags

| The drive status, and the drive queue element that begins inside it
        .equ    dsWriteProt,    2
        .equ    dsDiskInPlace,  3
        .equ    dsInstalled,    4
        .equ    dsQLink,        6
        .equ    dsQType,        10
        .equ    dsDrvSz,        18
        .equ    dsDrvSz2,       20
        .equ    dsSize,         22
        .equ    qeDrive,        6       | of the element
        .equ    vcbDrvNum,      72      | of a volume control block

| SCSI Manager selectors
        .equ    scsiGet,        1
        .equ    scsiSelect,     2
        .equ    scsiCmd,        3
        .equ    scsiComplete,   4
        .equ    scsiRead,       5
        .equ    scsiRBlind,     8
        .equ    scsiWBlind,     9

| Transfer instructions
        .equ    scInc,          1
        .equ    scLoop,         5
        .equ    scStop,         7

| Results
        .equ    controlErr,     -17
        .equ    statusErr,      -18
        .equ    ioErr,          -36
        .equ    paramErr,       -50
        .equ    wPrErr,         -44

        .equ    diskInsertEvt,  7
        .equ    firstDrive,     8       | below it are the diskettes and HD 20s
        .equ    firstUnit,      32      | the unit of the SCSI id 0
        .equ    maxBlocks,      64      | in one command
        .equ    retries,        4

        .text

|------------------------------------------------------------------------------
| install: called by the ROM, with the SCSI id in D5. Keeps every register.
|------------------------------------------------------------------------------
install:
        movem.l d0-d7/a0-a6,-(sp)
        lea     vars(pc),a5
        and.w   #7,d5
        move.w  d5,vId-vars(a5)

| Find the HFS partition: the map says in each entry how many there are
        lea     -512(sp),sp
        moveq   #1,d7                   | the block of the entry
1:      move.l  d7,d4
        moveq   #1,d5
        move.l  sp,a4
        moveq   #scsiRBlind,d6
        bsr.w   transfer
        tst.w   d0
        bne.w   8f
        cmp.w   #0x504d,(sp)            | 'PM'
        bne.w   8f
        lea     48(sp),a0               | pmParType
        cmp.l   #0x4170706c,(a0)+       | 'Appl'
        bne.s   2f
        cmp.l   #0x655f4846,(a0)+       | 'e_HF'
        bne.s   2f
        cmp.w   #0x5300,(a0)            | 'S' and the end
        beq.s   3f
2:      addq.l  #1,d7
        cmp.l   4(sp),d7                | pmMapBlkCnt
        bls.s   1b
        bra.w   8f
3:      move.l  8(sp),vStart-vars(a5)
        move.l  12(sp),vBlocks-vars(a5)

| Into the unit table. DrvrInstall makes the device control entry and leaves
| the driver of it for us to fill in: a pointer, since dRAMBased is off
        move.w  vId-vars(a5),d3
        add.w   #firstUnit,d3           | the unit
        moveq   #0,d0
        move.w  d3,d0
        not.w   d0                      | and its reference number
        move.w  d0,vRefNum-vars(a5)
        lea     header(pc),a0
        .short  _DrvrInstall
        tst.w   d0
        bne.w   8f
        add.w   d3,d3
        add.w   d3,d3
        move.l  UTableBase.w,a0
        move.l  (a0,d3.w),a0
        .short  _HLock
        move.l  (a0),a1
        lea     header(pc),a0
        move.l  a0,dCtlDriver(a1)
        move.w  (a0),dCtlFlags(a1)

| Each disk has its own driver, so its own name: the id is the last letter
        move.w  vId-vars(a5),d0
        add.b   #'0',d0
        lea     nameId(pc),a0
        move.b  d0,(a0)
        lea     whereId(pc),a0
        move.b  d0,(a0)

        lea     -ioPBSize(sp),sp
        move.l  sp,a0
        lea     name(pc),a1
        move.l  a1,ioNamePtr(a0)
        clr.b   27(a0)                  | ioPermssn
        .short  _Open
        lea     ioPBSize(sp),sp
        tst.w   d0
        bne.w   8f

| The drive. Its number is the first one no other drive has
        moveq   #dsSize,d0
        .short  _NewPtrSysClear
        tst.w   d0
        bne.s   8f
        move.l  a0,vDrive-vars(a5)
        move.b  #8,dsDiskInPlace(a0)    | a disk that can not be ejected
        move.b  #1,dsInstalled(a0)
        move.w  #1,dsQType(a0)          | the size has two words
        move.w  vBlocks+2-vars(a5),dsDrvSz(a0)
        move.w  vBlocks-vars(a5),dsDrvSz2(a0)
        bsr.w   writeProtected
        move.l  vDrive-vars(a5),a0
        move.b  d0,dsWriteProt(a0)

        moveq   #firstDrive-1,d3
5:      addq.w  #1,d3
        move.l  DrvQHdr+2.w,d0          | qHead
6:      beq.s   7f
        move.l  d0,a1
        cmp.w   qeDrive(a1),d3
        beq.s   5b
        move.l  (a1),d0
        bra.s   6b
7:      lea     dsQLink(a0),a0
        move.w  d3,d0
        swap    d0
        move.w  vRefNum-vars(a5),d0
        .short  _AddDrive

8:      lea     512(sp),sp
        movem.l (sp)+,d0-d7/a0-a6
        rts

|------------------------------------------------------------------------------
| The driver, as the Device Manager wants it
|------------------------------------------------------------------------------
        .balign 2
header: .short  0x6f00                  | reads, writes, control, status, time
        .short  30, 0, 0                | every half a second, until mount
        .short  open-header
        .short  prime-header
        .short  doControl-header
        .short  doStatus-header
        .short  close-header
name:   .byte   nameEnd-name-1
        .ascii  ".izmacSCSI"
nameId: .ascii  "0"
nameEnd:
        .balign 2

open:
close:  moveq   #0,d0
        rts

|------------------------------------------------------------------------------
| prime: a read or a write, at dCtlPosition of the drive. A0 is the parameter
| block and A1 the device control entry.
|
| A read to verify what was written is a plain read: the data is what the disk
| has, and an error of the disk is still an error.
|------------------------------------------------------------------------------
prime:
        movem.l d3-d7/a2-a6,-(sp)
        move.l  a0,a2
        move.l  a1,a3
        lea     vars(pc),a5
        clr.l   ioActCount(a2)

        moveq   #scsiRBlind,d6
        cmp.b   #2,ioTrap+1(a2)         | aRdCmd
        beq.s   1f
        moveq   #scsiWBlind,d6
        move.l  vDrive-vars(a5),a0
        moveq   #wPrErr,d0
        tst.b   dsWriteProt(a0)
        bne.s   9f

| Whole blocks, inside the partition
1:      move.l  dCtlPosition(a3),d4
        move.l  ioReqCount(a2),d7
        move.w  d4,d0
        or.w    d7,d0
        and.w   #511,d0
        bne.s   7f
        moveq   #9,d1
        lsr.l   d1,d4
        lsr.l   d1,d7
        move.l  d4,d0
        add.l   d7,d0
        cmp.l   vBlocks-vars(a5),d0
        bhi.s   7f
        add.l   vStart-vars(a5),d4
        move.l  ioBuffer(a2),a4

2:      moveq   #0,d0
        tst.l   d7
        beq.s   9f
        moveq   #maxBlocks,d5
        cmp.l   d5,d7
        bhs.s   3f
        move.l  d7,d5
3:      bsr.w   transfer
        tst.w   d0
        bne.s   9f
        add.l   d5,d4
        sub.l   d5,d7
        move.l  d5,d0
        moveq   #9,d1
        lsl.l   d1,d0
        add.l   d0,a4
        add.l   d0,ioActCount(a2)
        add.l   d0,dCtlPosition(a3)
        bra.s   2b

7:      moveq   #paramErr,d0
9:      move.l  a2,a0
        move.l  a3,a1
        movem.l (sp)+,d3-d7/a2-a6

| finish: the way out of a call, with the result in D0. A call that was queued
| ends in IODone, one that was not just returns
finish:
        btst    #noQueueBit,ioTrap(a0)
        bne.s   1f
        move.l  JIODone.w,-(sp)
1:      rts

|------------------------------------------------------------------------------
| doControl
|
| An eject is refused, with everything else not known here, and it has to be:
| the ROM ejects a disk that can not start the machine, and only goes on to the
| next drive if that fails. If it works it waits for another disk in this one.
|------------------------------------------------------------------------------
doControl:
        move.w  csCode(a0),d1
        moveq   #0,d0
        cmp.w   #1,d1                   | KillIO, which always just returns
        beq.s   9f
        cmp.w   #5,d1                   | verify the disk
        beq.w   finish
        cmp.w   #6,d1                   | format it, which it already is
        beq.w   finish
        cmp.w   #65,d1                  | the time asked for
        beq.s   mount
        cmp.w   #21,d1                  | the icon of the drive
        beq.s   1f
        cmp.w   #22,d1                  | the icon of the disk in it
        beq.s   1f
        cmp.w   #23,d1                  | what kind of drive it is
        beq.s   2f
        moveq   #controlErr,d0
        bra.w   finish
1:      move.l  a1,-(sp)
        lea     icon(pc),a1
        move.l  a1,csParam(a0)
        move.l  (sp)+,a1
        bra.w   finish
2:      move.l  #0x00000701,csParam(a0) | SCSI, fixed, external, no known type
        bra.w   finish
9:      rts

| mount: the system only mounts the disk it starts from. The others are for the
| application to mount, when it is told that a disk was inserted, and telling it
| from install is of no use: the events are flushed on the way there. So this
| waits for the first time the driver is given, which comes from an application,
| and does it only once, for a volume put away later to stay so.
mount:  movem.l d3/a0-a2,-(sp)
        bclr    #dNeedTime,dCtlFlags(a1)
        move.l  vDrive(pc),a2
        move.w  dsQLink+qeDrive(a2),d3
        move.l  VCBQHdr+2.w,d0
1:      beq.s   2f
        move.l  d0,a2
        cmp.w   vcbDrvNum(a2),d3
        beq.s   3f
        move.l  (a2),d0
        bra.s   1b
2:      moveq   #0,d0
        move.w  d3,d0
        move.w  #diskInsertEvt,a0
        .short  _PostEvent
3:      movem.l (sp)+,d3/a0-a2
        moveq   #0,d0
        bra.w   finish

|------------------------------------------------------------------------------
| doStatus
|------------------------------------------------------------------------------
doStatus:
        moveq   #statusErr,d0
        cmp.w   #8,csCode(a0)           | the drive status
        bne.w   finish
        movem.l a0-a1,-(sp)
        lea     csParam(a0),a1
        move.l  vDrive(pc),a0
        moveq   #dsSize/2-1,d0
1:      move.w  (a0)+,(a1)+
        dbra    d0,1b
        movem.l (sp)+,a0-a1
        moveq   #0,d0
        bra.w   finish

|------------------------------------------------------------------------------
| transfer: read or write blocks of the disk
|
|   D4.L the first block, of the whole disk     D5.W how many, 1 to 64
|   D6.W scsiRBlind or scsiWBlind               A4   the buffer
|   A5   vars                                   D0.W the result
|
| The handshake of a Plus is only checked at the start of each transfer
| instruction, so a blind transfer goes a block at a time.
|------------------------------------------------------------------------------
        .equ    fTib,           -30
        .equ    fCmd,           -40
        .equ    fSize,          40

transfer:
        link    a6,#-fSize
        movem.l d1-d3/a0-a3,-(sp)

        lea     fCmd(a6),a2
        move.l  a2,a0
        move.w  #0x2800,(a0)+           | READ(10)
        cmp.w   #scsiRBlind,d6
        beq.s   1f
        move.b  #0x2a,fCmd(a6)          | WRITE(10)
1:      move.l  d4,(a0)+
        clr.b   (a0)+
        move.b  #0,(a0)+                | the count, high and
        move.b  d5,(a0)+                | low
        clr.b   (a0)+

        lea     fTib(a6),a3
        moveq   #10,d2
        move.w  d6,d3
        bsr.s   command
        movem.l (sp)+,d1-d3/a0-a3
        unlk    a6
        rts

|------------------------------------------------------------------------------
| command: one SCSI command, tried again if it fails
|
|   A2 the command      D2.W its length         D3.W the selector to move data
|   A3 room for three transfer instructions     A4   the buffer
|   D5.W how many blocks, or the bytes if D3 is scsiRead
|   D0.W the result
|------------------------------------------------------------------------------
        .equ    cStat,          -2
        .equ    cMsg,           -4

command:
        link    a6,#-4
        movem.l d1-d2/d4/d6-d7/a0-a1,-(sp)
        moveq   #retries-1,d4
        move.w  d2,d7                   | the SCSI Manager may use D0-D2

| The transfer instructions are written every time, scInc having moved the
| address of the last try
again:  move.l  a3,a0
        move.w  #scInc,(a0)+
        move.l  a4,(a0)+
        moveq   #0,d0
        move.w  d5,d0
        cmp.w   #scsiRead,d3
        beq.s   1f
        move.l  #512,(a0)+
        move.w  #scLoop,(a0)+
        moveq   #-10,d1
        move.l  d1,(a0)+
1:      move.l  d0,(a0)+
        move.w  #scStop,(a0)+
        clr.l   (a0)+
        clr.l   (a0)+

        clr.w   -(sp)
        move.w  #scsiGet,-(sp)
        .short  _SCSIDispatch
        move.w  (sp)+,d6
        bne.s   failed

        clr.w   -(sp)
        move.w  vId(pc),-(sp)
        move.w  #scsiSelect,-(sp)
        .short  _SCSIDispatch
        move.w  (sp)+,d6
        bne.s   failed

        clr.w   -(sp)
        move.l  a2,-(sp)
        move.w  d7,-(sp)
        move.w  #scsiCmd,-(sp)
        .short  _SCSIDispatch
        move.w  (sp)+,d6
        bne.s   complete

        clr.w   -(sp)
        move.l  a3,-(sp)
        move.w  d3,-(sp)
        .short  _SCSIDispatch
        move.w  (sp)+,d6

| Whatever happened the bus has to be let go of, and the disk has the last word
complete:
        clr.l   cMsg(a6)
        clr.w   -(sp)
        pea     cStat(a6)
        pea     cMsg(a6)
        move.l  #600,-(sp)              | ticks
        move.w  #scsiComplete,-(sp)
        .short  _SCSIDispatch
        or.w    (sp)+,d6
        or.w    cStat(a6),d6
        beq.s   done

failed: dbra    d4,again
        moveq   #ioErr,d0
        bra.s   1f
done:   moveq   #0,d0
1:      movem.l (sp)+,d1-d2/d4/d6-d7/a0-a1
        unlk    a6
        rts

|------------------------------------------------------------------------------
| writeProtected: asks the disk whether it can be written, with MODE SENSE.
| D0.B is what the drive status has to say. A disk that does not answer is
| taken as one that can.
|------------------------------------------------------------------------------
writeProtected:
        link    a6,#-fSize-4
        movem.l d2-d3/d5/a2-a4,-(sp)
        lea     fCmd(a6),a2
        move.l  #0x1a000000,(a2)
        move.w  #0x0400,4(a2)           | the four bytes of the header
        lea     fTib(a6),a3
        lea     -fSize-4(a6),a4
        moveq   #4,d5
        moveq   #6,d2
        moveq   #scsiRead,d3
        bsr.w   command
        tst.w   d0
        bne.s   1f
        moveq   #-128,d0
        and.b   2(a4),d0
        bra.s   2f
1:      moveq   #0,d0
2:      movem.l (sp)+,d2-d3/d5/a2-a4
        unlk    a6
        rts

|------------------------------------------------------------------------------
| The icon the Finder shows, a hard disk, with its mask and what Get Info says
| of where the disk is
|------------------------------------------------------------------------------
        .balign 2
icon:
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x7ffffffe, 0x80000001
        .long   0x80000001, 0x80000001, 0x80000001, 0x80000001
        .long   0x80000001, 0x88000001, 0x80000001, 0x80000001
        .long   0x7ffffffe, 0x00000000, 0x00000000, 0x00000000

        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x00000000, 0x00000000
        .long   0x00000000, 0x00000000, 0x7ffffffe, 0xffffffff
        .long   0xffffffff, 0xffffffff, 0xffffffff, 0xffffffff
        .long   0xffffffff, 0xffffffff, 0xffffffff, 0xffffffff
        .long   0x7ffffffe, 0x00000000, 0x00000000, 0x00000000
        .byte   whereEnd-.-1
        .ascii  "SCSI ID "
whereId: .ascii "0"
whereEnd:

|------------------------------------------------------------------------------
| The variables
|------------------------------------------------------------------------------
        .balign 4
vars:
vId:     .short 0                       | the SCSI id
vRefNum: .short 0
vStart:  .long  0                       | the first block of the volume
vBlocks: .long  0                       | and how many it has
vDrive:  .long  0                       | the drive status
        .balign 512
