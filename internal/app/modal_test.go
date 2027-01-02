package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/rivo/tview"
)

// TestCommandModalClosesWhenCleared verifies that ':' opens the command modal
// and that clearing its text removes the page and restores focus.
func TestCommandModalClosesWhenCleared(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFlexFocus(tuiApp.packetList)

	colon := tcell.NewEventKey(tcell.KeyRune, ':', tcell.ModNone)
	if remaining := tuiApp.handleFlexInputCapture(colon); remaining != nil {
		t.Fatal("handleFlexInputCapture(:) = event, want nil")
	}
	if !tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("handleFlexInputCapture(:) did not open the command modal")
	}

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}

	modal.Input().SetText("w")
	if !tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("non-empty command text closed the command modal")
	}

	modal.Input().SetText("")
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("clearing command text did not close the command modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing command modal = %T, want packet list", got)
	}
}

// TestCommandModalClosesOnEscape verifies that Escape closes the command modal
// and restores focus.
func TestCommandModalClosesOnEscape(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFlexFocus(tuiApp.packetList)

	colon := tcell.NewEventKey(tcell.KeyRune, ':', tcell.ModNone)
	if remaining := tuiApp.handleFlexInputCapture(colon); remaining != nil {
		t.Fatal("handleFlexInputCapture(:) = event, want nil")
	}
	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}

	// The root's Focus delegate focuses the new top page in the running app;
	// simulate that here since the test root is not attached to the app.
	tuiApp.SetFocus(modal)

	escape := tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	modal.InputHandler()(escape, func(tview.Primitive) {})
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Escape did not close the command modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing command modal = %T, want packet list", got)
	}
}

// TestCommandModalClosesOnBackspaceWhenEmpty verifies that Backspace on empty
// command text closes the command modal and restores focus.
func TestCommandModalClosesOnBackspaceWhenEmpty(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFlexFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}

	backspace := tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone)
	modal.Input().InputHandler()(backspace, func(tview.Primitive) {})
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Backspace on empty command did not close the command modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing command modal = %T, want packet list", got)
	}
}
