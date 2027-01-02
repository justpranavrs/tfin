package app

import "github.com/gdamore/tcell/v2"

// handleFilterInputCapture handles keys pressed while the filter is focused.
func (t *TuiApp) handleFilterInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		t.SetFlexFocus(t.previousPane)
		if err := t.ApplyDisplayFilter(t.filter.GetText()); err != nil {
			t.showErrorModal(err)
		}
	case tcell.KeyTab, tcell.KeyBacktab:
		if t.filterCompletion.hasEntries() {
			return event
		}
		t.resetFilterBackground()
		t.filter.SetText(t.filter.DisplayFilter())
		t.SetFlexFocus(t.previousPane)
	// Return the Escape event back so that the default input handler handles it.
	case tcell.KeyEscape:
		t.filterCompletion.reset()
		return event
	default:
		return event
	}
	return nil
}

// handlePacketListInputCapture handles keys pressed while the packet list pane is focused.
func (t *TuiApp) handlePacketListInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		t.SetFlexFocus(t.details)
		return nil
	}

	switch event.Rune() {
	case 'S':
		t.showSelectedFollowerModal()
		return nil
	default:
		return event
	}
}

// showSelectedFollowerModal opens the follower stream picker for the selected
// packet list row.
func (t *TuiApp) showSelectedFollowerModal() {
	// Row 0 is the header, so packet rows start at 1.
	row, _ := t.packetList.GetSelection()
	if row <= 0 {
		return
	}
	t.showFollowerModal(row - 1)
}

// handleDetailsInputCapture handles keys pressed while the packet details pane
// is focused.
func (t *TuiApp) handleDetailsInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Rune() {
	case 'F':
		t.applyDetailFilter()
	case 'f':
		t.prepareDetailFilter()
	case 'C':
		t.toggleDetailColumn()
	default:
		return event
	}

	return nil
}

// applyDetailFilter applies the selected detail field as the display filter and
// reloads packets.
func (t *TuiApp) applyDetailFilter() {
	filter := t.details.CurrentFilter()
	if filter == "" {
		return
	}

	if err := t.ApplyDisplayFilter(filter); err != nil {
		t.showErrorModal(err)
	}
	t.SetFlexFocus(t.packetList)
}

// prepareDetailFilter opens the prepare filter menu for the selected detail
// field.
func (t *TuiApp) prepareDetailFilter() {
	filter := t.details.CurrentFilter()
	if filter == "" {
		return
	}
	t.showPrepareFilterModal(filter)
}

// toggleDetailColumn toggles the selected detail field as a custom packet list column
// and reloads the first packet window with the new column.
func (t *TuiApp) toggleDetailColumn() {
	ref := t.details.CurrentReference()
	if ref == nil || ref.FieldName == "" {
		return
	}

	if err := t.columns.toggleCustomColumn(ref.FieldName); err != nil {
		t.showErrorModal(err)
		return
	}
	t.ReloadWindow()
}

// hasModalPage reports whether any modal page is currently open.
func (t *TuiApp) hasModalPage() bool {
	if t.root == nil {
		return false
	}
	if t.root.HasPage(errorPage) {
		return true
	}
	if t.root.HasPage(listModalPage) {
		return true
	}
	if t.root.HasPage(commandModalPage) {
		return true
	}
	return t.root.HasPage(keybindsPage)
}

// handleInputCapture handles application-wide key presses that remain active across all pages.
func (t *TuiApp) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	// Let modals handle all keys while visible.
	if t.hasModalPage() {
		return event
	}

	// While the filter input is focused, let all keys through for typing.
	if t.GetFocus() == t.filter {
		return event
	}

	switch event.Rune() {
	case 'q':
		// q quits the application.
		t.Stop()
	case '?':
		// ? opens the keybinds popup.
		t.showKeybindsModal()
	case 'P':
		t.ListProfiles()
	default:
		return event
	}

	return nil
}

// handleFlexInputCapture handles application shortcuts while the main layout
// is focused. Page-local shortcuts belong to the page itself instead.
func (t *TuiApp) handleFlexInputCapture(event *tcell.EventKey) *tcell.EventKey {
	// Let modals handle all keys while visible.
	if t.hasModalPage() {
		return event
	}

	// While the filter input is focused, let all keys through for typing.
	if t.GetFocus() == t.filter {
		return event
	}

	switch event.Key() {
	case tcell.KeyTab:
		t.focusNextPane()
		return nil
	case tcell.KeyBacktab:
		t.focusPreviousPane()
		return nil
	}

	switch event.Rune() {
	case '/':
		// / focuses the filter input.
		t.SetFlexFocus(t.filter)
	case '1':
		// 1 focuses the 'Packets List' pane.
		t.SetFlexFocus(t.packetList)
	case '2':
		// 2 focuses the 'Packets Details' pane.
		t.SetFlexFocus(t.details)
	case '3':
		// 3 focuses the 'Packets Bytes' pane.
		t.SetFlexFocus(t.packetBytes)
	case 'z':
		// z toggles fullscreen for the focused pane.
		t.toggleFullscreen()
	case 'L':
		// L toggles between layouts based on the focused pane.
		t.switchLayout()
	case 'R':
		t.ListFiles()
	case ':':
		// : opens the command input modal.
		t.showCommandModal()
	default:
		return event
	}

	return nil
}

// focusNextPane focuses the pane after the currently focused pane. While
// fullscreen is active, the filter input is skipped because it is not a
// fullscreen pane and remains visible above the expanded pane.
func (t *TuiApp) focusNextPane() {
	switch t.GetFocus() {
	case t.packetList:
		t.SetFlexFocus(t.details)
	case t.details:
		t.SetFlexFocus(t.packetBytes)
	case t.packetBytes:
		t.SetFlexFocus(t.packetList)
	}
}

// focusPreviousPane focuses the pane before the currently focused pane. While
// fullscreen is active, the filter input is skipped for the same reason as
// focusNextPane.
func (t *TuiApp) focusPreviousPane() {
	switch t.GetFocus() {
	case t.packetList:
		t.SetFlexFocus(t.packetBytes)
	case t.details:
		t.SetFlexFocus(t.packetList)
	case t.packetBytes:
		t.SetFlexFocus(t.details)
	}
}
