package usernet

import (
	"encoding/binary"
	"net/netip"
)

/*
The frames and the packets in them, taken apart and put together. Only what
the network needs: Ethernet II, ARP for IPv4, and the IPv4 header with the
ICMP, UDP and TCP that go in it.
*/

const (
	etherHeaderLength = 14
	etherTypeIPv4     = 0x0800
	etherTypeARP      = 0x0806

	ipv4HeaderLength = 20
	protocolICMP     = 1
	protocolTCP      = 6
	protocolUDP      = 17

	udpHeaderLength = 8
	tcpHeaderLength = 20

	// defaultTTL is the time to live of the packets sent to the machine
	defaultTTL = 64
)

// mac is an Ethernet address
type mac [6]uint8

var broadcastMac = mac{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}

// ipv4Packet is an IPv4 packet taken out of a frame
type ipv4Packet struct {
	source      netip.Addr
	destination netip.Addr
	protocol    uint8
	payload     []uint8
}

/*
parseIPv4 takes the IPv4 packet out of the payload of a frame. A packet with a
bad header, options aside, or that is a fragment, is refused: the machine
sends whole packets of an Ethernet's size, and nothing else is worth the
trouble.
*/
func parseIPv4(data []uint8) (ipv4Packet, bool) {
	if len(data) < ipv4HeaderLength || data[0]>>4 != 4 {
		return ipv4Packet{}, false
	}
	headerLength := int(data[0]&0x0f) * 4
	total := int(binary.BigEndian.Uint16(data[2:4]))
	if headerLength < ipv4HeaderLength || total < headerLength || total > len(data) {
		return ipv4Packet{}, false
	}
	if checksum(data[:headerLength], 0) != 0 {
		return ipv4Packet{}, false
	}
	flagsAndOffset := binary.BigEndian.Uint16(data[6:8])
	if flagsAndOffset&0x3fff != 0 {
		// More fragments, or an offset: a fragment
		return ipv4Packet{}, false
	}

	return ipv4Packet{
		source:      netip.AddrFrom4([4]uint8(data[12:16])),
		destination: netip.AddrFrom4([4]uint8(data[16:20])),
		protocol:    data[9],
		payload:     data[headerLength:total],
	}, true
}

/*
checksum is the Internet checksum, the ones' complement of the ones'
complement sum of the 16 bit words, starting from a sum carried over from a
pseudo header. A header with its own checksum in place sums to zero.
*/
func checksum(data []uint8, initial uint32) uint16 {
	sum := initial
	for len(data) >= 2 {
		sum += uint32(data[0])<<8 | uint32(data[1])
		data = data[2:]
	}
	if len(data) == 1 {
		sum += uint32(data[0]) << 8
	}
	for sum>>16 != 0 {
		sum = sum&0xffff + sum>>16
	}
	return ^uint16(sum)
}

// pseudoHeaderSum is the sum of the pseudo header UDP and TCP checksum
// their segments with
func pseudoHeaderSum(source netip.Addr, destination netip.Addr, protocol uint8, length int) uint32 {
	s := source.As4()
	d := destination.As4()
	sum := uint32(s[0])<<8 | uint32(s[1])
	sum += uint32(s[2])<<8 | uint32(s[3])
	sum += uint32(d[0])<<8 | uint32(d[1])
	sum += uint32(d[2])<<8 | uint32(d[3])
	sum += uint32(protocol)
	sum += uint32(length)
	return sum
}

// transportChecksumOK checks the checksum of a UDP or TCP segment
func transportChecksumOK(p ipv4Packet) bool {
	return checksum(p.payload, pseudoHeaderSum(p.source, p.destination, p.protocol, len(p.payload))) == 0
}

// etherFrame puts a payload in a frame
func etherFrame(destination mac, source mac, etherType uint16, payload []uint8) []uint8 {
	frame := make([]uint8, etherHeaderLength+len(payload))
	copy(frame[0:6], destination[:])
	copy(frame[6:12], source[:])
	binary.BigEndian.PutUint16(frame[12:14], etherType)
	copy(frame[etherHeaderLength:], payload)
	return frame
}

