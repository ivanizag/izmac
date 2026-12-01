package usernet

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

/*
The tests are a machine on the network: frames go in through SendFrame as the
machine would send them, and the frames delivered are read off a channel and
taken apart. The far ends are real sockets on the loopback of the host, which
the router's address reaches.
*/

var guestMac = mac{0x00, 0x00, 0x94, 0x49, 0x5a, 0x4d}

const waitFrame = 5 * time.Second

type testGuest struct {
	t       *testing.T
	n       *Network
	frames  chan []uint8
	address netip.Addr
}

// testHost is the system's host, but for the names, which it looks up in a
// table of its own
type testHost struct {
	systemHost
	names map[string][]net.IP
}

func (h *testHost) LookupIP(ctx context.Context, network string, host string) ([]net.IP, error) {
	if ips, ok := h.names[host]; ok {
		return ips, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func newTestGuest(t *testing.T) *testGuest {
	t.Helper()
	g := &testGuest{t: t, frames: make(chan []uint8, 1024), address: Guest}
	host := &testHost{names: map[string][]net.IP{
		"frogfind.com.": {net.ParseIP("93.184.216.34")},
	}}
	g.n = NewWithHost(func(frame []uint8) { g.frames <- frame }, host)
	t.Cleanup(func() { g.n.Close() })
	return g
}

// next waits for the next frame delivered to the machine
func (g *testGuest) next() []uint8 {
	g.t.Helper()
	select {
	case frame := <-g.frames:
		return frame
	case <-time.After(waitFrame):
		g.t.Fatal("no frame came to the machine")
		return nil
	}
}

// nextIPv4 waits for the next IPv4 packet of a protocol, skipping others
func (g *testGuest) nextIPv4(protocol uint8) ipv4Packet {
	g.t.Helper()
	for {
		frame := g.next()
		if binary.BigEndian.Uint16(frame[12:14]) != etherTypeIPv4 {
			continue
		}
		if !bytes.Equal(frame[0:6], guestMac[:]) || !bytes.Equal(frame[6:12], routerMac[:]) {
			g.t.Fatalf("a frame went from % x to % x", frame[6:12], frame[0:6])
		}
		p, ok := parseIPv4(frame[etherHeaderLength:])
		if !ok {
			g.t.Fatal("a packet came with a bad header")
		}
		if p.protocol == protocol {
			return p
		}
	}
}

func (g *testGuest) sendIPv4(destination netip.Addr, protocol uint8, payload []uint8) {
	packet := append(ipv4Header(1, g.address, destination, protocol, len(payload)), payload...)
	g.n.SendFrame(etherFrame(routerMac, guestMac, etherTypeIPv4, packet))
}

func TestTheRouterAnswersWhoHasItsAddress(t *testing.T) {
	g := newTestGuest(t)

	request := make([]uint8, 28)
	binary.BigEndian.PutUint16(request[0:2], 1)
	binary.BigEndian.PutUint16(request[2:4], etherTypeIPv4)
	request[4], request[5] = 6, 4
	binary.BigEndian.PutUint16(request[6:8], 1)
	copy(request[8:14], guestMac[:])
	copy(request[14:18], Guest.AsSlice())
	copy(request[24:28], Router.AsSlice())
	g.n.SendFrame(etherFrame(broadcastMac, guestMac, etherTypeARP, request))

	reply := g.next()
	if binary.BigEndian.Uint16(reply[12:14]) != etherTypeARP {
		t.Fatal("the answer was not ARP")
	}
	arp := reply[etherHeaderLength:]
	if binary.BigEndian.Uint16(arp[6:8]) != 2 || !bytes.Equal(arp[8:14], routerMac[:]) ||
		!bytes.Equal(arp[14:18], Router.AsSlice()) {
		t.Errorf("the answer is % x", arp)
	}
	if !bytes.Equal(reply[0:6], guestMac[:]) {
		t.Errorf("the answer went to % x", reply[0:6])
	}
}

func TestTheRouterAnswersAPing(t *testing.T) {
	g := newTestGuest(t)

	echo := []uint8{icmpEchoRequest, 0, 0, 0, 0x12, 0x34, 0, 7, 'p', 'i', 'n', 'g'}
	binary.BigEndian.PutUint16(echo[2:4], checksum(echo, 0))
	g.sendIPv4(Router, protocolICMP, echo)

	p := g.nextIPv4(protocolICMP)
	if p.source != Router || p.destination != Guest {
		t.Errorf("the answer went from %v to %v", p.source, p.destination)
	}
	if p.payload[0] != icmpEchoReply || checksum(p.payload, 0) != 0 ||
		!bytes.Equal(p.payload[4:], echo[4:]) {
		t.Errorf("the answer is % x", p.payload)
	}
}

// dnsQuery is a question for the addresses of a name
func dnsQuery(t *testing.T, name string, kind dnsmessage.Type) []uint8 {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 0x4242, RecursionDesired: true})
	_ = b.StartQuestions()
	_ = b.Question(dnsmessage.Question{
		Name: dnsmessage.MustNewName(name), Type: kind, Class: dnsmessage.ClassINET})
	query, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return query
}

