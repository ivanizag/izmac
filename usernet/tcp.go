package usernet

import (
	"context"
	"math/rand/v2"
	"net"
	"sync/atomic"
	"time"
)

/*
TCP. A connection the machine opens is ended here, by a small TCP of the
network's own, and opened again from the host to where the machine wanted to
go; the bytes are then passed from one to the other. The machine is only told
the connection is open, with the SYN and ACK, once the host's is, and a host
that cannot connect has the machine's attempt reset.

What it does is only what a peer on the other end of an Ethernet needs: the
bytes in order both ways, each side's window respected, retransmission when
an acknowledgement does not come, and the closing, either way round. There is
no congestion control beyond a cap on what is in flight, there being nothing
between the two but a frame queue, and no options but the segment size.
*/

type tcpState int

const (
	// The host's connection is being opened, the machine has sent its SYN
	tcpDialing tcpState = iota
	// The SYN and ACK has gone, the machine's ACK of it has not come
	tcpSynReceived
	tcpEstablished
	tcpClosed
)

const (
	// ourMss is the segment size the machine is told it can send, which an
	// Ethernet frame takes
	ourMss = 1460
	// defaultMss is what the machine is taken to accept if it does not say
	defaultMss = 536

	// receiveWindow is the most the machine may send ahead of what the host
	// has taken, and sendBufferLimit how much of the host's data is held
	// before reading more of it is put off
	receiveWindow   = 16 * 1024
	sendBufferLimit = 64 * 1024

	// maxInFlight is the most sent to the machine and not acknowledged,
	// which keeps a burst within what its adapter's ring can hold
	maxInFlight = 12 * 1024

	initialRTO = time.Second
	maxRTO     = 16 * time.Second
	maxRetries = 10

	dialTimeout = 15 * time.Second
)

type tcpConn struct {
	n     *Network
	key   flowKey
	state tcpState
	host  net.Conn

	// The machine's side: the next byte expected from it, and whether its
	// FIN has arrived
	rcvNxt   uint32
	guestFin bool

	// Ours: the first byte, the first not acknowledged and the next to
	// send, the host's data from the first not acknowledged on, and the
	// window the machine last gave and where it starts
	isn         uint32
	sndUna      uint32
	sndNxt      uint32
	sendBuf     []uint8
	guestWindow uint32
	windowBase  uint32
	guestMss    int
	hostEOF     bool
	finSent     bool
	finAcked    bool

	rto          time.Duration
	retransmitAt time.Time
	retries      int

	// toHost carries the machine's bytes to the goroutine writing them,
	// and queued is how many of them it has yet to write
	toHost     chan []uint8
	queued     atomic.Int64
	lastWindow uint16

	// readMore lets the goroutine reading the host read again, and stop
	// tells both goroutines the connection is gone
	readMore chan struct{}
	stop     chan struct{}
}

// Sequence numbers wrap, and compare by their difference
func seqLT(a, b uint32) bool { return int32(a-b) < 0 }
func seqLE(a, b uint32) bool { return int32(a-b) <= 0 }

func (n *Network) handleTCP(p ipv4Packet) {
	if !transportChecksumOK(p) {
		return
	}
	s, ok := parseTCP(p.payload)
	if !ok {
		return
	}
	key := flowKey{
		guest:  addrPort(p.source, s.sourcePort),
		remote: addrPort(p.destination, s.destinationPort),
	}

	c := n.tcp[key]
	if c == nil {
		switch {
		case s.flags&tcpRst != 0:
		case s.flags&tcpSyn != 0 && s.flags&tcpAck == 0:
			n.openTCP(key, s)
		default:
			n.resetSegment(key, s)
		}
		return
	}
	c.segment(s)
}

