package app

import (
	"os"
	"path/filepath"
	"testing"
)

// writeProfileTestConfig writes content to a config path relative to the tfin
// user config directory.
func writeProfileTestConfig(t *testing.T, relPath, content string) {
	t.Helper()

	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir() error = %v", err)
	}
	filename := filepath.Join(userConfigDir, "tfin", relPath)
	if err := os.MkdirAll(filepath.Dir(filename), 0o750); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
}

// TestSwitchProfilePreservesFile verifies that switching profiles keeps the
// current capture file as runtime state.
// This test is added because SwitchProfile() mutates app configuration.
func TestSwitchProfilePreservesFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	writeProfileTestConfig(t, filepath.Join("profiles", "tcp", "config.toml"), `
		[ui.filter]
		debounce_ms = 900
	`)

	tuiApp := newTestTuiApp(t)
	tuiApp.config.File = "capture.pcap"
	tuiApp.config.SSLKeylogFile = "keys.log"
	if err := tuiApp.SwitchProfile("tcp"); err != nil {
		t.Fatalf("SwitchProfile() error = %v", err)
	}
	if tuiApp.config.File != "capture.pcap" {
		t.Fatalf("File = %q, want %q", tuiApp.config.File, "capture.pcap")
	}
	if tuiApp.config.SSLKeylogFile != "keys.log" {
		t.Fatalf("SSLKeylogFile = %q, want %q", tuiApp.config.SSLKeylogFile, "keys.log")
	}
}