func (g *testGuest) askDNS(name string, kind dnsmessage.Type) (dnsmessage.Header, []dnsmessage.Resource) {
	g.t.Helper()
	guestPort := netip.AddrPortFrom(g.address, 40000)
	server := netip.AddrPortFrom(NameServer, dnsPort)
	g.sendIPv4(NameServer, protocolUDP, udpSegment(guestPort, server, dnsQuery(g.t, name, kind)))

	p := g.nextIPv4(protocolUDP)
	if !transportChecksumOK(p) {
		g.t.Fatal("the answer has a bad checksum")
	}
	if binary.BigEndian.Uint16(p.payload[0:2]) != dnsPort || binary.BigEndian.Uint16(p.payload[2:4]) != 40000 {
		g.t.Fatalf("the answer came on the ports % x", p.payload[0:4])
	}
	var parser dnsmessage.Parser
	header, err := parser.Start(p.payload[udpHeaderLength:])
	if err != nil {
		g.t.Fatal(err)
	}
	_ = parser.SkipAllQuestions()
	answers, _ := parser.AllAnswers()
	return header, answers
}

func TestTheNameServerAnswersWithTheHostsResolver(t *testing.T) {
	g := newTestGuest(t)

	header, answers := g.askDNS("frogfind.com.", dnsmessage.TypeA)
	if header.ID != 0x4242 || header.RCode != dnsmessage.RCodeSuccess || len(answers) != 1 {
		t.Fatalf("the answer is %+v with %v answers", header, len(answers))
	}
	a, ok := answers[0].Body.(*dnsmessage.AResource)
	if !ok || a.A != [4]uint8{93, 184, 216, 34} {
		t.Errorf("the answer is %v", answers[0].Body)
	}

	header, _ = g.askDNS("nowhere.invalid.", dnsmessage.TypeA)
	if header.RCode != dnsmessage.RCodeNameError {
		t.Errorf("a name that is not there answered %v", header.RCode)
	}

	header, answers = g.askDNS("frogfind.com.", dnsmessage.TypeAAAA)
	if header.RCode != dnsmessage.RCodeSuccess || len(answers) != 0 {
		t.Errorf("a question for IPv6 answered %v with %v answers", header.RCode, len(answers))
	}
}

// A datagram to the router's address reaches the host's loopback, and the
// answer comes back from the router's address
func TestUDPReachesTheHost(t *testing.T) {
	g := newTestGuest(t)

	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	go func() {
		buffer := make([]uint8, 1500)
		length, from, err := server.ReadFromUDP(buffer)
		if err == nil {
			server.WriteToUDP(bytes.ToUpper(buffer[:length]), from)
		}
	}()

	port := uint16(server.LocalAddr().(*net.UDPAddr).Port)
	guestPort := netip.AddrPortFrom(g.address, 41000)
	remote := netip.AddrPortFrom(Router, port)
	g.sendIPv4(Router, protocolUDP, udpSegment(guestPort, remote, []uint8("hello")))

	p := g.nextIPv4(protocolUDP)
	if p.source != Router || !transportChecksumOK(p) {
		t.Fatalf("the answer came from %v", p.source)
	}
	if got := string(p.payload[udpHeaderLength:]); got != "HELLO" {
		t.Errorf("the answer is %q", got)
	}
}

/*
guestTCP is the machine's end of a connection, as small as the tests need: it
opens, sends and acknowledges in order, and closes.
*/
type guestTCP struct {
	g      *testGuest
	local  netip.AddrPort
	remote netip.AddrPort
	seq    uint32
	ack    uint32
	window uint16
}

func (c *guestTCP) send(flags uint8, payload []uint8) {
	s := tcpSegment{
		sourcePort:      c.local.Port(),
		destinationPort: c.remote.Port(),
		seq:             c.seq,
		ack:             c.ack,
		flags:           flags,
		window:          c.window,
		payload:         payload,
	}
	if flags&tcpSyn != 0 {
		s.mss = 1460
	}
	c.g.sendIPv4(c.remote.Addr(), protocolTCP, s.build(c.local.Addr(), c.remote.Addr()))
}

func (c *guestTCP) receive() tcpSegment {
	c.g.t.Helper()
	p := c.g.nextIPv4(protocolTCP)
	if !transportChecksumOK(p) {
		c.g.t.Fatal("a segment came with a bad checksum")
	}
	s, ok := parseTCP(p.payload)
	if !ok {
		c.g.t.Fatal("a segment came that does not parse")
	}
	return s
}

func dialGuest(t *testing.T, g *testGuest, port uint16) (*guestTCP, tcpSegment) {
	t.Helper()
	c := &guestTCP{
		g:      g,
		local:  netip.AddrPortFrom(g.address, 42000),
		remote: netip.AddrPortFrom(Router, port),
		seq:    1000,
		window: 8192,
	}
	c.send(tcpSyn, nil)
	return c, c.receive()
}