// ipv4Header builds the header of a packet of a given payload length
func ipv4Header(id uint16, source netip.Addr, destination netip.Addr, protocol uint8, payloadLength int) []uint8 {
	h := make([]uint8, ipv4HeaderLength)
	h[0] = 0x45
	binary.BigEndian.PutUint16(h[2:4], uint16(ipv4HeaderLength+payloadLength))
	binary.BigEndian.PutUint16(h[4:6], id)
	h[6] = 0x40 // Don't fragment
	h[8] = defaultTTL
	h[9] = protocol
	s := source.As4()
	d := destination.As4()
	copy(h[12:16], s[:])
	copy(h[16:20], d[:])
	binary.BigEndian.PutUint16(h[10:12], checksum(h, 0))
	return h
}

// udpSegment builds a UDP segment with its checksum
func udpSegment(source netip.AddrPort, destination netip.AddrPort, payload []uint8) []uint8 {
	length := udpHeaderLength + len(payload)
	s := make([]uint8, length)
	binary.BigEndian.PutUint16(s[0:2], source.Port())
	binary.BigEndian.PutUint16(s[2:4], destination.Port())
	binary.BigEndian.PutUint16(s[4:6], uint16(length))
	copy(s[udpHeaderLength:], payload)
	sum := checksum(s, pseudoHeaderSum(source.Addr(), destination.Addr(), protocolUDP, length))
	if sum == 0 {
		sum = 0xffff
	}
	binary.BigEndian.PutUint16(s[6:8], sum)
	return s
}

// tcpSegment is a TCP segment, taken apart or to be put together
type tcpSegment struct {
	sourcePort      uint16
	destinationPort uint16
	seq             uint32
	ack             uint32
	flags           uint8
	window          uint16

	// mss is the maximum segment size option, zero for none
	mss     uint16
	payload []uint8
}

const (
	tcpFin uint8 = 1 << 0
	tcpSyn uint8 = 1 << 1
	tcpRst uint8 = 1 << 2
	tcpPsh uint8 = 1 << 3
	tcpAck uint8 = 1 << 4

	tcpOptionEnd = 0
	tcpOptionNop = 1
	tcpOptionMss = 2
)

func parseTCP(data []uint8) (tcpSegment, bool) {
	if len(data) < tcpHeaderLength {
		return tcpSegment{}, false
	}
	offset := int(data[12]>>4) * 4
	if offset < tcpHeaderLength || offset > len(data) {
		return tcpSegment{}, false
	}
	s := tcpSegment{
		sourcePort:      binary.BigEndian.Uint16(data[0:2]),
		destinationPort: binary.BigEndian.Uint16(data[2:4]),
		seq:             binary.BigEndian.Uint32(data[4:8]),
		ack:             binary.BigEndian.Uint32(data[8:12]),
		flags:           data[13],
		window:          binary.BigEndian.Uint16(data[14:16]),
		payload:         data[offset:],
	}

	options := data[tcpHeaderLength:offset]
	for len(options) > 0 {
		switch options[0] {
		case tcpOptionEnd:
			options = nil
			continue
		case tcpOptionNop:
			options = options[1:]
			continue
		}
		if len(options) < 2 || int(options[1]) < 2 || int(options[1]) > len(options) {
			break
		}
		if options[0] == tcpOptionMss && options[1] == 4 {
			s.mss = binary.BigEndian.Uint16(options[2:4])
		}
		options = options[options[1]:]
	}
	return s, true
}

// build puts a segment together, with its checksum for the two addresses
func (s tcpSegment) build(source netip.Addr, destination netip.Addr) []uint8 {
	headerLength := tcpHeaderLength
	if s.mss != 0 {
		headerLength += 4
	}
	data := make([]uint8, headerLength+len(s.payload))
	binary.BigEndian.PutUint16(data[0:2], s.sourcePort)
	binary.BigEndian.PutUint16(data[2:4], s.destinationPort)
	binary.BigEndian.PutUint32(data[4:8], s.seq)
	binary.BigEndian.PutUint32(data[8:12], s.ack)
	data[12] = uint8(headerLength/4) << 4
	data[13] = s.flags
	binary.BigEndian.PutUint16(data[14:16], s.window)
	if s.mss != 0 {
		data[20], data[21] = tcpOptionMss, 4
		binary.BigEndian.PutUint16(data[22:24], s.mss)
	}
	copy(data[headerLength:], s.payload)
	sum := checksum(data, pseudoHeaderSum(source, destination, protocolTCP, len(data)))
	binary.BigEndian.PutUint16(data[16:18], sum)
	return data
}
