package JettyNat

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"core/logger"
)

const temporaryRejectDuration = 5 * time.Minute

type peerBlock struct {
	Label string    `json:"label"`
	Until time.Time `json:"until"`
}

func (entry peerBlock) active(now time.Time) bool {
	return entry.Until.After(now) || entry.Until.IsZero() && entry.Label != ""
}

func (a *AppConfig) loadPeerBlocks(configPath string) error {
	a.peerBlocksFile = filepath.Join(filepath.Dir(configPath), "peer-blocks.json")
	data, err := os.ReadFile(a.peerBlocksFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &a.peerBlocks)
}

func (a *AppConfig) PeerBlocked(key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.peerBlocks[strings.ToLower(key)].active(time.Now())
}

func (a *AppConfig) PeerBlacklist() map[string]string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	entries := make(map[string]string)
	for key, entry := range a.peerBlocks {
		if entry.Until.IsZero() && entry.Label != "" {
			entries[key] = entry.Label
		}
	}
	return entries
}

// SetPeerBlock serializes policy changes with publication of newly accepted peers.
func (m *NatInfoManager) SetPeerBlock(key, label string, remove, temporary bool) error {
	key = strings.ToLower(strings.TrimSpace(key))
	if !isAutoConnPubKey(key) || key == m.Config.Key.PublicKey || m.Config.IsDiscoveryPeer(key) {
		return errors.New("请选择其他设备的公钥")
	}
	m.peerPolicyMu.Lock()
	if err := m.Config.savePeerBlock(key, label, remove, temporary); err != nil {
		m.peerPolicyMu.Unlock()
		return err
	}
	peer, online := m.GetInfoByPubKey(key)
	m.peerPolicyMu.Unlock()
	if online && peer != nil && !remove && !temporary {
		_ = peer.Close()
	}
	logger.Sugar.Infof("接入策略更新 | 公钥=%s | 解除=%t | 临时=%t", key, remove, temporary)
	return nil
}

func (a *AppConfig) savePeerBlock(key, label string, remove, temporary bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	next := make(map[string]peerBlock, len(a.peerBlocks)+1)
	for id, entry := range a.peerBlocks {
		if entry.active(now) {
			next[id] = entry
		}
	}
	if remove {
		delete(next, key)
	} else if entry, exists := next[key]; !temporary || !exists || !entry.Until.IsZero() {
		label = strings.TrimSpace(label)
		if len(label) > 256 || label == "" {
			label = key
		}
		entry := peerBlock{Label: label}
		if temporary {
			entry.Until = now.Add(temporaryRejectDuration)
		}
		next[key] = entry
	}
	if err := writePeerBlocks(a.peerBlocksFile, next); err != nil {
		return err
	}
	a.peerBlocks = next
	return nil
}

func writePeerBlocks(path string, entries map[string]peerBlock) error {
	if path == "" {
		return errors.New("黑名单存储路径未配置")
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "peer-blocks-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
