package usernet

import (
	"context"
	"encoding/binary"
	"net"
	"net/netip"
	"time"
)

/*
UDP. Each conversation of the machine, a port of its talking to an address and
port, goes out of a socket of the host's own, and what comes back to that
socket goes to the machine as if from where it was sent. A conversation quiet
for a minute is closed.
*/

const (
	udpIdleTimeout = time.Minute
	dnsPort        = 53
)

type udpFlow struct {
	conn     net.Conn
	lastUsed time.Time
}

func (f *udpFlow) close() {
	f.conn.Close()
}

func (n *Network) handleUDP(p ipv4Packet) {
	data := p.payload
	if len(data) < udpHeaderLength {
		return
	}
	length := int(binary.BigEndian.Uint16(data[4:6]))
	if length < udpHeaderLength || length > len(data) {
		return
	}
	if binary.BigEndian.Uint16(data[6:8]) != 0 && !transportChecksumOK(ipv4Packet{
		source: p.source, destination: p.destination, protocol: p.protocol, payload: data[:length]}) {
		return
	}

	guest := netip.AddrPortFrom(p.source, binary.BigEndian.Uint16(data[0:2]))
	remote := netip.AddrPortFrom(p.destination, binary.BigEndian.Uint16(data[2:4]))
	payload := append([]uint8(nil), data[udpHeaderLength:length]...)

	if remote.Addr() == NameServer {
		if remote.Port() == dnsPort {
			n.answerDNS(guest, remote, payload)
		}
		return
	}
	if !reachable(remote.Addr()) {
		return
	}

	key := flowKey{guest: guest, remote: remote}
	if f, ok := n.udp[key]; ok {
		f.lastUsed = n.now()
		_, _ = f.conn.Write(payload)
		return
	}

	// The socket is opened on a goroutine of its own, as opening one can
	// take a while on some hosts, and the datagram goes once it is open
	go func() {
		conn, err := n.host.Dial(context.Background(), "udp4", hostAddress(remote).String())
		if err != nil {
			return
		}
		if !n.post(func() { n.startUDP(key, conn, payload) }) {
			conn.Close()
		}
	}()
}

// startUDP keeps a conversation that has its socket and sends its first
// datagram. Another may have opened in the meantime, and the later one goes.
func (n *Network) startUDP(key flowKey, conn net.Conn, first []uint8) {
	if f, ok := n.udp[key]; ok {
		conn.Close()
		f.lastUsed = n.now()
		_, _ = f.conn.Write(first)
		return
	}

	f := &udpFlow{conn: conn, lastUsed: n.now()}
	n.udp[key] = f
	_, _ = conn.Write(first)

	go func() {
		buffer := make([]uint8, 65536)
		for {
			length, err := conn.Read(buffer)
			if err != nil {
				return
			}
			datagram := append([]uint8(nil), buffer[:length]...)
			if !n.post(func() {
				if n.udp[key] == f {
					f.lastUsed = n.now()
					n.sendUDP(key.remote, key.guest, datagram)
				}
			}) {
				return
			}
		}
	}()
}

// sendUDP sends a datagram to the machine. One that does not fit in an
// Ethernet frame is dropped: the machine would not take it.
func (n *Network) sendUDP(from netip.AddrPort, to netip.AddrPort, payload []uint8) {
	if ipv4HeaderLength+udpHeaderLength+len(payload) > ethernetMTU {
		return
	}
	n.sendIPv4(from.Addr(), to.Addr(), protocolUDP, udpSegment(from, to, payload))
}

// ethernetMTU is the largest packet an Ethernet frame carries
const ethernetMTU = 1500
