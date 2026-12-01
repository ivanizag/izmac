package usernet

import (
	"encoding/binary"
	"net"
	"net/netip"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

/*
The pings. The router and the name server answer their own, at once. A ping
further out is sent from the host, through the ping sockets an unprivileged
program can open on Linux and macOS, and the answer comes back as if from the
address pinged. A host that has none of those, or does not allow them, leaves
the ping unanswered, which is what a firewall does to one.
*/

const (
	icmpEchoReply   = 0
	icmpEchoRequest = 8
	icmpHeader      = 8

	// pingTimeout is how long an answer from outside is waited for
	pingTimeout = 3 * time.Second
)

func (n *Network) handleICMP(p ipv4Packet) {
	data := p.payload
	if len(data) < icmpHeader || data[0] != icmpEchoRequest || checksum(data, 0) != 0 {
		return
	}

	if p.destination == Router || p.destination == NameServer {
		n.sendEchoReply(p.destination, p.source, data)
		return
	}

	id := binary.BigEndian.Uint16(data[4:6])
	seq := binary.BigEndian.Uint16(data[6:8])
	body := append([]uint8(nil), data[icmpHeader:]...)
	go n.pingFromHost(p.source, p.destination, id, seq, body)
}

// sendEchoReply answers an echo request with the same identifier, sequence
// and data
func (n *Network) sendEchoReply(from netip.Addr, to netip.Addr, request []uint8) {
	reply := append([]uint8(nil), request...)
	reply[0] = icmpEchoReply
	reply[2], reply[3] = 0, 0
	binary.BigEndian.PutUint16(reply[2:4], checksum(reply, 0))
	n.sendIPv4(from, to, protocolICMP, reply)
}

/*
pingFromHost sends a ping from the host and hands the answer to the loop. The
ping socket of Linux puts an identifier of its own on the request, so the
answer is matched by its sequence and given back the machine's identifier.
*/
func (n *Network) pingFromHost(guest netip.Addr, target netip.Addr, id uint16, seq uint16, body []uint8) {
	c, err := icmp.ListenPacket("udp4", "0.0.0.0")
	if err != nil {
		return
	}
	defer c.Close()

	request := icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Body: &icmp.Echo{ID: int(id), Seq: int(seq), Data: body},
	}
	data, err := request.Marshal(nil)
	if err != nil {
		return
	}
	if _, err := c.WriteTo(data, &net.UDPAddr{IP: net.IP(target.AsSlice())}); err != nil {
		return
	}

	_ = c.SetReadDeadline(time.Now().Add(pingTimeout))
	buffer := make([]uint8, 1500)
	for {
		length, _, err := c.ReadFrom(buffer)
		if err != nil {
			return
		}
		message, err := icmp.ParseMessage(protocolICMP, buffer[:length])
		if err != nil || message.Type != ipv4.ICMPTypeEchoReply {
			continue
		}
		echo, ok := message.Body.(*icmp.Echo)
		if !ok || echo.Seq != int(seq) {
			continue
		}

		reply := make([]uint8, icmpHeader+len(echo.Data))
		reply[0] = icmpEchoReply
		binary.BigEndian.PutUint16(reply[4:6], id)
		binary.BigEndian.PutUint16(reply[6:8], seq)
		copy(reply[icmpHeader:], echo.Data)
		binary.BigEndian.PutUint16(reply[2:4], checksum(reply, 0))
		n.post(func() { n.sendIPv4(target, guest, protocolICMP, reply) })
		return
	}
}
