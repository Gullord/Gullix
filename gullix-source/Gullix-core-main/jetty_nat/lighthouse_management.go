package JettyNat

import (
	"context"
	"core/logger"
	"core/relaypolicy"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type lighthouseManagement struct {
	registry   *lighthouseRegistry
	policyFile string
	bindFile   string
	applied    appliedLighthousePolicy
	rejected   int64
}

type appliedLighthousePolicy struct {
	relaypolicy.LighthousePolicy
	AppliedAt int64 `json:"appliedAt"`
}

func initialLighthousePolicy(ownerKeys string) relaypolicy.LighthousePolicy {
	keys := []string{}
	for raw := range strings.SplitSeq(ownerKeys, ",") {
		key := strings.ToLower(strings.TrimSpace(raw))
		if key != "" && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return relaypolicy.LighthousePolicy{Enabled: len(keys) > 0, Keys: keys}
}

func newLighthouseManagement(cfg *AppConfig, initial relaypolicy.LighthousePolicy) (*lighthouseManagement, error) {
	key, err := hex.DecodeString(cfg.Key.PrivateKey)
	if err != nil || len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("网页管理的灯塔身份无效")
	}
	dir := filepath.Dir(ConfigPath)
	m := &lighthouseManagement{
		registry: &lighthouseRegistry{base: strings.TrimRight(cfg.Lighthouse.ManagementURL, "/"), key: strings.ToLower(cfg.Key.PublicKey),
			name: cfg.Common.Name, address: cfg.Lighthouse.ManagementAddress, privateKey: key,
			client: &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}},
		policyFile: filepath.Join(dir, "lighthouse-policy.json"), bindFile: filepath.Join(dir, "lighthouse-bind-code"),
		applied: appliedLighthousePolicy{LighthousePolicy: initial},
	}
	data, err := os.ReadFile(m.policyFile)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil || json.Unmarshal(data, &m.applied) != nil || m.applied.Revision < 1 || m.applied.AppliedAt <= 0 || !relaypolicy.ValidRelayExemptions(m.applied.Keys) {
		return nil, errors.New("无法读取已应用的灯塔网页策略")
	}
	return m, nil
}

func (m *lighthouseManagement) run(ctx context.Context, controller *managedRelayController) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	var previous string
	for {
		if err := m.sync(ctx, controller); err != nil && ctx.Err() == nil {
			if message := err.Error(); message != previous {
				logger.Sugar.Warnf("灯塔网页管理同步失败: %s", message)
				previous = message
			}
		} else {
			previous = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *lighthouseManagement) sync(ctx context.Context, controller *managedRelayController) error {
	code, err := os.ReadFile(m.bindFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("无法读取灯塔绑定码")
	}
	bindCode := strings.TrimSpace(string(code))
	r := m.registry
	report := relaypolicy.LighthouseManagementSync{PublicKey: r.key, Origin: r.base, IssuedAt: time.Now().UnixMilli(),
		Name: r.name, Address: r.address, Applied: m.applied.LighthousePolicy, AppliedAt: m.applied.AppliedAt, Rejected: m.rejected, BindCode: bindCode}
	if err := report.Sign(r.privateKey); err != nil {
		return err
	}
	var policy relaypolicy.LighthousePolicy
	if err := r.request(ctx, http.MethodPost, relaypolicy.LighthouseManagementPath, report, &policy); err != nil {
		return err
	}
	if policy.Revision < 1 || !relaypolicy.ValidRelayExemptions(policy.Keys) {
		return errors.New("灯塔收到了无效的网页策略")
	}
	if policy.Revision > m.applied.Revision {
		applied := appliedLighthousePolicy{LighthousePolicy: policy, AppliedAt: time.Now().Unix()}
		if err := saveLighthousePolicy(m.policyFile, applied); err != nil {
			m.rejected = policy.Revision
			return errors.New("无法保存灯塔豁免策略")
		}
		controller.setLocalPolicy(policy)
		m.applied, m.rejected = applied, 0
	}
	if bindCode != "" {
		if err := os.Remove(m.bindFile); err != nil && !errors.Is(err, os.ErrNotExist) {
			return errors.New("无法清理已使用的灯塔绑定码")
		}
	}
	return nil
}

func saveLighthousePolicy(path string, policy appliedLighthousePolicy) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".lighthouse-policy-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(policy)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
