package devicename

import (
	"core/auth"
	"gopkg.in/ini.v1"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTagsReplaceOldAccountAndBoundLength(t *testing.T) {
	if got := Tagged("我的Windows电脑#old", "panda", ""); got != "我的Windows电脑#panda" {
		t.Fatal(got)
	}
	if got := Tagged("我的Windows电脑", "panda", "deadbeef"); got != "我的Windows电脑#panda-deadbeef" {
		t.Fatal(got)
	}
	if !Valid(Tagged(strings.Repeat("中", 64), strings.Repeat("a", 32), "abcd1234")) {
		t.Fatal("tag exceeds name limit")
	}
}
func TestHashLabelRoundTripPreservesKeys(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "config"), 0700)
	pub, priv, _ := auth.GenerateKeyPair()
	path := filepath.Join(dir, "config/core.ini")
	original := "[KeyConfig]\nPublicKey = " + pub + "\nPrivateKey = " + priv + "\n[CommonConfig]\nname = old\n[TunConfig]\nOn = false\n[Extra]\nKeep = retained\n"
	os.WriteFile(path, []byte(original), 0600)
	if err := Save(dir, "我的Windows电脑#panda"); err != nil {
		t.Fatal(err)
	}
	cfg, err := ini.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Section("CommonConfig").Key("name").String() != "我的Windows电脑#panda" || cfg.Section("KeyConfig").Key("PrivateKey").String() != priv || cfg.Section("Extra").Key("Keep").String() != "retained" {
		t.Fatal("tag or unrelated fields changed")
	}
}
