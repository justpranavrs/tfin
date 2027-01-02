package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/backend"
	"github.com/justpranavrs/tfin/internal/history"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// writeFakeSharkd puts a script named sharkd first in PATH.
func writeFakeSharkd(t *testing.T, script string) {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "sharkd")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatalf("write fake sharkd: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestCommandModalExecutesFullscreenCommand verifies that Enter executes the
// matching :fullscreen command from a unique prefix.
func TestCommandModalExecutesFullscreenCommand(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}
	modal.Input().SetText("full")

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if remaining := tuiApp.handleCommandModalInputCapture(enter); remaining != nil {
		t.Fatal("handleCommandModalInputCapture(Enter) = event, want nil")
	}
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Enter did not close the command modal")
	}
	if !tuiApp.layout.Fullscreen {
		t.Fatal(":fullscreen did not toggle fullscreen")
	}
}

// TestCommandModalExecutesKeybindsCommand verifies that the matching
// :keybinds command opens the keybinds modal after closing the command modal.
func TestCommandModalExecutesKeybindsCommand(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}
	modal.Input().SetText("key")

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	tuiApp.handleCommandModalInputCapture(enter)
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Enter did not close the command modal")
	}
	if !tuiApp.root.HasPage(keybindsPage) {
		t.Fatal(":keybinds did not open the keybinds modal")
	}
}

// TestCommandModalUnknownCommandShowsError verifies that an unknown command
// closes the command modal and shows an error modal.
func TestCommandModalUnknownCommandShowsError(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}
	modal.Input().SetText("unknown")

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if remaining := tuiApp.handleCommandModalInputCapture(enter); remaining != nil {
		t.Fatal("handleCommandModalInputCapture(Enter) = event, want nil")
	}
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Enter did not close the command modal")
	}
	if !tuiApp.root.HasPage(errorPage) {
		t.Fatal("unknown command did not open the error modal")
	}
}

// TestCommandModalExecutesProfilesCommand verifies that :profiles <arg>
// switches to the named profile and that missing or unknown profiles show an
// error modal.
func TestCommandModalExecutesProfilesCommand(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	writeProfileTestConfig(t, filepath.Join("profiles", "tcp", "config.toml"), `
		[ui.filter]
		debounce_ms = 900
	`)

	testCases := []struct {
		name         string
		text         string
		wantErr      bool
		wantProfile  string
		wantDebounce int
	}{
		{name: "switches profile", text: "profiles tcp", wantProfile: "tcp", wantDebounce: 900},
		{name: "missing profile", text: "profiles missing", wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tuiApp := newTestTuiApp(t)
			tuiApp.SetFocus(tuiApp.packetList)
			tuiApp.showCommandModal()

			modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
			if !ok {
				t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
			}
			modal.Input().SetText(tc.text)

			enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
			if remaining := tuiApp.handleCommandModalInputCapture(enter); remaining != nil {
				t.Fatal("handleCommandModalInputCapture(Enter) = event, want nil")
			}
			if tuiApp.root.HasPage(commandModalPage) {
				t.Fatal("Enter did not close the command modal")
			}
			if tc.wantErr {
				if !tuiApp.root.HasPage(errorPage) {
					t.Fatal("invalid profiles command did not open the error modal")
				}
				return
			}
			if tuiApp.root.HasPage(errorPage) {
				t.Fatalf("%s opened the error modal", tc.text)
			}
			if tuiApp.config.Profile != tc.wantProfile {
				t.Fatalf("Profile = %q, want %q", tuiApp.config.Profile, tc.wantProfile)
			}
			if tuiApp.config.UI.Filter.DebounceMs != tc.wantDebounce {
				t.Fatalf("DebounceMs = %d, want %d from profile", tuiApp.config.UI.Filter.DebounceMs, tc.wantDebounce)
			}
		})
	}
}

// TestFilesCommand checks that the files command opens the recent files modal
// without arguments and loads the named file otherwise.
func TestFilesCommand(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_CACHE_HOME", state)

	fileHistory, err := history.NewHistory(history.Files)
	if err != nil {
		t.Fatalf("NewHistory() error = %v", err)
	}
	t.Cleanup(func() {
		_ = fileHistory.Close()
	})

	tuiApp := newTestTuiApp(t)
	tuiApp.history = &appHistory{files: fileHistory}
	tuiApp.SetFocus(tuiApp.packetList)

	tuiApp.runCommand("files")
	if !tuiApp.root.HasPage(listModalPage) {
		t.Fatal("files command did not open the recent files modal")
	}

	tuiApp.client = &sharkd.SharkdClient{}
	tuiApp.runCommand("files missing.pcap")
	if !tuiApp.root.HasPage(errorPage) {
		t.Fatal("files command with invalid file did not open the error modal")
	}
}

// TestSetCommand checks that :set sslkeylog <path> updates the config and
// sets the sharkd tls.keylog_file preference.
func TestSetCommand(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_CACHE_HOME", state)

	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		read -r _
		echo '{"jsonrpc":"2.0","id":1,"result":{"status":"OK"}}'
		read -r _
		echo '{"jsonrpc":"2.0","id":2,"result":{"status":"OK"}}'
	`)

	client, err := backend.NewClient(t.Context())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() {
		_ = backend.Close(client)
	})

	tuiApp := newTestTuiApp(t)
	tuiApp.client = client
	tuiApp.SetFocus(tuiApp.packetList)

	tuiApp.runCommand("set sslkeylog /tmp/keys.log")

	if tuiApp.root.HasPage(errorPage) {
		t.Fatal("set command opened the error modal")
	}
	if got, want := tuiApp.config.SSLKeylogFile, "/tmp/keys.log"; got != want {
		t.Fatalf("SSLKeylogFile = %q, want %q", got, want)
	}
}

// TestSetCommandErrors checks that invalid set commands show an error modal.
func TestSetCommandErrors(t *testing.T) {
	t.Parallel()

	tests := []string{
		"set",
		"set sslkeylog",
		"set unknown value",
	}

	for _, text := range tests {
		t.Run(text, func(t *testing.T) {
			t.Parallel()

			tuiApp := newTestTuiApp(t)
			tuiApp.runCommand(text)
			if !tuiApp.root.HasPage(errorPage) {
				t.Fatalf("%q did not open the error modal", text)
			}
		})
	}
}

// TestClearCommand checks that the clear command clears the filter text and
// applied display filter and resets the filter background.
func TestClearCommand(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.filter.SetDisplayFilter("tcp.port == 80")
	tuiApp.applyFilterCheckResult(errors.New("invalid filter"))

	tuiApp.runCommand("clear")

	if got := tuiApp.filter.GetText(); got != "" {
		t.Fatalf("filter text = %q, want empty", got)
	}
	if got := tuiApp.filter.DisplayFilter(); got != "" {
		t.Fatalf("DisplayFilter() = %q, want empty", got)
	}
	if _, got, _ := tuiApp.filter.GetFieldStyle().Decompose(); got != tcell.ColorDefault {
		t.Fatalf("filter background = %v, want default", got)
	}
	if tuiApp.root.HasPage(errorPage) {
		t.Fatal("clear command opened the error modal")
	}
}
