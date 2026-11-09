// Package desktopinit creates an identity only after an explicit user action.
package desktopinit

import (
	"core/auth"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Result struct {
	PublicKey string `json:"publicKey"`
	Directory string `json:"directory"`
}

func Create(dir, name string) (*Result, error) {
	if strings.TrimSpace(name) != name || name == "" || name == "null" || strings.ContainsAny(name, "|\r\n\x00=[];#") {
		return nil, errors.New("设备名称无效")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	config := filepath.Join(abs, "config")
	if err = os.MkdirAll(config, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(config, "core.ini")
	// O_EXCL makes creation race safe and prevents identity replacement.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("配置已存在或不可写: %w", err)
	}
	committed := false
	createdSides := []string{}
	defer func() {
		f.Close()
		if !committed {
			os.Remove(path)
			for _, side := range createdSides {
				os.Remove(side)
			}
		}
	}()
	pub, priv, err := auth.GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	pass, err := auth.GeneratePassKey()
	if err != nil {
		return nil, err
	}
	// Preserve existing side files; a fresh identity does not trust anyone.
	for _, side := range []string{"whitelist", "forward"} {
		sf, e := os.OpenFile(filepath.Join(config, side), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return nil, errors.New("已有配置附属文件或目录不可写，请选择已有身份，拒绝覆盖数据")
		}
		createdSides = append(createdSides, filepath.Join(config, side))
		sf.Close()
	}
	text := fmt.Sprintf(`[KeyConfig]
PublicKey = %s
PrivateKey = %s
PassKey = %s
[CommonConfig]
DaemonAddr = 127.0.0.1:6700
CoreGRPCAddr = 127.0.0.1:9000
listenPort = 5502
name = %s
WhiteListMode = true
[LighthouseConfig]
AutoConnect = false
Addr =
[ForwardConfig]
On = true
ForwardPath = ./config/forward
[TunConfig]
On = false
AutoForward = false
IPPool = 192.168.90.0/24
Gateway = 192.168.90.1
CopyNetWork = false
`, pub, priv, pass, strconv.Quote(name))
	if _, err = f.WriteString(text); err != nil {
		return nil, err
	}
	if err = f.Sync(); err != nil {
		return nil, err
	}
	committed = true
	return &Result{PublicKey: pub, Directory: abs}, nil
}
func JSON(r *Result) []byte { b, _ := json.Marshal(r); return b }
