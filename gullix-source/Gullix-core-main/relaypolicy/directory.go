package relaypolicy

import (
	"encoding/hex"
	"errors"
	"strings"
)

const (
	PublicDirectoryPath  = "/api/lighthouses"
	ClusterDirectoryPath = "/api/lighthouse/cluster"
	MaxDirectoryPageSize = 128 * 1024 // Maximum encoded bytes per page.
)

type DirectoryPage struct {
	Sites       []Site `json:"sites"`
	Lighthouses []Site `json:"lighthouses"`
	NextCursor  string `json:"nextCursor"`
}

// ReadDirectory follows ascending public-key cursors. Servers predating
// pagination return their original single response and no next cursor.
func ReadDirectory(path string, read func(string, *DirectoryPage) error) ([]Site, error) {
	sites := []Site{}
	seen := make(map[string]bool)
	cursor := ""
	for {
		uri := path + "?paged=1"
		if cursor != "" {
			uri += "&after=" + cursor
		}
		var page DirectoryPage
		if err := read(uri, &page); err != nil {
			return nil, err
		}
		entries := page.Sites
		if path == PublicDirectoryPath {
			entries = page.Lighthouses
		}
		for _, entry := range entries {
			if seen[entry.PublicKey] {
				return nil, errors.New("灯塔目录返回了重复公钥")
			}
			seen[entry.PublicKey] = true
		}
		sites = append(sites, entries...)
		next := page.NextCursor
		if next == "" {
			return sites, nil
		}
		key, err := hex.DecodeString(next)
		if err != nil || len(key) != 32 || strings.ToLower(next) != next || next <= cursor ||
			len(entries) == 0 || entries[len(entries)-1].PublicKey != next {
			return nil, errors.New("灯塔目录游标无效")
		}
		cursor = next
	}
}