/*
resetSegment answers a segment that belongs to no connection with a reset, as
RFC 793 has it: from where the segment acknowledged if it did, and otherwise
acknowledging it.
*/
func (n *Network) resetSegment(key flowKey, s tcpSegment) {
	reply := tcpSegment{sourcePort: key.remote.Port(), destinationPort: key.guest.Port()}
	if s.flags&tcpAck != 0 {
		reply.seq = s.ack
		reply.flags = tcpRst
	} else {
		length := uint32(len(s.payload))
		if s.flags&tcpSyn != 0 {
			length++
		}
		if s.flags&tcpFin != 0 {
			length++
		}
		reply.ack = s.seq + length
		reply.flags = tcpRst | tcpAck
	}
	n.sendIPv4(key.remote.Addr(), key.guest.Addr(), protocolTCP,
		reply.build(key.remote.Addr(), key.guest.Addr()))
}

// openTCP starts a connection the machine asked for, opening the host's
func (n *Network) openTCP(key flowKey, s tcpSegment) {
	if !reachable(key.remote.Addr()) {
		n.resetSegment(key, s)
		return
	}

	mss := int(s.mss)
	if mss == 0 {
		mss = defaultMss
	}
	c := &tcpConn{
		n:           n,
		key:         key,
		state:       tcpDialing,
		rcvNxt:      s.seq + 1,
		isn:         rand.Uint32(),
		guestWindow: uint32(s.window),
		guestMss:    min(mss, ourMss),
		rto:         initialRTO,
		toHost:      make(chan []uint8, 1024),
		readMore:    make(chan struct{}, 1),
		stop:        make(chan struct{}),
	}
	n.tcp[key] = c

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
		conn, err := n.host.Dial(ctx, "tcp4", hostAddress(key.remote).String())
		cancel()
		if !n.post(func() { c.dialed(conn, err) }) && conn != nil {
			conn.Close()
		}
	}()
}

// dialed is the host's connection open, or not
func (c *tcpConn) dialed(conn net.Conn, err error) {
	if c.state != tcpDialing {
		if conn != nil {
			conn.Close()
		}
		return
	}
	if err != nil {
		c.send(tcpRst|tcpAck, 0, nil, false)
		c.remove()
		return
	}

	c.host = conn
	c.state = tcpSynReceived
	c.sndUna = c.isn
	c.sndNxt = c.isn + 1
	c.send(tcpSyn|tcpAck, c.isn, nil, true)
	c.retransmitAt = c.n.now().Add(c.rto)

	go c.writeHost()
	go c.readHost()
	c.allowRead()
}

// segment handles a segment of the machine's on this connection
func (c *tcpConn) segment(s tcpSegment) {
	now := c.n.now()

	if s.flags&tcpRst != 0 {
		c.remove()
		return
	}
	if s.flags&tcpSyn != 0 {
		// The machine sending its SYN again: our SYN and ACK went missing
		if c.state == tcpSynReceived {
			c.send(tcpSyn|tcpAck, c.isn, nil, true)
		}
		return
	}
	if c.state == tcpDialing || s.flags&tcpAck == 0 {
		return
	}

	if c.state == tcpSynReceived {
		if s.ack != c.isn+1 {
			c.n.resetSegment(c.key, s)
			return
		}
		c.state = tcpEstablished
		c.sndUna = s.ack
		c.windowBase = s.ack
		c.guestWindow = uint32(s.window)
		c.retransmitAt = time.Time{}
		c.retries = 0
		c.rto = initialRTO
	}

	c.acknowledged(s, now)
	c.received(s)
	c.trySend(now)
	c.finishIfDone()
}

// acknowledged takes the acknowledgement and the window of a segment
func (c *tcpConn) acknowledged(s tcpSegment, now time.Time) {
	if seqLT(c.sndUna, s.ack) && seqLE(s.ack, c.sndNxt) {
		acked := int(s.ack - c.sndUna)
		if acked > len(c.sendBuf) {
			// The FIN, which takes a sequence number of its own
			c.sendBuf = c.sendBuf[:0]
			c.finAcked = true
		} else {
			c.sendBuf = c.sendBuf[acked:]
		}
		c.sndUna = s.ack
		c.retries = 0
		c.rto = initialRTO
		c.retransmitAt = time.Time{}
		if c.sndNxt != c.sndUna {
			c.retransmitAt = now.Add(c.rto)
		}
		c.allowRead()
	}
	if seqLE(c.sndUna, s.ack) && seqLE(s.ack, c.sndNxt) {
		c.windowBase = s.ack
		c.guestWindow = uint32(s.window)
	}
}

