package izmac

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"time"
	"unsafe"

	"github.com/ivanizag/izmac/imagewriter"
	"github.com/ivanizag/izmac/scsi"
	"github.com/ivanizag/izmac/storage"
)

/*
The state of the machine, to stop it and go on later, in another run of the
program, from the same instruction.

Everything the machine is made of is visited by reflection, field by field in
the order of the structures, and what is data is saved: a field added to any
of them is saved with no more to do. stateSkipped are the fields that belong
to the host and not to the machine, or that lead back to what is visited from
somewhere else. A pointer, a function or an interface that is neither there
nor among the components is an error, which the tests find.

The disks are not saved, being in their files. A state is only taken with the
disks as they were, since the System has part of what is on them in memory and
would write it over whatever is there by now. A hard disk can be of any size,
so it is known by its size and by the time it was last written; a diskette is
small, and is known by a digest. That makes an old state safe too: while the
disks are as they were, going back to it is like the time since not having
happened. An image with no file of its own, as one out of an archive, is saved
whole with the machine: there is nowhere else for what was written to it.

What is on the other end of a network can not be kept. A connection open on
the Ethernet adapter, or a folder mounted from a file server, is lost as if
the cable had been pulled.

A state is for the program that saved it and for the same machine: the layout
of the structures and the configuration are digested as well.

The file is compressed: the magic, the two digests, the moment it was saved,
the diskettes and the fields, all numbers in 8 bytes.
*/

const stateMagic = "izmac state 1\n"

// The reasons for a state not to be taken by LoadState
var (
	ErrStateVersion = errors.New("the state was saved by another version of izmac")
	ErrStateMachine = errors.New("the settings of the machine are not the ones it was saved with")
	ErrStateDisks   = errors.New("the disks have changed since it was saved")
	ErrStateDamaged = errors.New("the state is damaged")
	errStateUnknown = errors.New("a field of a kind that can not be saved")
)

// stateSkipped are the fields that are not saved, by structure and name
var stateSkipped = map[string]bool{
	"izmac.Mac.Name":            true, // of the configuration, digested
	"izmac.Mac.config":          true,
	"izmac.Mac.rom":             true, // digested
	"izmac.Mac.scsi":            true, // reached from the memory manager
	"izmac.Mac.scc":             true,
	"izmac.Mac.iwm":             true,
	"izmac.Mac.clipboard":       true, // see settlePaste
	"izmac.Mac.pastePending":    true,
	"izmac.Mac.mousePointer":    true, // of the host
	"izmac.Mac.printer":         true, // see page
	"izmac.Mac.ethernet":        true, // of the host
	"izmac.Mac.udp":             true,
	"izmac.Mac.fileServer":      true,
	"izmac.Mac.commandChannel":  true,
	"izmac.Mac.startTime":       true, // see LoadState
	"izmac.Mac.cycleDurationNs": true, // the speed, which can be another
	"izmac.Mac.currentFreqMHz":  true,
	"izmac.Mac.realTimeUntilNs": true,
	"izmac.Mac.paused":          true,
	"izmac.Mac.goesOn":          true,
	"izmac.Mac.heldDiskettes":   true, // see diskettes
	"izmac.Mac.stepHook":        true,
	"izmac.Mac.cpuTrace":        true,
	"izmac.Mac.toolboxTrace":    true,
	"izmac.Mac.sadMacTrace":     true,

	"iz68000.State.opcodes": true, // the processor's table, and its way to the memory
	"iz68000.State.mem":     true,
	"iz68000.State.trace":   true,

	"izmac.memoryManager.rom":          true, // digested
	"izmac.memoryManager.via":          true, // reached from the machine
	"izmac.memoryManager.watchFrom":    true,
	"izmac.memoryManager.watchTo":      true,
	"izmac.memoryManager.watchHandler": true,

	"izmac.via.mm":       true, // reached from the machine
	"izmac.via.video":    true,
	"izmac.via.iwm":      true,
	"izmac.via.rtc":      true,
	"izmac.via.keyboard": true,
	"izmac.via.mouse":    true,
	"izmac.via.sound":    true,

	"izmac.video.mm":          true,
	"izmac.video.image":       true, // drawn from the memory
	"izmac.sound.mm":          true,
	"izmac.sound.sink":        true, // of the host
	"izmac.keyboard.dataLow":  true, // of the VIA
	"izmac.drive.name":        true,
	"izmac.drive.disk":        true, // see diskettes
	"izmac.drive.published":   true,
	"izmac.drive.accesses":    true, // for the frontend
	"izmac.drive.trace":       true,
	"izmac.localTalkPort.scc": true, // reached from the memory manager

	"izmac.localTalkPort.network":  true, // of the host
	"izmac.localTalkPort.incoming": true,

	"component.AppleRTC.wallClock": true, // of the configuration
	"component.AppleRTC.pramFile":  true,
	"component.channel.sink":       true, // of the host
	"component.sdlc.link":          true,
	"component.DP8390.sink":        true,

	"scsi.Bus.selected":  true, // see value
	"scsi.Disk.trace":    true,
	"scsi.Disk.accesses": true, // for the frontend
	"scsi.Ensc.incoming": true, // of the host
	"scsi.Ensc.trace":    true,

	"storage.blockDiskMemory.name":     true, // of the configuration
	"storage.blockDiskBareVolume.name": true,

	"imagewriter.ImageWriter.prefix": true, // of the configuration
	"imagewriter.ImageWriter.paper":  true, // see page
	"imagewriter.ImageWriter.OnPage": true,
	"imagewriter.ImageWriter.emit":   true,
}

