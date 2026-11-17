package account

import (
	"context"
	"core/auth"
	"core/telemetry"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// ReportConnections binds the complete payload to the activated device's key.
// Only the latest bounded snapshot is sent once per minute; errors never block
// network operation and there is no queue of historical connection metadata.
func (c *Client) ReportConnections(ctx context.Context, dir string, snapshot telemetry.Snapshot) error {
	data, err := os.ReadFile(filepath.Join(dir, "config", "account.json"))
	if err != nil {
		return err
	}
	var cred credential
	if json.Unmarshal(data, &cred) != nil || len(cred.Token) != 64 {
		return errors.New("device not activated")
	}
	pub, priv, _, err := identity(dir)
	if err != nil {
		return err
	}
	if cred.PublicKey != pub {
		return errors.New("device identity mismatch")
	}
	snapshot.ObservedAt = time.Now().Unix()
	snapshot.Platform = runtime.GOOS + "/" + runtime.GOARCH
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	for len(payload) > 12000 && (len(snapshot.Forwards) > 0 || len(snapshot.Connections) > 0) {
		snapshot.Truncated = true
		if len(snapshot.Forwards) > 0 {
			snapshot.Forwards = snapshot.Forwards[:len(snapshot.Forwards)-1]
		} else {
			snapshot.Connections = snapshot.Connections[:len(snapshot.Connections)-1]
		}
		payload, err = json.Marshal(snapshot)
		if err != nil {
			return err
		}
	}
	signature, err := auth.SignChallenge(priv, append([]byte("gullix-telemetry-v1\n"), payload...))
	if err != nil {
		return err
	}
	var response map[string]any
	return c.post(ctx, "/api/device/telemetry", map[string]string{"token": cred.Token, "publicKey": pub, "payload": string(payload), "signature": signature}, &response)
}
func RunConnectionReports(ctx context.Context, dir string, snapshot func() telemetry.Snapshot) {
	client, err := DefaultClient()
	if err != nil {
		return
	}
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			request, cancel := context.WithTimeout(ctx, 5*time.Second)
			_ = client.ReportConnections(request, dir, snapshot())
			cancel()
			timer.Reset(time.Minute)
		}
	}
}
