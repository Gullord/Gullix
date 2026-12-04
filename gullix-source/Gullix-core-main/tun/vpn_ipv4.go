package tun

import (
	"encoding/binary"
	"net/netip"
)

const (
	ipSource      = 12
	ipDestination = 16
	ipTCP         = 6
	ipUDP         = 17
	ipICMP        = 1
)

type vpnIPv4 []byte

func parseVPNIPv4(buffer []byte) vpnIPv4 {
	if !hasIPv4Header(buffer) {
		return nil
	}
	total := int(binary.BigEndian.Uint16(buffer[2:4]))
	if total < int(buffer[0]&15)*4 || total != len(buffer) {
		return nil
	}
	return vpnIPv4(buffer)
}

func hasIPv4Header(buffer []byte) bool {
	if len(buffer) < 20 || buffer[0]>>4 != 4 {
		return false
	}
	size := int(buffer[0]&15) * 4
	return size >= 20 && size <= len(buffer)
}

func (p vpnIPv4) address(offset int) netip.Addr {
	return netip.AddrFrom4([4]byte(p[offset : offset+4]))
}

func (p vpnIPv4) rewriteAddress(offset int, ip netip.Addr) {
	old := [4]byte(p[offset : offset+4])
	updated := ip.As4()
	p.replaceAddress(offset, old, updated)
	if p[9] != ipICMP || binary.BigEndian.Uint16(p[6:8])&0x3fff != 0 {
		return
	}
	icmp := p[int(p[0]&15)*4:]
	if len(icmp) < 8 || !hasIPv4Header(icmp[8:]) {
		return
	}
	// An ICMP error quotes the other direction of the same flow.
	switch icmp[0] {
	case 3, 4, 5, 11, 12:
		quoted := vpnIPv4(icmp[8:])
		quotedOffset := ipSource + ipDestination - offset
		if quoted.address(quotedOffset).As4() == old {
			quoted.replaceAddress(quotedOffset, old, updated)
			clear(icmp[2:4])
			binary.BigEndian.PutUint16(icmp[2:4], ipChecksum(icmp))
		}
	}
}

func (p vpnIPv4) replaceAddress(offset int, old, updated [4]byte) {
	copy(p[offset:offset+4], updated[:])
	updateChecksum(p[10:12], old, updated)
	if binary.BigEndian.Uint16(p[6:8])&0x1fff != 0 {
		return // Transport checksum is present only in the first fragment.
	}
	transport := p[int(p[0]&15)*4:]
	switch p[9] {
	case ipTCP:
		if len(transport) >= 18 {
			updateChecksum(transport[16:18], old, updated)
		}
	case ipUDP:
		if len(transport) >= 8 && binary.BigEndian.Uint16(transport[6:8]) != 0 {
			updateChecksum(transport[6:8], old, updated)
			if binary.BigEndian.Uint16(transport[6:8]) == 0 {
				binary.BigEndian.PutUint16(transport[6:8], 0xffff)
			}
		}
	}
}

func updateChecksum(field []byte, old, updated [4]byte) {
	// Incremental one's-complement update (RFC 1624), including the IPv4
	// pseudo-header used by TCP and UDP.
	sum := uint32(^binary.BigEndian.Uint16(field))
	for i := 0; i < len(old); i += 2 {
		sum += uint32(^binary.BigEndian.Uint16(old[i:])) + uint32(binary.BigEndian.Uint16(updated[i:]))
	}
	binary.BigEndian.PutUint16(field, foldChecksum(sum))
}

func ipChecksum(data []byte) uint16 {
	var sum uint32
	for len(data) >= 2 {
		sum += uint32(binary.BigEndian.Uint16(data))
		data = data[2:]
	}
	if len(data) == 1 {
		sum += uint32(data[0]) << 8
	}
	return foldChecksum(sum)
}

func foldChecksum(sum uint32) uint16 {
	for sum > 0xffff {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}
