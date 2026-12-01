/*
Package usernet is a network of izmac's own for the Ethernet adapter of the
machine: a router at 10.0.2.2 with a name server at 10.0.2.3, the addresses
QEMU's user networking uses, that takes what the machine sends and carries it
out through the ordinary sockets of the host, with no privileges and nothing
to set up.

	TCP     each connection the machine opens is ended here and opened again
	        from the host, and the two are joined
	UDP     each conversation goes out of a socket of the host's
	DNS     the questions to 10.0.2.3 are answered with the host's resolver
	ICMP    the router answers pings, and pings further out go through the
	        unprivileged ping sockets where the host has them

The address of the router stands for the host itself, so the machine reaches
what the host serves on its loopback through 10.0.2.2. Nothing reaches the
machine from outside unless it asked for it.

Everything happens on one goroutine, which owns all the state: the frames of
the machine, what the sockets of the host bring and the ticks of a timer all
arrive on channels. The sockets of the host are read and written by
goroutines of their own, so that a slow peer never holds the rest up.
*/
package usernet

import (
	"context"
	"encoding/binary"
	"net"
	"net/netip"
	"sync"
	"time"
)

var (
	// Router is the address of the router, which stands for the host
	Router = netip.MustParseAddr("10.0.2.2")
	// NameServer is the address the questions of the DNS go to
	NameServer = netip.MustParseAddr("10.0.2.3")
	// Guest is the address the machine is expected to take, though any in
	// the network works
	Guest = netip.MustParseAddr("10.0.2.15")

	subnet = netip.MustParsePrefix("10.0.2.0/24")

	hostLoopback = netip.MustParseAddr("127.0.0.1")

	// routerMac is the Ethernet address of the router, QEMU's
	routerMac = mac{0x52, 0x55, 0x0a, 0x00, 0x02, 0x02}
)

const (
	// tickInterval is how often the timers of the connections are looked at
	tickInterval = 50 * time.Millisecond

	// frameQueue is how many frames of the machine can wait to be handled
	frameQueue = 256
)

/*
Host is what the network needs of the host: to open connections and to look
names up. The tests give it one of their own.
*/
type Host interface {
	Dial(ctx context.Context, network string, address string) (net.Conn, error)
	LookupIP(ctx context.Context, network string, host string) ([]net.IP, error)
}

// systemHost is the host as it is
type systemHost struct {
	dialer net.Dialer
}

func (h *systemHost) Dial(ctx context.Context, network string, address string) (net.Conn, error) {
	return h.dialer.DialContext(ctx, network, address)
}

func (h *systemHost) LookupIP(ctx context.Context, network string, host string) ([]net.IP, error) {
	return net.DefaultResolver.LookupIP(ctx, network, host)
}

/*
Network is the router and everything behind it. The machine's frames go in
with SendFrame, and the ones for the machine come out of the function it was
made with.
*/
type Network struct {
	deliver func([]uint8)
	host    Host

	frames chan []uint8
	events chan func()
	done   chan struct{}
	closed sync.Once
	wait   sync.WaitGroup

	// guestMac is the Ethernet address of the machine, learned from what it
	// sends, and nothing is sent to it until it is known
	guestMac   mac
	guestKnown bool

	ipID uint16

	tcp map[flowKey]*tcpConn
	udp map[flowKey]*udpFlow

	now func() time.Time
}

/*
flowKey names a conversation by its two ends: the machine's address and port,
and the address and port it is talking to.
*/
type flowKey struct {
	guest  netip.AddrPort
	remote netip.AddrPort
}

// New starts a network that hands the frames for the machine to deliver
func New(deliver func([]uint8)) *Network {
	return NewWithHost(deliver, &systemHost{})
}

// NewWithHost starts a network on a host of the caller's
func NewWithHost(deliver func([]uint8), host Host) *Network {
	n := &Network{
		deliver: deliver,
		host:    host,
		frames:  make(chan []uint8, frameQueue),
		events:  make(chan func(), frameQueue),
		done:    make(chan struct{}),
		tcp:     map[flowKey]*tcpConn{},
		udp:     map[flowKey]*udpFlow{},
		now:     time.Now,
	}
	n.wait.Add(1)
	go n.run()
	return n
}

/*
SendFrame takes a frame the machine sent. It never waits: it is called from
the emulation, and a frame that finds the queue full is dropped, as a busy
router drops it.
*/
func (n *Network) SendFrame(frame []uint8) {
	select {
	case n.frames <- frame:
	default:
	}
}

// Close stops the network and closes every socket it had open
func (n *Network) Close() error {
	n.closed.Do(func() { close(n.done) })
	n.wait.Wait()
	return nil
}

