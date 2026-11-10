// Package devicename separates account-labelled display names from network identifiers.
package devicename

import (
	"errors"
	"gopkg.in/ini.v1"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const MaxRunes = 64

func Valid(name string) bool {
	return name != "" && name != "null" && strings.TrimSpace(name) == name && utf8.RuneCountInString(name) <= MaxRunes && !strings.ContainsAny(name, "|\r\n\x00=[];")
}

// Tagged always replaces an old account tag; users cannot claim another username.
func Tagged(name, username, discriminator string) string {
	base := strings.TrimSpace(strings.SplitN(name, "#", 2)[0])
	if base == "" {
		base = "我的Windows电脑"
	}
	tag := "#" + username
	if discriminator != "" {
		tag += "-" + discriminator
	}
	room := MaxRunes - utf8.RuneCountInString(tag)
	if room < 1 {
		return ""
	}
	r := []rune(base)
	if len(r) > room {
		r = r[:room]
	}
	return strings.TrimSpace(string(r)) + tag
}

// Save changes only the display name, preserving keys and unrelated settings.
func Save(dir, name string) error {
	if !Valid(name) {
		return errors.New("设备名称无效")
	}
	path := filepath.Join(dir, "config", "core.ini")
	cfg, err := ini.Load(path)
	if err != nil {
		return err
	}
	if cfg.Section("CommonConfig").Key("name").String() == name {
		return nil
	}
	cfg.Section("CommonConfig").Key("name").SetValue(name)
	f, err := os.CreateTemp(filepath.Dir(path), ".device-name-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err = f.Chmod(0600); err == nil {
		_, err = cfg.WriteTo(f)
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
