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

type Lighthouse relaypolicy.Site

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
	sites, err := relaypolicy.ReadDirectory(relaypolicy.PublicDirectoryPath, func(path string, page *relaypolicy.DirectoryPage) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set(relaypolicy.CommunityCapabilityHeader, "1")
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return errors.New("灯塔列表不可用")
		}
		const limit = relaypolicy.MaxDirectoryPageSize
		body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		if err != nil {
			return err
		}
		if len(body) > limit || json.Unmarshal(body, page) != nil {
			return errors.New("灯塔列表格式无效")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	result := make([]Lighthouse, 0, len(sites))
	for _, site := range sites {
		result = append(result, Lighthouse(site))
	}
	return result, nil
}
