package app

import (
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/history"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/rivo/tview"
)

// TestNewAppHistoryStoresAbsoluteFile checks that the file history records
// capture files as absolute paths.
func TestNewAppHistoryStoresAbsoluteFile(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_CACHE_HOME", state)
	t.Chdir(t.TempDir())

	appHist, err := newAppHistory("capture.pcap")
	if err != nil {
		t.Fatalf("newAppHistory() error = %v", err)
	}
	t.Cleanup(appHist.close)

	want, err := filepath.Abs("capture.pcap")
	if err != nil {
		t.Fatalf("filepath.Abs() error = %v", err)
	}
	files := appHist.files.Items()
	if len(files) != 1 || files[0] != want {
		t.Fatalf("file history = %v, want [%s]", files, want)
	}
}

// TestHandleInputCaptureOpensRecentFilesModal checks that R opens the recent
// files list modal with the file history items.
func TestHandleInputCaptureOpensRecentFilesModal(t *testing.T) {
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
	if err := fileHistory.Extend([]string{"first.pcap", "second.pcap"}); err != nil {
		t.Fatalf("Extend() error = %v", err)
	}

	tuiApp := newTestTuiApp(t)
	tuiApp.history = &appHistory{files: fileHistory}
	tuiApp.SetFlexFocus(tuiApp.packetList)

	r := tcell.NewEventKey(tcell.KeyRune, 'R', tcell.ModNone)
	if remaining := tuiApp.handleFlexInputCapture(r); remaining != nil {
		t.Fatal("handleFlexInputCapture(R) = event, want nil")
	}
	if !tuiApp.root.HasPage(listModalPage) {
		t.Fatal("handleFlexInputCapture(R) did not open the recent files modal")
	}

	modal, ok := tuiApp.root.GetPage(listModalPage).(*ui.ListModal)
	if !ok {
		t.Fatalf("list modal page = %T, want *ui.ListModal", tuiApp.root.GetPage(listModalPage))
	}
	var list *tview.List
	modal.Focus(func(p tview.Primitive) {
		list, _ = p.(*tview.List)
	})
	if list == nil {
		t.Fatal("list modal does not contain a focused list")
	}
	if got := list.GetItemCount(); got != 2 {
		t.Fatalf("recent files count = %d, want %d", got, 2)
	}
	if mainText, _ := list.GetItemText(0); mainText != "second.pcap" {
		t.Fatalf("recent file[0] = %q, want %q", mainText, "second.pcap")
	}
	if mainText, _ := list.GetItemText(1); mainText != "first.pcap" {
		t.Fatalf("recent file[1] = %q, want %q", mainText, "first.pcap")
	}
}
