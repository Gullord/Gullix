package relaypolicy

import "net/netip"

var sharedV4Network = netip.MustParsePrefix("100.64.0.0/10")

// PublicEndpoint excludes private, loopback, link-local and shared NAT ranges
// from addresses forwarded by remote discovery sites.
func PublicEndpoint(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.Zone() == "" && ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedV4Network.Contains(ip)
}
