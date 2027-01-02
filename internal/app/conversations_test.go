package app

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/backend"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// TestConversationsPage checks that the conversations page fetches all
// conversation types, switches protocol options, and restores focus on close.
func TestConversationsPage(t *testing.T) {
	response := `{
		"jsonrpc": "2.0",
		"id": 1,
		"result": {
			"taps": [
				{
					"tap": "conv:UDP",
					"type": "conv",
					"proto": "UDP",
					"convs": [
						{
							"saddr": "192.168.1.10",
							"daddr": "192.168.1.1",
							"sport": "58164",
							"dport": "53",
							"rxf": 1,
							"rxb": 98,
							"txf": 1,
							"txb": 71,
							"start": 0.164432,
							"stop": 0.342976
						}
					]
				},
				{
					"tap": "conv:TCP",
					"type": "conv",
					"proto": "TCP",
					"convs": [
						{
							"saddr": "192.168.1.10",
							"daddr": "192.168.1.100",
							"sport": "58164",
							"dport": "80",
							"rxf": 3,
							"rxb": 214,
							"txf": 5,
							"txb": 307,
							"start": 0.490748,
							"stop": 1.042065
						},
						{
							"saddr": "192.168.1.12",
							"daddr": "192.168.1.102",
							"sport": "55452",
							"dport": "80",
							"rxf": 3,
							"rxb": 214,
							"txf": 5,
							"txb": 311,
							"start": 2.973340,
							"stop": 3.672657
						}
					]
				},
				{
					"tap": "conv:IPv6",
					"type": "conv",
					"proto": "IPv6",
					"convs": []
				},
				{
					"tap": "conv:IPv4",
					"type": "conv",
					"proto": "IPv4",
					"convs": [
						{
							"saddr": "192.168.1.10",
							"daddr": "192.168.1.1",
							"rxf": 12,
							"rxb": 864,
							"txf": 12,
							"txb": 690,
							"start": 0.164432,
							"stop": 23.135927
						}
					]
				},
				{
					"tap": "conv:Ethernet",
					"type": "conv",
					"proto": "Ethernet",
					"convs": [
						{
							"saddr": "02:00:00:00:00:0a",
							"daddr": "Broadcast",
							"rxf": 0,
							"rxb": 0,
							"txf": 6,
							"txb": 252,
							"start": 0,
							"stop": 22.642281
						}
					]
				}
			]
		}
	}`

	sharkd.WriteFakeSharkd(t, fmt.Sprintf(`
		echo 'Hello in child.' >&2
		IFS= read -r request
		printf '%%s\n' '%s'
		IFS= read -r _
		printf '%%s\n' '{"jsonrpc":"2.0","id":2,"result":{"status":"OK"}}'
	`, response))

	client, err := backend.NewClient(t.Context())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() {
		_ = backend.Close(client)
	})

	tuiApp := newTestTuiApp(t)
	tuiApp.client = client
	tuiApp.SetFlexFocus(tuiApp.packetList)

	tuiApp.runCommand("conv")
	if !tuiApp.root.HasPage(conversationsPage) {
		t.Fatal("conv command did not open the conversations page")
	}

	view, ok := tuiApp.root.GetPage(conversationsPage).(*conversationsView)
	if !ok {
		t.Fatalf("conversations page = %T, want *conversationsView", tuiApp.root.GetPage(conversationsPage))
	}
	if got := tuiApp.GetFocus(); got != view.options {
		t.Fatalf("conversations page focus = %T, want options table", got)
	}

	// The first option, Ethernet, is selected initially.
	assertConversationRows(t, view, 1)
	if got := view.table.GetCell(1, 0).Text; got != "02:00:00:00:00:0a" {
		t.Fatalf("ethernet source = %q, want 02:00:00:00:00:0a", got)
	}
	if got := view.table.GetCell(1, 1).Text; got != "Broadcast" {
		t.Fatalf("ethernet destination = %q, want Broadcast", got)
	}

	// Selecting TCP switches to the TCP conversations and includes ports.
	view.options.Select(0, 3)
	assertConversationRows(t, view, 2)
	if got := view.table.GetCell(1, 0).Text; got != "192.168.1.10:58164" {
		t.Fatalf("TCP source = %q, want 192.168.1.10:58164", got)
	}
	if got := view.table.GetCell(1, 1).Text; got != "192.168.1.100:80" {
		t.Fatalf("TCP destination = %q, want 192.168.1.100:80", got)
	}

	// IPv6 has no conversations but keeps its header row.
	view.options.Select(0, 2)
	assertConversationRows(t, view, 0)

	capture := view.GetInputCapture()
	if capture == nil {
		t.Fatal("conversations view has no input capture")
	}

	// Tab moves focus to the conversation table and back.
	tab := tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)
	if remaining := capture(tab); remaining != nil {
		t.Fatal("conversations input capture(Tab) = event, want nil")
	}
	if got := tuiApp.GetFocus(); got != view.table {
		t.Fatalf("focus after Tab = %T, want conversation table", got)
	}
	capture(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone))
	if got := tuiApp.GetFocus(); got != view.options {
		t.Fatalf("focus after Backtab = %T, want options table", got)
	}

	// Escape closes the page and restores focus to the previous pane.
	escape := tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	if remaining := capture(escape); remaining != nil {
		t.Fatal("conversations input capture(Escape) = event, want nil")
	}
	if tuiApp.root.HasPage(conversationsPage) {
		t.Fatal("Escape did not close the conversations page")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing conversations page = %T, want packet list", got)
	}
}

// assertConversationRows checks that the conversation table has the expected
// number of data rows in addition to its header row.
func assertConversationRows(t *testing.T, view *conversationsView, want int) {
	t.Helper()

	if got := view.table.GetRowCount(); got != want+1 {
		t.Fatalf("conversation table rows = %d, want %d", got, want+1)
	}
}
