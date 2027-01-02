package app

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/backend"
	"github.com/justpranavrs/tfin/internal/ui"
)

// command describes a command that can be run from the command modal.
type command struct {
	name string
	run  func(args []string)
}

// commands returns all commands available in the command modal.
func (t *TuiApp) commands() []command {
	return []command{
		{name: "quit", run: func([]string) { t.Stop() }},
		{name: "fullscreen", run: func([]string) { t.toggleFullscreen() }},
		{name: "keybinds", run: func([]string) { t.showKeybindsModal() }},
		{name: "profiles", run: func(args []string) {
			if len(args) == 0 {
				t.ListProfiles()
				return
			}
			if len(args) != 1 {
				t.showErrorModal(fmt.Errorf("usage: profiles <profile>"))
				return
			}
			if err := t.SwitchProfile(args[0]); err != nil {
				t.showErrorModal(err)
			}
		}},
		{name: "files", run: func(args []string) {
			if len(args) == 0 {
				t.ListFiles()
				return
			}
			if len(args) != 1 {
				t.showErrorModal(fmt.Errorf("usage: files <file>"))
				return
			}
			if err := t.LoadFile(args[0]); err != nil {
				t.showErrorModal(err)
			}
		}},
		{name: "clear", run: func([]string) {
			err := t.ApplyDisplayFilter("")
			if err != nil {
				t.showErrorModal(err)
			}
		}},
		{name: "conversations", run: func([]string) {
			t.showConversationsPage()
		}},
		{name: "set", run: func(args []string) {
			if len(args) == 0 {
				t.showErrorModal(fmt.Errorf("usage: set <option> <value>"))
				return
			}
			switch args[0] {
			case "sslkeylog":
				if len(args) != 2 {
					t.showErrorModal(fmt.Errorf("usage: set sslkeylog <path>"))
					return
				}
				if err := backend.SetSSLKeylogFile(t.client, args[1]); err != nil {
					t.showErrorModal(err)
					return
				}
				t.config.SSLKeylogFile = args[1]
			default:
				t.showErrorModal(fmt.Errorf("unknown setting: %s", args[0]))
			}
		}},
	}
}

// handleCommandModalInputCapture handles keys pressed while the command modal is focused.
// Pressing Enter closes the modal and executes the entered command; pressing
// Backspace on empty text closes the modal like Escape.
func (t *TuiApp) handleCommandModalInputCapture(event *tcell.EventKey) *tcell.EventKey {
	if t.root == nil {
		return event
	}

	modal, ok := t.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		return event
	}

	switch event.Key() {
	case tcell.KeyEnter:
		text := modal.Input().GetText()
		t.closeCommandModal()
		t.runCommand(text)
		return nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if modal.Input().GetText() == "" {
			t.closeCommandModal()
			return nil
		}
	}

	return event
}

// runCommand parses text and runs the matching command.
func (t *TuiApp) runCommand(text string) {
	args := strings.Fields(text)
	if len(args) == 0 {
		t.showErrorModal(fmt.Errorf("invalid command: %s", text))
		return
	}
	name, commandArgs := args[0], args[1:]
	commands := t.commands()

	// Prefer an exact match so aliases that share a prefix remain reachable.
	selected := -1
	for i, cmd := range commands {
		if cmd.name == name {
			selected = i
			break
		}
	}

	if selected == -1 {
		var matches []int
		for i, cmd := range commands {
			if strings.HasPrefix(cmd.name, name) {
				matches = append(matches, i)
			}
		}

		switch {
		case len(matches) == 0:
			t.showErrorModal(fmt.Errorf("unknown command: %s", name))
			return
		case len(matches) > 1:
			names := make([]string, len(matches))
			for i, index := range matches {
				names[i] = commands[index].name
			}
			t.showErrorModal(fmt.Errorf("ambiguous command %q: matches %s", name, strings.Join(names, ", ")))
			return
		default:
			selected = matches[0]
		}
	}

	commands[selected].run(commandArgs)
}