/*
received takes the data and the FIN of a segment. Only what comes in order is
kept: what was seen already is trimmed off, and a segment from further ahead
is dropped and answered with the acknowledgement of what was expected, which
brings the machine back to it.
*/
func (c *tcpConn) received(s tcpSegment) {
	payload := s.payload
	fin := s.flags&tcpFin != 0
	if len(payload) == 0 && !fin {
		return
	}
	if c.guestFin {
		c.send(tcpAck, c.sndNxt, nil, false)
		return
	}

	seq := s.seq
	if seqLT(seq, c.rcvNxt) {
		old := int(c.rcvNxt - seq)
		if old > len(payload) {
			c.send(tcpAck, c.sndNxt, nil, false)
			return
		}
		payload = payload[old:]
		seq = c.rcvNxt
	}
	if seq != c.rcvNxt {
		c.send(tcpAck, c.sndNxt, nil, false)
		return
	}

	if len(payload) > 0 {
		select {
		case c.toHost <- append([]uint8(nil), payload...):
			c.queued.Add(int64(len(payload)))
			c.rcvNxt += uint32(len(payload))
		default:
			// The writer is far behind; the machine sends it again
			fin = false
		}
	}
	if fin {
		c.rcvNxt++
		c.guestFin = true
		close(c.toHost)
	}
	c.send(tcpAck, c.sndNxt, nil, false)
}

// fromHost takes what the host's connection brought
func (c *tcpConn) fromHost(data []uint8) {
	if c.state == tcpClosed {
		return
	}
	c.sendBuf = append(c.sendBuf, data...)
	c.trySend(c.n.now())
	c.allowRead()
}

// hostClosed is the host's connection at its end, which the machine is told
// with a FIN once it has everything before it
func (c *tcpConn) hostClosed() {
	if c.state == tcpClosed {
		return
	}
	c.hostEOF = true
	c.trySend(c.n.now())
	c.finishIfDone()
}

// allowRead lets the reader of the host go on while there is room for more
func (c *tcpConn) allowRead() {
	if len(c.sendBuf) < sendBufferLimit {
		select {
		case c.readMore <- struct{}{}:
		default:
		}
	}
}

/*
trySend sends what of the host's data the machine has room for, and the FIN
once the host has closed and everything before it has gone.
*/
func (c *tcpConn) trySend(now time.Time) {
	if c.state != tcpEstablished || c.finSent {
		return
	}

	for {
		inFlight := int(c.sndNxt - c.sndUna)
		unsent := len(c.sendBuf) - inFlight
		room := int(int32(c.windowBase + c.guestWindow - c.sndNxt))
		size := min(unsent, c.guestMss, room, maxInFlight-inFlight)
		if size <= 0 {
			break
		}
		c.send(tcpAck|tcpPsh, c.sndNxt, c.sendBuf[inFlight:inFlight+size], false)
		c.sndNxt += uint32(size)
		if c.retransmitAt.IsZero() {
			c.retransmitAt = now.Add(c.rto)
		}
	}

	if c.hostEOF && int(c.sndNxt-c.sndUna) == len(c.sendBuf) {
		c.send(tcpFin|tcpAck, c.sndNxt, nil, false)
		c.sndNxt++
		c.finSent = true
		if c.retransmitAt.IsZero() {
			c.retransmitAt = now.Add(c.rto)
		}
	}

	// Data waiting on a window of nothing: the timer probes it
	if c.retransmitAt.IsZero() && len(c.sendBuf) > int(c.sndNxt-c.sndUna) {
		c.retransmitAt = now.Add(c.rto)
	}
}

