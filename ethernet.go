package izmac

import (
	"github.com/ivanizag/izmac/component"
	"github.com/ivanizag/izmac/scsi"
	"github.com/ivanizag/izmac/usernet"
)

/*
The Asante EN/SC, the Ethernet adapter that goes on the SCSI port, and the
network on the other end of its wire.

It takes the id 6, the first one both Asante's driver and the one of Nugget
Linux look at, so the disks keep the ids they always had from 0 up.
*/

const enscId = 6

/*
enscAddress is the Ethernet address of the adapter: Asante's own first half,
and a second that spells izm. It is the same on every run, as everything else
about the machine is, so that two runs given the same input do the same.
*/
var enscAddress = [6]uint8{
	scsi.AsanteOui[0], scsi.AsanteOui[1], scsi.AsanteOui[2], 0x49, 0x5a, 0x4d}

// ethernetNetwork is what is on the other end of the wire of the adapter
type ethernetNetwork interface {
	component.FrameSink
	Close() error
}

// attachEthernet puts the adapter on the bus and joins it to its network
func (m *Mac) attachEthernet(config *Configuration) error {
	e := scsi.NewEnsc(enscId, enscAddress, config.hasTracer("scsi"))

	network, err := newEthernetNetwork(config.Ethernet, e.DeliverFrame)
	if err != nil {
		return err
	}

	e.AttachSink(network)
	m.mm.scsi.Attach(e)
	m.ethernet = network
	return nil
}

// newEthernetNetwork makes the network a configuration asks for, handing it
// what it has to call with the frames for the machine
func newEthernetNetwork(kind string, deliver func([]uint8)) (ethernetNetwork, error) {
	return usernet.New(deliver), nil
}
