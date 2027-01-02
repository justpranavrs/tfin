package app

import (
	"fmt"
	"path/filepath"

	"github.com/justpranavrs/tfin/internal/history"
)

// appHistory groups the recent filter, profile and file histories used by the
// application.
type appHistory struct {
	filters  *history.History
	profiles *history.History
	files    *history.History
}

// newAppHistory opens the application histories and records the default profile
// and the initially loaded capture file.
func newAppHistory(filename string) (*appHistory, error) {
	filters, err := history.NewHistory(history.Filters)
	if err != nil {
		return nil, err
	}

	appHist := &appHistory{filters: filters}

	profiles, err := history.NewHistory(history.Profiles)
	if err != nil {
		appHist.close()
		return nil, err
	}
	appHist.profiles = profiles

	if err := profiles.Append("default"); err != nil {
		appHist.close()
		return nil, err
	}

	files, err := history.NewHistory(history.Files)
	if err != nil {
		appHist.close()
		return nil, err
	}
	appHist.files = files

	if filename != "" {
		if err := appHist.appendFile(filename); err != nil {
			appHist.close()
			return nil, err
		}
	}

	return appHist, nil
}

// appendFile records filename in the file history using its absolute path.
func (h *appHistory) appendFile(filename string) error {
	if h == nil || h.files == nil {
		return nil
	}

	path, err := filepath.Abs(filename)
	if err != nil {
		return fmt.Errorf("resolve absolute file path: %w", err)
	}
	return h.files.Append(path)
}

// close closes all opened application histories.
func (h *appHistory) close() {
	if h == nil {
		return
	}
	if h.filters != nil {
		_ = h.filters.Close()
	}
	if h.profiles != nil {
		_ = h.profiles.Close()
	}
	if h.files != nil {
		_ = h.files.Close()
	}
}
