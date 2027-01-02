package app

import (
	"fmt"

	"github.com/justpranavrs/tfin/internal/backend"
)

// ListFiles lists the recently used capture files in a list modal.
func (t *TuiApp) ListFiles() {
	if t.history == nil || t.history.files == nil {
		t.showErrorModal(fmt.Errorf("list files: could not find file history"))
		return
	}

	files := t.history.files.Items()
	onSelect := func(selected int) {
		if err := t.LoadFile(files[selected]); err != nil {
			t.showErrorModal(err)
		}
	}

	t.showListModal("Recent Files", files, onSelect)
}

// LoadFile loads filename into sharkd, resets the display filter, reloads the
// packets and records the file in the history.
func (t *TuiApp) LoadFile(filename string) error {
	if err := backend.Load(t.client, filename); err != nil {
		return fmt.Errorf("load file: %w", err)
	}
	t.config.File = filename

	t.filter.SetDisplayFilter("")
	t.resetFilterBackground()
	t.RefreshWindow()

	return t.history.appendFile(filename)
}