// stateComponents are the pointers that are followed, to components that are
// there from the start
var stateComponents = map[string]bool{
	"*iz68000.State":               true,
	"*izmac.memoryManager":         true,
	"*izmac.video":                 true,
	"*izmac.via":                   true,
	"*izmac.keyboard":              true,
	"*izmac.mouse":                 true,
	"*izmac.sound":                 true,
	"*izmac.iwm":                   true,
	"*izmac.drive":                 true,
	"*izmac.diskSpeed":             true,
	"*izmac.localTalkPort":         true,
	"*izmac.haltDetector":          true,
	"*component.AppleRTC":          true,
	"*component.SCC8530":           true,
	"*component.DP8390":            true,
	"*scsi.Bus":                    true,
	"*scsi.Disk":                   true,
	"*scsi.Ensc":                   true,
	"*storage.blockDiskMemory":     true,
	"*storage.blockDiskBareVolume": true,
	"*storage.FloppyDisk":          true, // one with no file, see diskette
	"*imagewriter.ImageWriter":     true,
}

// stampedDisk is a disk in a file, known by its stamp
type stampedDisk interface {
	Stamp() (string, error)
}

// stateWalker visits the fields, to write them or to read them
type stateWalker struct {
	w   io.Writer
	r   *bytes.Reader
	err error
}

func (s *stateWalker) reading() bool {
	return s.w == nil
}

func (s *stateWalker) fail(err error, what any) {
	if s.err == nil {
		s.err = fmt.Errorf("%w: %v", err, what)
	}
}

func (s *stateWalker) bytes(data []uint8) {
	if s.err != nil {
		return
	}
	if !s.reading() {
		_, s.err = s.w.Write(data)
	} else if _, err := io.ReadFull(s.r, data); err != nil {
		s.fail(ErrStateDamaged, "it is cut short")
	}
}

// number is a number written, or the one read in its place
func (s *stateWalker) number(n uint64) uint64 {
	var raw [8]uint8
	binary.LittleEndian.PutUint64(raw[:], n)
	s.bytes(raw[:])
	return binary.LittleEndian.Uint64(raw[:])
}

func (s *stateWalker) flag(is bool) bool {
	n := uint64(0)
	if is {
		n = 1
	}
	return s.number(n) != 0 && s.err == nil
}

// length is a length written, or the one read, which has to be there
func (s *stateWalker) length(n int) int {
	read := s.number(uint64(n))
	if s.reading() && read > uint64(s.r.Len()) {
		s.fail(ErrStateDamaged, "a length")
		return 0
	}
	return int(read)
}

