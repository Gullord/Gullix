package desktopinit

import (
	JettyNat "core/jetty_nat"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIdentityCreationRefusesOverwriteAndDoesNotExposeSecrets(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	result, err := Create(dir, "我的电脑")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := JettyNat.LoadConfig(JettyNat.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Common.Name != "我的电脑" || cfg.Lighthouse.AutoConnect || !cfg.Common.WhiteListMode {
		t.Fatal("unsafe defaults")
	}
	output := string(JSON(result))
	if strings.Contains(output, cfg.Key.PrivateKey) || strings.Contains(output, cfg.Key.PassKey) {
		t.Fatal("secret in output")
	}
	before, _ := os.ReadFile(filepath.Join(dir, "config/core.ini"))
	if _, err = Create(dir, "replacement"); err == nil {
		t.Fatal("overwrote identity")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "config/core.ini"))
	if string(before) != string(after) {
		t.Fatal("identity changed")
	}
}
func TestInvalidNameDoesNotCreateIdentity(t *testing.T) {
	for _, name := range []string{"", "null", "bad|name", "bad\nname", "[KeyConfig]", " name"} {
		dir := t.TempDir()
		if _, err := Create(dir, name); err == nil {
			t.Fatalf("accepted %q", name)
		}
		if _, err := os.Stat(filepath.Join(dir, "config/core.ini")); !os.IsNotExist(err) {
			t.Fatal("created file for invalid name")
		}
	}
}
