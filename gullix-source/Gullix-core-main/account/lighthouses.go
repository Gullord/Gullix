package account

import (
	"context"
	"core/relaypolicy"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type Lighthouse struct {
	Name         string `json:"name"`
	Address      string `json:"address"`
	PublicKey    string `json:"publicKey"`
	ManagedRelay bool   `json:"managedRelay"`
	Community    bool   `json:"community"`
}

func (l Lighthouse) TrustLabel() string {
	name := l.Name
	for strings.HasPrefix(name, "[relay] ") || strings.HasPrefix(name, "[community] ") {
		name = strings.TrimPrefix(strings.TrimPrefix(name, "[relay] "), "[community] ")
	}
	if l.Community && l.ManagedRelay {
		return relaypolicy.CommunityRelayLabel + name
	}
	if l.ManagedRelay {
		return relaypolicy.ManagedRelayLabel + name
	}
	return "@lighthouse: " + name
}

// Lighthouses reads the public discovery candidate registry for this account service.
func (c *Client) Lighthouses(ctx context.Context) ([]Lighthouse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/lighthouses", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(relaypolicy.CommunityCapabilityHeader, "1")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	const limit = 16 * 1024
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("灯塔列表不可用")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	var result struct {
		Lighthouses []Lighthouse `json:"lighthouses"`
	}
	if len(body) > limit || json.Unmarshal(body, &result) != nil || len(result.Lighthouses) > 8 {
		return nil, errors.New("灯塔列表格式无效")
	}
	return result.Lighthouses, nil
}
