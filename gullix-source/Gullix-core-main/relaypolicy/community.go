package relaypolicy

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"time"

	"github.com/quic-go/quic-go"
)

const (
	CommunityRegistrationPath = "/api/lighthouse/community"
	CommunityCapabilityHeader = "X-Gullix-Community-Lighthouses"
	LighthouseProbeALPN       = "gullix-lighthouse-probe/1"
)

// CommunityRegistration is signed by the lighthouse, and its address is
// separately verified by a QUIC handshake before the directory publishes it.
type CommunityRegistration struct {
	PublicKey string `json:"publicKey"`
	Name      string `json:"name"`
	Address   string `json:"address"`
	Registry  string `json:"registry"`
	IssuedAt  int64  `json:"issuedAt"`
	Signature string `json:"signature"`
}

// Ed25519ctx keeps these signatures separate from raw peer authentication
// challenges, even on earlier cores that sign caller-supplied challenge bytes.
var registrationSignature = ed25519.Options{Context: "Gullix community lighthouse registration v1"}

func (r CommunityRegistration) signedMessage() []byte {
	data, _ := json.Marshal([]any{r.PublicKey, r.Name, r.Address, r.Registry, r.IssuedAt})
	return data
}

func (r *CommunityRegistration) Sign(privateKey ed25519.PrivateKey) error {
	signature, err := privateKey.Sign(rand.Reader, r.signedMessage(), &registrationSignature)
	if err == nil {
		r.Signature = hex.EncodeToString(signature)
	}
	return err
}

func (r CommunityRegistration) ValidSignature() bool {
	key, keyErr := hex.DecodeString(r.PublicKey)
	signature, sigErr := hex.DecodeString(r.Signature)
	return keyErr == nil && len(key) == ed25519.PublicKeySize && sigErr == nil &&
		ed25519.VerifyWithOptions(key, r.signedMessage(), signature, &registrationSignature) == nil
}

func LighthouseProbeTLS(privateKey ed25519.PrivateKey) (*tls.Config, error) {
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(365 * 24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, privateKey.Public(), privateKey)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		MinVersion: tls.VersionTLS13, NextProtos: []string{LighthouseProbeALPN},
		Certificates: []tls.Certificate{{Certificate: [][]byte{certificate}, PrivateKey: privateKey}},
	}, nil
}

// ProbeLighthouse expects a previously resolved and validated public IP:port.
func ProbeLighthouse(ctx context.Context, address, publicKey string) error {
	key, err := hex.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("invalid lighthouse public key")
	}
	conn, err := quic.DialAddr(ctx, address, &tls.Config{
		MinVersion: tls.VersionTLS13, NextProtos: []string{LighthouseProbeALPN},
		// The QUIC TLS handshake proves possession of the exact advertised key.
		InsecureSkipVerify: true,
		VerifyConnection: func(state tls.ConnectionState) error {
			if state.NegotiatedProtocol == LighthouseProbeALPN && len(state.PeerCertificates) == 1 {
				candidate, ok := state.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
				if ok && bytes.Equal(candidate, key) {
					return nil
				}
			}
			return errors.New("lighthouse probe identity mismatch")
		},
	}, &quic.Config{HandshakeIdleTimeout: 2 * time.Second})
	if err != nil {
		return err
	}
	return conn.CloseWithError(0, "probe complete")
}