func (s *stateWalker) text(text string) string {
	raw := []uint8(text)
	n := s.length(len(raw))
	if s.reading() {
		raw = make([]uint8, n)
	}
	s.bytes(raw)
	return string(raw)
}

func (s *stateWalker) value(v reflect.Value) {
	if s.err != nil {
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		if is := s.flag(v.Bool()); s.reading() {
			v.SetBool(is)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n := s.number(uint64(v.Int())); s.reading() {
			v.SetInt(int64(n))
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if n := s.number(v.Uint()); s.reading() {
			v.SetUint(n)
		}
	case reflect.Float32, reflect.Float64:
		if n := s.number(math.Float64bits(v.Float())); s.reading() {
			v.SetFloat(math.Float64frombits(n))
		}
	case reflect.String:
		if text := s.text(v.String()); s.reading() {
			v.SetString(text)
		}
	case reflect.Array:
		s.elements(v)
	case reflect.Slice:
		n := s.length(v.Len())
		if s.reading() && n != v.Len() {
			if n == 0 {
				v.SetZero()
			} else {
				v.Set(reflect.MakeSlice(v.Type(), n, n))
			}
		}
		s.elements(v)
	case reflect.Struct:
		s.fields(v)
	case reflect.Interface:
		// A device on the SCSI bus, or the disk of one
		if v.IsNil() {
			s.present(false, v.Type())
			return
		}
		s.value(v.Elem())
	case reflect.Pointer:
		s.component(v)
	default:
		s.fail(errStateUnknown, v.Type())
	}
}

func (s *stateWalker) component(v reflect.Value) {
	if !v.IsNil() && v.CanInterface() {
		if disk, ok := v.Interface().(stampedDisk); ok {
			if s.present(true, v.Type()) {
				s.stamp(disk)
			}
			return
		}
	}
	if !stateComponents[v.Type().String()] {
		s.fail(errStateUnknown, v.Type())
		return
	}
	if !s.present(!v.IsNil(), v.Type()) {
		return
	}
	s.fields(v.Elem())
	if bus, ok := v.Interface().(*scsi.Bus); ok {
		if id := s.number(uint64(int64(bus.SelectedId()))); s.reading() {
			bus.SelectId(int(int64(id)))
		}
	}
}

// present checks that a component is there or missing as it was
func (s *stateWalker) present(is bool, what any) bool {
	if s.flag(is) != is {
		s.fail(ErrStateMachine, what)
	}
	return is && s.err == nil
}

func (s *stateWalker) stamp(disk stampedDisk) {
	stamp, err := disk.Stamp()
	if err != nil {
		s.fail(ErrStateDisks, err)
		return
	}
	if saved := s.text(stamp); s.err == nil && saved != stamp {
		s.fail(ErrStateDisks, disk)
	}
}

func (s *stateWalker) elements(v reflect.Value) {
	if v.Type().Elem().Kind() == reflect.Uint8 {
		s.bytes(v.Bytes())
		return
	}
	for i := range v.Len() {
		s.value(v.Index(i))
	}
}

func (s *stateWalker) fields(v reflect.Value) {
	for i := range v.NumField() {
		if stateSkipped[v.Type().String()+"."+v.Type().Field(i).Name] {
			continue
		}
		// The fields are not exported, which reflection respects unless
		// they are reached by their address
		field := v.Field(i)
		s.value(reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem())
	}
}

// diskettes visits what is in the drives, and what waits to go in them
func (s *stateWalker) diskettes(m *Mac) {
	for i, drive := range m.iwm.drives {
		s.diskette(&drive.disk)
		if s.reading() {
			drive.publish()
		}
		s.diskette(&m.heldDiskettes[i])
	}
}

/*
diskette visits a diskette. The one there was goes in the place of whatever is
there now: from its file, which has to be as it was, or from the state itself
if it had none.
*/
func (s *stateWalker) diskette(disk **storage.FloppyDisk) {
	if !s.flag(*disk != nil) {
		if s.reading() {
			*disk = nil
		}
		return
	}

	filename := ""
	if !s.reading() {
		filename = (*disk).Filename()
	}
	filename = s.text(filename)
	if s.err != nil {
		return
	}
	if filename == "" {
		if s.reading() {
			*disk = &storage.FloppyDisk{}
		}
		s.fields(reflect.ValueOf(*disk).Elem())
		return
	}

	if s.reading() {
		opened, err := storage.NewFloppyDisk(filename, false)
		if err != nil {
			s.fail(ErrStateDisks, err)
			return
		}
		*disk = opened
	}
	digest := (*disk).Digest()
	saved := digest
	if s.bytes(saved[:]); s.err == nil && saved != digest {
		s.fail(ErrStateDisks, filename)
	}
	// A plain image has lost the tags the machine wrote
	tags := (*disk).Tags()
	s.value(reflect.ValueOf(&tags).Elem())
	if s.reading() && s.err == nil && copy((*disk).Tags(), tags) != len((*disk).Tags()) {
		s.fail(ErrStateDamaged, "the tags of "+filename)
	}
}

// page visits the page half printed. There is one from the first byte that
// gets to the printer.
func (s *stateWalker) page(p *printer) {
	var writer *imagewriter.ImageWriter
	if p != nil {
		writer, _ = p.out.(*imagewriter.ImageWriter)
	}
	if !s.flag(writer != nil) {
		return
	}
	if s.reading() {
		if p == nil {
			s.fail(ErrStateMachine, "the printer")
			return
		}
		if err := p.load(); err != nil {
			s.fail(err, "the printer")
			return
		}
		if writer, _ = p.out.(*imagewriter.ImageWriter); writer == nil {
			s.fail(ErrStateMachine, "the printer")
			return
		}
	}
	// The paper is an image, which is not all data
	err := writer.Page(func(pixels *[]uint8) {
		s.value(reflect.ValueOf(pixels).Elem())
	})
	if err != nil {
		s.fail(ErrStateDamaged, err)
	}
	s.value(reflect.ValueOf(writer))
}

func (s *stateWalker) walk(m *Mac) {
	s.diskettes(m)
	s.fields(reflect.ValueOf(m).Elem())
	s.page(m.printer)
}

// layout describes the types visited, for a state not to be read by a program
// that has them otherwise
func layout(w io.Writer, t reflect.Type, seen map[reflect.Type]bool) {
	fmt.Fprintf(w, "%v ", t)
	if seen[t] {
		return
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Array, reflect.Slice, reflect.Pointer:
		layout(w, t.Elem(), seen)
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if stateSkipped[t.String()+"."+f.Name] {
				continue
			}
			fmt.Fprintf(w, "%v ", f.Name)
			layout(w, f.Type, seen)
		}
	}
}

func layoutDigest() [sha256.Size]uint8 {
	h := sha256.New()
	seen := map[reflect.Type]bool{}
	for _, t := range []reflect.Type{reflect.TypeFor[Mac](), reflect.TypeFor[scsi.Disk](),
		reflect.TypeFor[scsi.Ensc](), reflect.TypeFor[storage.FloppyDisk](),
		reflect.TypeFor[imagewriter.ImageWriter]()} {
		layout(h, t, seen)
	}
	return [sha256.Size]uint8(h.Sum(nil))
}

// machineDigest is of what makes a machine another. The speed, the clipboard,
// the folder shared and the names of the files are not part of it.
func (m *Mac) machineDigest() [sha256.Size]uint8 {
	c := m.config
	h := sha256.New()
	fmt.Fprintf(h, "%v %v %v %v %v ", m.Name, len(m.mm.ram), m.printer != nil,
		c.AppleTalk != "", c.Ethernet != "")
	if m.printer != nil {
		fmt.Fprintf(h, "%v %v ", m.printer.name, m.printer.channel)
	}
	h.Write(m.mm.rom)
	return [sha256.Size]uint8(h.Sum(nil))
}

/*
settlePaste runs the machine until the paste going through it is over, if there
is one: it is some hundred cycles of a program of izmac's, with the registers
of the machine put aside. A paste still waiting is forgotten.
*/
func (m *Mac) settlePaste() {
	for m.clipboard != nil && m.clipboard.running {
		m.step()
	}
}

/*
SaveState writes the state of the machine, to go on from it with LoadState. The
diskettes are written back first. It is for a program that runs the machine
with RunFrames, between two calls; with Run going on it is SyncState.
*/
func (m *Mac) SaveState(w io.Writer) error {
	if !m.started {
		m.reset()
	}
	m.settlePaste()
	if err := m.FlushDiskettes(); err != nil {
		return err
	}

	// What goes out is mostly the memory, and it is wanted soon
	z, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	if err != nil {
		return err
	}
	out := bufio.NewWriterSize(z, 64*1024)
	s := &stateWalker{w: out}
	s.bytes([]uint8(stateMagic))
	for _, digest := range [][sha256.Size]uint8{layoutDigest(), m.machineDigest()} {
		s.bytes(digest[:])
	}
	s.number(uint64(time.Now().UnixNano()))
	s.number(uint64(m.startTime.UnixNano()))
	s.walk(m)
	return errors.Join(s.err, out.Flush(), z.Close())
}

/*
LoadState puts a machine that has just been made, with the same configuration,
where another was when it was saved: Run and RunFrames go on from there. It
returns when that was, for AdvanceClock to move the machine's time on. With an
error the machine is of no use, and another has to be made to start it from the
beginning.
*/
func (m *Mac) LoadState(r io.Reader) (time.Time, error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return time.Time{}, ErrStateDamaged
	}
	// Whole, to have its checksum looked at before anything is changed
	raw, err := io.ReadAll(z)
	if err != nil || !bytes.HasPrefix(raw, []uint8(stateMagic)) {
		return time.Time{}, ErrStateDamaged
	}
	s := &stateWalker{r: bytes.NewReader(raw[len(stateMagic):])}
	for _, is := range []struct {
		digest [sha256.Size]uint8
		err    error
	}{{layoutDigest(), ErrStateVersion}, {m.machineDigest(), ErrStateMachine}} {
		var saved [sha256.Size]uint8
		s.bytes(saved[:])
		if s.err == nil && saved != is.digest {
			return time.Time{}, is.err
		}
	}
	savedAt := time.Unix(0, int64(s.number(0)))
	startTime := time.Unix(0, int64(s.number(0)))
	s.walk(m)
	if s.err != nil {
		return time.Time{}, s.err
	}
	if s.r.Len() != 0 {
		return time.Time{}, ErrStateDamaged
	}

	begins := m.startTime
	m.startTime = startTime.In(begins.Location())
	m.goesOn = true
	// The file server has started at the time this machine was made, and its
	// time does not go back
	if behind := begins.Sub(m.machineTime()); behind > 0 {
		m.startTime = m.startTime.Add(behind)
	}
	return savedAt, nil
}

