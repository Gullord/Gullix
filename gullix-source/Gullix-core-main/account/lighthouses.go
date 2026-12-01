package account

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Lighthouse struct {
	Name      string `json:"name"`
	Address   string `json:"address"`
	PublicKey string `json:"publicKey"`
}

// Lighthouses reads the public discovery candidate registry for this account service.
func (c *Client) Lighthouses(ctx context.Context) ([]Lighthouse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/lighthouses", nil)
	if err != nil {
		return nil, err
	}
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
