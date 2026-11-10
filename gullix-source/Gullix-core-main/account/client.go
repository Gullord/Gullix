package account

import (
	"bytes"
	"context"
	"core/auth"
	"core/devicename"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/ini.v1"
)

// PortalURL can be set at build time. Only loopback development accepts HTTP.
var PortalURL = "https://2t2t.top"

type Status struct {
	Name        string `json:"name"`
	Username    string `json:"username"`
	PublicKey   string `json:"publicKey"`
	ActivatedAt string `json:"activatedAt"`
}
type credential struct {
	Status
	Token string `json:"token"`
}
type challenge struct {
	ID        string `json:"challengeId"`
	Challenge string `json:"challenge"`
}

type Client struct {
	base string
	http *http.Client
}

func NewClient(base string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("官网地址无效")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1")) {
		return nil, errors.New("官网认证必须使用 HTTPS")
	}
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("认证请求不允许重定向") }}}, nil
}

func DefaultClient() (*Client, error) {
	base := PortalURL
	if override := os.Getenv("GULLIX_PORTAL_URL"); override != "" {
		base = override
	}
	return NewClient(base)
}

func (c *Client) post(ctx context.Context, path string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New("无法连接官网认证服务，请检查网络后重试")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil || len(data) > 65536 {
		return errors.New("官网认证响应无效")
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		if e.Error != "" {
			return errors.New(e.Error)
		}
		return fmt.Errorf("官网认证失败（HTTP %d）", resp.StatusCode)
	}
	if err = json.Unmarshal(data, output); err != nil {
		return errors.New("官网认证响应格式无效")
	}
	return nil
}

func identity(dir string) (pub, priv, name string, err error) {
	cfg, e := ini.Load(filepath.Join(dir, "config", "core.ini"))
	if e != nil {
		err = errors.New("请先创建或选择本机身份")
		return
	}
	pub = cfg.Section("KeyConfig").Key("PublicKey").String()
	priv = cfg.Section("KeyConfig").Key("PrivateKey").String()
	name = cfg.Section("CommonConfig").Key("name").String()
	if len(pub) != 64 || len(priv) != 128 {
		err = errors.New("本机身份格式无效")
	}
	return
}

func (c *Client) Activate(ctx context.Context, dir, key string) (*Status, error) {
	if len(key) != 68 || !strings.HasPrefix(key, "GX1-") {
		return nil, errors.New("激活 Key 格式无效，应为 GX1- 开头的 68 位字符串")
	}
	pub, priv, name, err := identity(dir)
	if err != nil {
		return nil, err
	}
	var ch challenge
	if err = c.post(ctx, "/api/device/challenge", map[string]string{"key": key, "publicKey": pub}, &ch); err != nil {
		return nil, err
	}
	signature, err := auth.SignChallenge(priv, []byte(ch.Challenge))
	if err != nil {
		return nil, err
	}
	var result credential
	if err = c.post(ctx, "/api/device/activate", map[string]string{"key": key, "publicKey": pub, "name": name, "challengeId": ch.ID, "signature": signature}, &result); err != nil {
		return nil, err
	}
	if result.PublicKey != pub || len(result.Token) != 64 || result.Username == "" {
		return nil, errors.New("设备绑定响应无效")
	}
	path := filepath.Join(dir, "config", "account.json")
	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".account-*")
	if err != nil {
		return nil, err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	closeErr := f.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if err = os.Rename(temp, path); err != nil {
		return nil, err
	}
	if result.Name != "" {
		if err = devicename.Save(dir, result.Name); err != nil {
			return nil, fmt.Errorf("绑定成功，但设备名称保存失败: %w", err)
		}
	}
	return &result.Status, nil
}

func (c *Client) Check(ctx context.Context, dir string) (*Status, error) {
	data, err := os.ReadFile(filepath.Join(dir, "config", "account.json"))
	if err != nil {
		return nil, errors.New("此设备尚未激活，请导入官网控制台中的激活 Key")
	}
	var cred credential
	if json.Unmarshal(data, &cred) != nil || len(cred.Token) != 64 {
		return nil, errors.New("设备激活凭据无效，请重新导入激活 Key")
	}
	pub, priv, name, err := identity(dir)
	if err != nil {
		return nil, err
	}
	if cred.PublicKey != pub {
		return nil, errors.New("激活凭据与本机身份不匹配")
	}
	var ch challenge
	if err = c.post(ctx, "/api/device/challenge", map[string]string{"token": cred.Token, "publicKey": pub}, &ch); err != nil {
		return nil, err
	}
	signature, err := auth.SignChallenge(priv, []byte(ch.Challenge))
	if err != nil {
		return nil, err
	}
	var result Status
	if err = c.post(ctx, "/api/device/validate", map[string]string{"token": cred.Token, "publicKey": pub, "name": name, "challengeId": ch.ID, "signature": signature}, &result); err != nil {
		return nil, err
	}
	if result.PublicKey != pub {
		return nil, errors.New("设备认证响应与本机身份不匹配")
	}
	if result.Name != "" {
		if err = devicename.Save(dir, result.Name); err != nil {
			return nil, fmt.Errorf("设备名称保存失败: %w", err)
		}
	}
	return &result, nil
}
