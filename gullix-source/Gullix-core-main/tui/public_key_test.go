package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"core/desktopinit"
	"github.com/gdamore/tcell/v2"
	"gopkg.in/ini.v1"
)

func TestSettingsShowLocalPublicKeyOffline(t *testing.T) {
	for _, tc := range []struct {
		lang  language
		title string
		width int
	}{
		{chinese, "本机公钥", 46},
		{english, "Local public key", 116},
	} {
		t.Run(string(tc.lang), func(t *testing.T) {
			s, m := simulatedTerminal(t, tc.width, 26)
			m.prefs.Language = tc.lang
			identity, err := desktopinit.Create(m.host.dir, "Offline-Identity")
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := ini.Load(filepath.Join(m.host.dir, "config", "core.ini"))
			if err != nil {
				t.Fatal(err)
			}
			m.id, err = readIdentity(m.host.dir)
			if err != nil {
				t.Fatal(err)
			}

			press(m, tcell.KeyRune, '7')
			m.draw(s)
			if !strings.Contains(screenText(s), tc.title) {
				t.Fatal("Settings did not show the local public key row")
			}
			for range indexRow(m.settingsRows(), "local-public-key") {
				press(m, tcell.KeyDown, 0)
			}
			press(m, tcell.KeyEnter, 0)
			if m.overlay == nil || m.overlay.title != tc.title {
				t.Fatal("Enter did not open the local public key")
			}
			m.draw(s)
			shown := strings.Join(strings.Fields(screenText(s)), "")
			if !strings.Contains(shown, identity.PublicKey) {
				t.Fatal("The terminal did not render the full public key")
			}
			for _, name := range []string{"PrivateKey", "PassKey"} {
				secret := cfg.Section("KeyConfig").Key(name).String()
				if secret == "" || strings.Contains(shown, secret) {
					t.Fatalf("Expected a stored %s value to be absent from the display", name)
				}
			}
		})
	}
}

func TestSettingsPublicKeyUnavailable(t *testing.T) {
	s, m := simulatedTerminal(t, 70, 26)
	m.prefs.Language = english
	for _, key := range []string{"", "invalid-public-key"} {
		m.id.key = key
		m.navigate(settingsPage)
		m.draw(s)
		if shown := screenText(s); !strings.Contains(shown, "Local public key") || !strings.Contains(shown, "Unavailable") {
			t.Fatal("Settings did not show the public key as unavailable")
		}
		rows := m.settingsRows()
		m.choose(rows[indexRow(rows, "local-public-key")])
		m.draw(s)
		shown := screenText(s)
		if !strings.Contains(shown, "Create an identity under Local identity") || strings.Contains(shown, "invalid-public-key") {
			t.Fatal("The terminal did not explain how to open an identity")
		}
		press(m, tcell.KeyEsc, 0)
	}
}
