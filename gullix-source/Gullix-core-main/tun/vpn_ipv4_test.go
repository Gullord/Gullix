package tun

import (
	"encoding/binary"
	"net/netip"
	"testing"
)

func ipv4ForTest(protocol byte, source, destination netip.Addr, payload []byte) vpnIPv4 {
	packet := make(vpnIPv4, 20+len(payload))
	packet[0], packet[8], packet[9] = 0x45, 64, protocol
	binary.BigEndian.PutUint16(packet[2:4], uint16(len(packet)))
	copy(packet[ipSource:], source.AsSlice())
	copy(packet[ipDestination:], destination.AsSlice())
	binary.BigEndian.PutUint16(packet[10:12], ipChecksum(packet[:20]))
	copy(packet[20:], payload)
	return packet
}

func transportChecksum(packet vpnIPv4) uint16 {
	data := make([]byte, 12, len(packet)-8)
	copy(data, packet[ipSource:20])
	data[9] = packet[9]
	binary.BigEndian.PutUint16(data[10:12], uint16(len(packet)-20))
	return ipChecksum(append(data, packet[20:]...))
}

func TestVPNIPv4AddressTranslation(t *testing.T) {
	android := netip.MustParseAddr("10.240.255.254")
	client := netip.MustParseAddr("10.240.3.1")
	peer := netip.MustParseAddr("10.240.3.2")
	for _, protocol := range []struct {
		name  string
		id    byte
		check int
		body  []byte
	}{
		{"TCP", ipTCP, 36, make([]byte, 21)},
		{"UDP", ipUDP, 26, []byte{0x80, 0x80, 0x34, 0x43, 0, 9, 0, 0, 42}},
	} {
		t.Run(protocol.name, func(t *testing.T) {
			packet := ipv4ForTest(protocol.id, android, peer, protocol.body)
			binary.BigEndian.PutUint16(packet[protocol.check:], transportChecksum(packet))
			packet.rewriteAddress(ipSource, client)
			if packet.address(ipSource) != client || packet.address(ipDestination) != peer ||
				ipChecksum(packet[:20]) != 0 || transportChecksum(packet) != 0 {
				t.Fatal("incorrect source translation or transport checksum")
			}
			incoming := ipv4ForTest(protocol.id, peer, client, protocol.body)
			binary.BigEndian.PutUint16(incoming[protocol.check:], transportChecksum(incoming))
			incoming.rewriteAddress(ipDestination, android)
			if incoming.address(ipSource) != peer || incoming.address(ipDestination) != android ||
				ipChecksum(incoming[:20]) != 0 || transportChecksum(incoming) != 0 {
				t.Fatal("incorrect destination translation or transport checksum")
			}
		})
	}

	// IPv4 UDP can omit its checksum. A quoted datagram must still have its
	// inner IP address translated so Android can deliver an ICMP port error.
	udp := ipv4ForTest(ipUDP, client, peer, []byte{0, 1, 0, 2, 0, 8, 0, 0})
	icmp := ipv4ForTest(ipICMP, peer, client, append([]byte{3, 3, 0, 0, 0, 0, 0, 0}, udp...))
	binary.BigEndian.PutUint16(icmp[22:24], ipChecksum(icmp[20:]))
	icmp.rewriteAddress(ipDestination, android)
	quoted := vpnIPv4(icmp[28:])
	if quoted.address(ipSource) != android || ipChecksum(icmp[20:]) != 0 ||
		ipChecksum(quoted[:20]) != 0 || binary.BigEndian.Uint16(quoted[26:]) != 0 {
		t.Fatal("incorrect ICMP quoted datagram or checksum")
	}
}
