// Package relaypolicy defines the authenticated server-to-server relay budget
// and lighthouse directory protocols.
package relaypolicy

const (
	ManagedRelayLabel   = "@lighthouse: [relay] "
	CommunityRelayLabel = ManagedRelayLabel + "[community] "
	MaxSites            = 8 // Also the limit understood by existing client discovery pools.
	BlockSize           = 4 * 1024 * 1024
	MaxRate             = 1024 * 1024 * 1024
)

type LeaseRequest struct {
	ID        string `json:"id"`
	SourceKey string `json:"sourceKey"`
	TargetKey string `json:"targetKey"`
}

type Scope struct {
	ID             string `json:"id"`
	BytesPerSecond int64  `json:"bytesPerSecond"`
}

type Lease struct {
	ID         string `json:"id"`
	Bytes      int64  `json:"bytes"`
	ValidForMs int64  `json:"validForMs"`
	Scope      Scope  `json:"scope"`
}

type Report struct {
	ID        string `json:"id"`
	UsedBytes int64  `json:"usedBytes"`
}

type Site struct {
	PublicKey    string `json:"publicKey"`
	Address      string `json:"address"`
	Name         string `json:"name"`
	ManagedRelay bool   `json:"managedRelay,omitempty"`
	Community    bool   `json:"community,omitempty"`
}
