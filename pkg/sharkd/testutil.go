package sharkd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// WriteFakeSharkd puts a script named sharkd first in PATH.
// It is used for tests.
func WriteFakeSharkd(t *testing.T, script string) {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(script), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimLeft(line, "\t")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sharkd")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+strings.Join(lines, "\n")+"\n"), 0o755); err != nil {
		t.Fatalf("write fake sharkd: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
