// Package telemetry contains bounded connection metadata; it never includes
// traffic contents, credentials, notices, or peer-supplied account names.
package telemetry

type Connection struct {
	PeerKey string `json:"peerKey"`
	ViaKey  string `json:"viaKey,omitempty"`
	Method  string `json:"method"`
	Local   string `json:"local,omitempty"`
	Remote  string `json:"remote,omitempty"`
	Tunnel  string `json:"tunnel,omitempty"`
}
type Forward struct {
	PeerKey  string `json:"peerKey"`
	Protocol string `json:"protocol"`
	Local    string `json:"local"`
	Remote   string `json:"remote"`
}
type NAT struct {
	State     string `json:"state"`
	Mapping   string `json:"mapping"`
	Filtering string `json:"filtering"`
	Endpoint  string `json:"endpoint,omitempty"`
	CheckedAt int64  `json:"checkedAt"`
}
type Snapshot struct {
	NAT         *NAT         `json:"nat,omitempty"`
	ObservedAt  int64        `json:"observedAt"`
	Platform    string       `json:"platform"`
	Connections []Connection `json:"connections"`
	Forwards    []Forward    `json:"forwards"`
	Truncated   bool         `json:"truncated,omitempty"`
}
