package usernet

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

/*
The name server at 10.0.2.3. It answers with the resolver of the host, the
same that every program on it uses, whatever that is on that host: the
servers it was given, a local cache, the hosts file. Addresses of IPv4 are
what it answers with; a question for IPv6 has an empty answer, and one for
anything else is not implemented, which a resolver takes in its stride.
*/

const (
	dnsTimeout = 5 * time.Second
	dnsTTL     = 60
)

func (n *Network) answerDNS(guest netip.AddrPort, server netip.AddrPort, query []uint8) {
	var parser dnsmessage.Parser
	header, err := parser.Start(query)
	if err != nil || header.Response {
		return
	}
	question, err := parser.Question()
	if err != nil {
		return
	}

	go func() {
		answer := n.resolve(header, question)
		if answer == nil {
			return
		}
		n.post(func() { n.sendUDP(server, guest, answer) })
	}()
}

// resolve builds the answer to a question, looking the name up if it is one
// for an address
func (n *Network) resolve(query dnsmessage.Header, question dnsmessage.Question) []uint8 {
	header := dnsmessage.Header{
		ID:                 query.ID,
		Response:           true,
		OpCode:             query.OpCode,
		RecursionDesired:   query.RecursionDesired,
		RecursionAvailable: true,
		RCode:              dnsmessage.RCodeSuccess,
	}

	var addresses []net.IP
	switch {
	case question.Class != dnsmessage.ClassINET:
		header.RCode = dnsmessage.RCodeNotImplemented
	case question.Type == dnsmessage.TypeA:
		ctx, cancel := context.WithTimeout(context.Background(), dnsTimeout)
		found, err := n.host.LookupIP(ctx, "ip4", question.Name.String())
		cancel()
		var notFound *net.DNSError
		switch {
		case err == nil:
			addresses = found
		case errors.As(err, &notFound) && notFound.IsNotFound:
			header.RCode = dnsmessage.RCodeNameError
		default:
			header.RCode = dnsmessage.RCodeServerFailure
		}
	case question.Type == dnsmessage.TypeAAAA:
		// An empty answer: the name may be there, but not for IPv6
	default:
		header.RCode = dnsmessage.RCodeNotImplemented
	}

	builder := dnsmessage.NewBuilder(nil, header)
	builder.EnableCompression()
	if builder.StartQuestions() != nil || builder.Question(question) != nil {
		return nil
	}
	if builder.StartAnswers() != nil {
		return nil
	}
	for _, ip := range addresses {
		ip4 := ip.To4()
		if ip4 == nil {
			continue
		}
		resource := dnsmessage.ResourceHeader{
			Name:  question.Name,
			Type:  dnsmessage.TypeA,
			Class: dnsmessage.ClassINET,
			TTL:   dnsTTL,
		}
		if builder.AResource(resource, dnsmessage.AResource{A: [4]uint8(ip4)}) != nil {
			return nil
		}
	}
	answer, err := builder.Finish()
	if err != nil {
		return nil
	}
	return answer
}