/*
post hands the loop something to do from another goroutine, and says whether
it was taken: once the network is closed nothing is.
*/
func (n *Network) post(event func()) bool {
	select {
	case n.events <- event:
		return true
	case <-n.done:
		return false
	}
}

func (n *Network) run() {
	defer n.wait.Done()
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case frame := <-n.frames:
			n.handleFrame(frame)
		case event := <-n.events:
			event()
		case <-ticker.C:
			n.tick()
		case <-n.done:
			n.shutdown()
			return
		}
	}
}

// tick runs the timers: retransmissions, and conversations gone quiet
func (n *Network) tick() {
	now := n.now()
	for _, c := range n.tcp {
		c.tick(now)
	}
	for key, f := range n.udp {
		if now.Sub(f.lastUsed) > udpIdleTimeout {
			f.close()
			delete(n.udp, key)
		}
	}
}

func (n *Network) shutdown() {
	for _, c := range n.tcp {
		c.closeHost()
	}
	for _, f := range n.udp {
		f.close()
	}
}

func (n *Network) handleFrame(frame []uint8) {
	if len(frame) < etherHeaderLength {
		return
	}
	var destination, source mac
	copy(destination[:], frame[0:6])
	copy(source[:], frame[6:12])
	if destination != routerMac && destination != broadcastMac {
		return
	}
	if source[0]&1 == 0 {
		n.guestMac = source
		n.guestKnown = true
	}

	payload := frame[etherHeaderLength:]
	switch binary.BigEndian.Uint16(frame[12:14]) {
	case etherTypeARP:
		n.handleARP(payload)
	case etherTypeIPv4:
		if p, ok := parseIPv4(payload); ok {
			n.handleIPv4(p)
		}
	}
}

/*
handleARP answers the machine asking who has an address of the network that
is not its own: the router, the name server, and anything else, all of which
are behind the router.
*/
func (n *Network) handleARP(data []uint8) {
	const arpLength = 28
	if len(data) < arpLength {
		return
	}
	hardware := binary.BigEndian.Uint16(data[0:2])
	protocol := binary.BigEndian.Uint16(data[2:4])
	operation := binary.BigEndian.Uint16(data[6:8])
	if hardware != 1 || protocol != etherTypeIPv4 || data[4] != 6 || data[5] != 4 || operation != 1 {
		return
	}

	var senderMac mac
	copy(senderMac[:], data[8:14])
	senderIP := netip.AddrFrom4([4]uint8(data[14:18]))
	targetIP := netip.AddrFrom4([4]uint8(data[24:28]))
	if !subnet.Contains(targetIP) || targetIP == senderIP {
		return
	}

	reply := make([]uint8, arpLength)
	binary.BigEndian.PutUint16(reply[0:2], 1)
	binary.BigEndian.PutUint16(reply[2:4], etherTypeIPv4)
	reply[4], reply[5] = 6, 4
	binary.BigEndian.PutUint16(reply[6:8], 2)
	copy(reply[8:14], routerMac[:])
	t := targetIP.As4()
	copy(reply[14:18], t[:])
	copy(reply[18:24], senderMac[:])
	s := senderIP.As4()
	copy(reply[24:28], s[:])

	n.deliver(etherFrame(senderMac, routerMac, etherTypeARP, reply))
}

func (n *Network) handleIPv4(p ipv4Packet) {
	if !subnet.Contains(p.source) {
		return
	}
	switch p.protocol {
	case protocolICMP:
		n.handleICMP(p)
	case protocolUDP:
		n.handleUDP(p)
	case protocolTCP:
		n.handleTCP(p)
	}
}

// sendIPv4 sends a packet to the machine
func (n *Network) sendIPv4(source netip.Addr, destination netip.Addr, protocol uint8, payload []uint8) {
	if !n.guestKnown {
		return
	}
	n.ipID++
	packet := append(ipv4Header(n.ipID, source, destination, protocol, len(payload)), payload...)
	n.deliver(etherFrame(n.guestMac, routerMac, etherTypeIPv4, packet))
}

/*
hostAddress is where on the host's side a conversation goes: where the machine
sent it, but for the router, which is the host itself.
*/
func hostAddress(remote netip.AddrPort) netip.AddrPort {
	if remote.Addr() == Router {
		return netip.AddrPortFrom(hostLoopback, remote.Port())
	}
	return remote
}

/*
reachable tells if an address is one the machine can be connected to through
the host: the router, which is the host, or an address outside the network
that is not a broadcast, a multicast or the like. The rest of the network is
nobody.
*/
func reachable(address netip.Addr) bool {
	if address == Router {
		return true
	}
	return !subnet.Contains(address) && address.IsGlobalUnicast()
}

func addrPort(address netip.Addr, port uint16) netip.AddrPort {
	return netip.AddrPortFrom(address, port)
}
