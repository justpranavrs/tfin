package app

import (
	"fmt"
	"net"
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/backend"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

const conversationsPage = "conv"

// conversationProtocol describes one selectable conversation protocol option.
type conversationProtocol struct {
	name string
	tap  sharkd.TapType
}

// conversationProtocols is the data for the table "options", which allows to choose conversations
// based on protocols.
var conversationProtocols = []conversationProtocol{
	{name: "Ethernet", tap: sharkd.TapTypeConvEthernet},
	{name: "IPv4", tap: sharkd.TapTypeConvIPv4},
	{name: "IPv6", tap: sharkd.TapTypeConvIPv6},
	{name: "TCP", tap: sharkd.TapTypeConvTCP},
	{name: "UDP", tap: sharkd.TapTypeConvUDP},
}

// conversationHeaders is displayed at top of the conversations table as headers.
var conversationHeaders = []string{
	"Source",
	"Destination",
	"RX Frames",
	"RX Bytes",
	"TX Frames",
	"TX Bytes",
	"Start",
	"Stop",
}

// conversationsView is the conversations page layout. The protocol options sit
// above the table showing the currently selected conversation type.
type conversationsView struct {
	*tview.Flex

	options       *tview.Table
	table         *tview.Table
	conversations map[sharkd.TapType][]sharkd.TapConversation
	previousFocus tview.Primitive
}

// newConversationsView builds the conversations layout with the protocol
// options above the conversation table.
func newConversationsView(conversations map[sharkd.TapType][]sharkd.TapConversation) *conversationsView {
	options := tview.NewTable().
		SetBorders(false).
		SetSelectable(false, true).
		SetEvaluateAllRows(true)
	options.SetBorder(true)
	options.SetTitle("Protocols")
	options.SetTitleAlign(tview.AlignLeft)
	for column, protocol := range conversationProtocols {
		options.SetCell(0, column, tview.NewTableCell(protocol.name).
			SetAlign(tview.AlignCenter).
			SetExpansion(1))
	}

	table := tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 1).
		SetEvaluateAllRows(true)
	table.SetBorder(true)
	table.SetTitle("Conversations")
	table.SetTitleAlign(tview.AlignLeft)

	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(options, 3, 0, true).
		AddItem(table, 0, 1, false)

	view := &conversationsView{
		Flex:          flex,
		options:       options,
		table:         table,
		conversations: conversations,
	}

	options.SetSelectionChangedFunc(func(_, column int) {
		view.selectProtocol(column)
	})
	options.Select(0, 0)
	view.selectProtocol(0)

	return view
}

// selectProtocol displays the conversations for the protocol option at index.
func (v *conversationsView) selectProtocol(index int) {
	if index < 0 || index >= len(conversationProtocols) {
		return
	}
	populateConversationTable(v.table, v.conversations[conversationProtocols[index].tap])
}

// populateConversationTable replaces the rows of table with conversations.
func populateConversationTable(table *tview.Table, conversations []sharkd.TapConversation) {
	table.Clear()
	for column, header := range conversationHeaders {
		table.SetCell(0, column, tview.NewTableCell(tview.Escape(header)).
			SetSelectable(false).
			SetExpansion(1))
	}

	for row, conversation := range conversations {
		values := []string{
			conversationEndpoint(conversation.SourceAddress, conversation.SourcePort),
			conversationEndpoint(conversation.DestinationAddress, conversation.DestinationPort),
			strconv.FormatUint(conversation.RXFrames, 10),
			strconv.FormatUint(conversation.RXBytes, 10),
			strconv.FormatUint(conversation.TXFrames, 10),
			strconv.FormatUint(conversation.TXBytes, 10),
			fmt.Sprintf("%.6f", conversation.Start),
			fmt.Sprintf("%.6f", conversation.Stop),
		}
		for column, value := range values {
			table.SetCell(row+1, column, tview.NewTableCell(tview.Escape(value)))
		}
	}

	table.ScrollToBeginning()
	if len(conversations) > 0 {
		table.Select(1, 0)
	} else {
		table.Select(0, 0)
	}
}

// conversationEndpoint formats an address and optional port for display.
func conversationEndpoint(address, port string) string {
	if port == "" {
		return address
	}
	return net.JoinHostPort(address, port)
}

// showConversationsPage fetches all conversation types and displays the
// conversations page over the main layout.
func (t *TuiApp) showConversationsPage() {
	if t.root == nil {
		return
	}

	conversations, err := backend.ReadConversations(t.client)
	if err != nil {
		t.showErrorModal(err)
		return
	}

	view := newConversationsView(conversations)
	view.previousFocus = t.GetFocus()

	view.SetInputCapture(t.handleConversationsInputCapture(view))
	view.options.SetInputCapture(t.handleConversationOptionsInputCapture(view))

	t.root.AddAndSwitchToPage(conversationsPage, view, true)
	t.SetFocus(view.options)
}

// closeConversationsPage removes the conversations page and restores focus.
func (t *TuiApp) closeConversationsPage(view *conversationsView) {
	if t.root == nil || !t.root.HasPage(conversationsPage) {
		return
	}

	t.root.RemovePage(conversationsPage)
	if view.previousFocus != nil {
		t.SetFocus(view.previousFocus)
	}
}

// handleConversationsInputCapture returns the input capture for view, handling
// its page-local navigation and closing keys.
func (t *TuiApp) handleConversationsInputCapture(view *conversationsView) func(*tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			t.closeConversationsPage(view)
			return nil
		case tcell.KeyTab, tcell.KeyBacktab:
			if t.GetFocus() == view.options {
				t.SetFocus(view.table)
			} else {
				t.SetFocus(view.options)
			}
			return nil
		}

		return event
	}
}

// handleConversationOptionsInputCapture returns the input capture for the
// protocol options, moving focus to the conversation table on Enter.
func (t *TuiApp) handleConversationOptionsInputCapture(view *conversationsView) func(*tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			t.SetFocus(view.table)
			return nil
		}
		return event
	}
}