/*
tick runs the timer of the connection. What is not acknowledged in time is
sent again from the first byte not acknowledged, after a wait twice as long
each time, until the connection is given up on. A window shut with data
waiting is probed with a byte beyond it, which the machine answers with its
window as it is now.
*/
func (c *tcpConn) tick(now time.Time) {
	c.updateWindow()

	if c.retransmitAt.IsZero() || now.Before(c.retransmitAt) {
		return
	}
	c.retries++
	if c.retries > maxRetries {
		c.send(tcpRst|tcpAck, c.sndNxt, nil, false)
		c.remove()
		return
	}
	c.rto = min(c.rto*2, maxRTO)
	c.retransmitAt = time.Time{}

	switch c.state {
	case tcpSynReceived:
		c.send(tcpSyn|tcpAck, c.isn, nil, true)
		c.retransmitAt = now.Add(c.rto)
	case tcpEstablished:
		if c.finAcked {
			return
		}
		c.sndNxt = c.sndUna
		c.finSent = false
		c.trySend(now)
		if c.sndNxt == c.sndUna && len(c.sendBuf) > 0 {
			c.send(tcpAck, c.sndNxt, c.sendBuf[:1], false)
			c.sndNxt++
			c.retransmitAt = now.Add(c.rto)
		}
	}
}

// updateWindow tells the machine the window has opened again once the host
// has taken enough of what was queued for it
func (c *tcpConn) updateWindow() {
	if c.state != tcpEstablished || c.guestFin {
		return
	}
	if c.lastWindow < receiveWindow/2 && c.window() >= receiveWindow/2 {
		c.send(tcpAck, c.sndNxt, nil, false)
	}
}

// window is how much more the machine may send
func (c *tcpConn) window() uint16 {
	return uint16(max(0, receiveWindow-c.queued.Load()))
}

// finishIfDone drops a connection both sides have closed
func (c *tcpConn) finishIfDone() {
	if c.guestFin && c.finAcked {
		c.remove()
	}
}

// send sends a segment to the machine, acknowledging what has arrived
func (c *tcpConn) send(flags uint8, seq uint32, payload []uint8, withMss bool) {
	s := tcpSegment{
		sourcePort:      c.key.remote.Port(),
		destinationPort: c.key.guest.Port(),
		seq:             seq,
		flags:           flags,
		payload:         payload,
	}
	if flags&tcpAck != 0 {
		s.ack = c.rcvNxt
	}
	if flags&tcpRst == 0 {
		s.window = c.window()
		c.lastWindow = s.window
	}
	if withMss {
		s.mss = ourMss
	}
	remote := c.key.remote.Addr()
	c.n.sendIPv4(remote, c.key.guest.Addr(), protocolTCP, s.build(remote, c.key.guest.Addr()))
}

// remove forgets the connection and closes the host's
func (c *tcpConn) remove() {
	if c.state == tcpClosed {
		return
	}
	c.state = tcpClosed
	delete(c.n.tcp, c.key)
	c.closeHost()
}

func (c *tcpConn) closeHost() {
	select {
	case <-c.stop:
	default:
		close(c.stop)
	}
	if c.host != nil {
		c.host.Close()
	}
}

// writeHost writes the machine's bytes to the host, and closes the host's
// side for writing after the last of them
func (c *tcpConn) writeHost() {
	for {
		select {
		case data, open := <-c.toHost:
			if !open {
				if half, ok := c.host.(interface{ CloseWrite() error }); ok {
					_ = half.CloseWrite()
				}
				return
			}
			_, err := c.host.Write(data)
			c.queued.Add(-int64(len(data)))
			if err != nil {
				c.n.post(func() {
					if c.state != tcpClosed {
						c.send(tcpRst|tcpAck, c.sndNxt, nil, false)
						c.remove()
					}
				})
				return
			}
		case <-c.stop:
			return
		}
	}
}

// readHost reads the host's connection, a buffer at a time, waiting to be
// let to read again after each
func (c *tcpConn) readHost() {
	buffer := make([]uint8, 16*1024)
	for {
		select {
		case <-c.readMore:
		case <-c.stop:
			return
		}
		length, err := c.host.Read(buffer)
		if length > 0 {
			data := append([]uint8(nil), buffer[:length]...)
			if !c.n.post(func() { c.fromHost(data) }) {
				return
			}
		} else {
			// Nothing read: there is room still, so read again
			select {
			case c.readMore <- struct{}{}:
			default:
			}
		}
		if err != nil {
			c.n.post(c.hostClosed)
			return
		}
	}
}