func listen(t *testing.T) (net.Listener, uint16) {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l, uint16(l.Addr().(*net.TCPAddr).Port)
}

/*
A connection to the router's address reaches a server on the host's loopback:
the handshake, the machine's bytes to the server, the server's back, and the
two closings.
*/
func TestTCPReachesTheHost(t *testing.T) {
	g := newTestGuest(t)
	l, port := listen(t)

	served := make(chan string, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		request, _ := io.ReadAll(conn)
		served <- string(request)
	}()

	c, synAck := dialGuest(t, g, port)
	if synAck.flags != tcpSyn|tcpAck || synAck.ack != 1001 || synAck.mss != ourMss {
		t.Fatalf("the handshake answered flags $%02x ack %v mss %v", synAck.flags, synAck.ack, synAck.mss)
	}
	c.seq = 1001
	c.ack = synAck.seq + 1
	c.send(tcpAck, nil)

	c.send(tcpAck|tcpPsh, []uint8("GET / HTTP/1.0\r\n\r\n"))
	c.seq += 18
	ack := c.receive()
	if ack.ack != c.seq {
		t.Errorf("the data was acknowledged to %v, wanted %v", ack.ack, c.seq)
	}

	c.send(tcpAck|tcpFin, nil)
	c.seq++
	if fin := c.receive(); fin.ack != c.seq {
		t.Errorf("the FIN was acknowledged to %v, wanted %v", fin.ack, c.seq)
	}

	select {
	case request := <-served:
		if request != "GET / HTTP/1.0\r\n\r\n" {
			t.Errorf("the server got %q", request)
		}
	case <-time.After(waitFrame):
		t.Fatal("the server never got to the end of the request")
	}

	// The server closed after reading, which comes as a FIN
	fin := c.receive()
	if fin.flags&tcpFin == 0 {
		t.Fatalf("the server closing came as flags $%02x", fin.flags)
	}
	c.ack = fin.seq + 1
	c.send(tcpAck, nil)
}

// What the server sends arrives in order, in segments of the machine's
// size, and all of it once acknowledged as it comes
func TestTCPBringsTheServersData(t *testing.T) {
	g := newTestGuest(t)
	l, port := listen(t)

	body := make([]uint8, 40000)
	for i := range body {
		body[i] = uint8(i * 13)
	}
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		conn.Write(body)
		conn.Close()
	}()

	c, synAck := dialGuest(t, g, port)
	c.seq = 1001
	c.ack = synAck.seq + 1
	c.send(tcpAck, nil)

	var got []uint8
	for {
		s := c.receive()
		if len(s.payload) > 1460 {
			t.Fatalf("a segment of %v bytes, more than the machine's size", len(s.payload))
		}
		if s.seq == c.ack {
			got = append(got, s.payload...)
			c.ack += uint32(len(s.payload))
			if s.flags&tcpFin != 0 {
				c.ack++
				c.send(tcpAck, nil)
				break
			}
		}
		c.send(tcpAck, nil)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("%v bytes arrived, wanted the %v sent", len(got), len(body))
	}
}

// A segment lost on its way to the machine is sent again
func TestALostSegmentIsSentAgain(t *testing.T) {
	g := newTestGuest(t)
	l, port := listen(t)

	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		conn.Write([]uint8("first"))
		time.Sleep(3 * time.Second)
		conn.Close()
	}()

	c, synAck := dialGuest(t, g, port)
	c.seq = 1001
	c.ack = synAck.seq + 1
	c.send(tcpAck, nil)

	lost := c.receive()
	if string(lost.payload) != "first" {
		t.Fatalf("the first segment carried %q", lost.payload)
	}
	// Not acknowledged: it comes again after the retransmission time
	again := c.receive()
	if again.seq != lost.seq || string(again.payload) != "first" {
		t.Errorf("what came again is %q at %v", again.payload, again.seq)
	}
}

// A connection to somewhere the host cannot connect to is reset
func TestAConnectionRefusedIsReset(t *testing.T) {
	g := newTestGuest(t)
	l, port := listen(t)
	l.Close()

	_, answer := dialGuest(t, g, port)
	if answer.flags&tcpRst == 0 || answer.ack != 1001 {
		t.Errorf("a refused connection answered flags $%02x ack %v", answer.flags, answer.ack)
	}
}

// A segment for no connection is answered with a reset
func TestASegmentOfNoConnectionIsReset(t *testing.T) {
	g := newTestGuest(t)
	c := &guestTCP{g: g, local: netip.AddrPortFrom(g.address, 43000),
		remote: netip.AddrPortFrom(Router, 80), seq: 5, ack: 77, window: 100}
	c.send(tcpAck, []uint8("x"))

	reset := c.receive()
	if reset.flags&tcpRst == 0 || reset.seq != 77 {
		t.Errorf("the answer is flags $%02x seq %v", reset.flags, reset.seq)
	}
}
