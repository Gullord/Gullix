package relaypolicy

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
)

const (
	LighthouseManagementPath = "/api/lighthouse/management/sync"
	MaxRelayExemptions       = 16
)

type LighthousePolicy struct {
	Revision int64    `json:"revision"`
	Enabled  bool     `json:"enabled"`
	Keys     []string `json:"keys"`
}

func ValidDeviceKey(key string) bool {
	decoded, err := hex.DecodeString(key)
	return err == nil && len(decoded) == ed25519.PublicKeySize && hex.EncodeToString(decoded) == key
}

func ValidRelayExemptions(keys []string) bool {
	if len(keys) > MaxRelayExemptions {
		return false
	}
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		if !ValidDeviceKey(key) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

type LighthouseManagementSync struct {
	PublicKey string           `json:"publicKey"`
	Origin    string           `json:"origin"`
	IssuedAt  int64            `json:"issuedAt"`
	BindCode  string           `json:"bindCode,omitempty"`
	Name      string           `json:"name"`
	Address   string           `json:"address"`
	Applied   LighthousePolicy `json:"applied"`
	AppliedAt int64            `json:"appliedAt,omitempty"`
	Rejected  int64            `json:"rejected,omitempty"`
	Signature string           `json:"signature"`
}

var lighthouseManagementSignature = ed25519.Options{Context: "Gullix lighthouse management v1"}

func (r LighthouseManagementSync) signedMessage() []byte {
	data, _ := json.Marshal([]any{r.PublicKey, r.Origin, r.IssuedAt, r.BindCode, r.Name, r.Address, r.Applied, r.AppliedAt, r.Rejected})
	return data
}

func (r *LighthouseManagementSync) Sign(key ed25519.PrivateKey) error {
	signature, err := key.Sign(rand.Reader, r.signedMessage(), &lighthouseManagementSignature)
	if err == nil {
		r.Signature = hex.EncodeToString(signature)
	}
	return err
}

func (r LighthouseManagementSync) ValidSignature() bool {
	key, keyErr := hex.DecodeString(r.PublicKey)
	signature, sigErr := hex.DecodeString(r.Signature)
	return keyErr == nil && len(key) == ed25519.PublicKeySize && sigErr == nil &&
		ed25519.VerifyWithOptions(key, r.signedMessage(), signature, &lighthouseManagementSignature) == nil
}