// SaveStateFile is SaveState to a file, which is there whole or as it was
func (m *Mac) SaveStateFile(filename string) error {
	part := filename + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	err = m.SaveState(f)
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(part, filename)
	}
	if err != nil {
		os.Remove(part)
	}
	return err
}

// LoadStateFile is LoadState from a file, with the time gone by since it was
// saved counted by the clock of the machine
func (m *Mac) LoadStateFile(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	at, err := m.LoadState(f)
	if err != nil {
		return err
	}
	m.AdvanceClock(time.Since(at))
	return nil
}

// lowTime is the low memory global with the seconds since 1904. The System
// reads the clock into it as it starts, and counts them there by itself after.
const lowTime = 0x020c

/*
AdvanceClock moves the time of the machine on by the time it has been stopped,
which the clock of a real one would have counted. Like SaveState it is not for
a machine with Run going on, which has SyncClock.
*/
func (m *Mac) AdvanceClock(by time.Duration) {
	seconds := uint32(by / time.Second)
	if by <= 0 || seconds == 0 {
		return
	}
	m.startTime = m.startTime.Add(by)
	m.rtc.Advance(seconds)
	if !m.mm.overlay && macintoshLowMemory(m.mm) {
		m.mm.pokeLong(lowTime, m.mm.peekLong(lowTime)+seconds)
	}
}
