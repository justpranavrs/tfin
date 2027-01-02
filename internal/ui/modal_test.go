package ui

import (
	"strings"
	"testing"

	"github.com/rivo/tview"
)

// TestTruncateFront checks that text longer than width is truncated at the
// front with an ellipsis while preserving the end.
func TestTruncateFront(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		text  string
		width int
		want  string
	}{
		{name: "fits", text: "short", width: 10, want: "short"},
		{name: "exact width", text: "exact", width: 5, want: "exact"},
		{name: "truncated", text: "abcdefgh", width: 5, want: "…efgh"},
		{name: "path", text: "/home/user/me/momo.pcap", width: 10, want: "…momo.pcap"},
		{name: "zero width", text: "text", width: 0, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := truncateFront(tt.text, tt.width); got != tt.want {
				t.Fatalf("truncateFront(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
			}
		})
	}
}

// TestCreateListModalTruncatesFromFront checks that long items in a list modal
// keep their tail and start with an ellipsis.
func TestCreateListModalTruncatesFromFront(t *testing.T) {
	t.Parallel()

	longPath := "/home/user/justpranavrs/2027/january/super-long-directory-name-for-this-new-year-resolution/new-year.pcap"
	modal := CreateListModal("Files", []string{longPath}, nil, nil)

	var list *tview.List
	modal.Focus(func(p tview.Primitive) {
		list, _ = p.(*tview.List)
	})
	if list == nil {
		t.Fatal("list modal does not contain a focused list")
	}

	got, _ := list.GetItemText(0)
	if !strings.HasPrefix(got, frontEllipsis) {
		t.Fatalf("item text = %q, want leading ellipsis", got)
	}
	if !strings.HasSuffix(got, "new-year.pcap") {
		t.Fatalf("item text = %q, want filename suffix", got)
	}
	if width := tview.TaggedStringWidth(got); width > listModalTextWidth {
		t.Fatalf("item width = %d, want at most %d", width, listModalTextWidth)
	}
}

// TestCreateCommandModal checks the command input label and that text changes
// are forwarded to the onChange callback.
func TestCreateCommandModal(t *testing.T) {
	t.Parallel()

	var changed string
	modal := CreateCommandModal(nil, func(text string) {
		changed = text
	}, nil)
	if got, want := modal.Input().GetLabel(), ":"; got != want {
		t.Fatalf("Input().GetLabel() = %q, want %q", got, want)
	}

	modal.Input().SetText("wqa")
	if got, want := modal.Input().GetText(), "wqa"; got != want {
		t.Fatalf("Input().GetText() = %q, want %q", got, want)
	}
	if got, want := changed, "wqa"; got != want {
		t.Fatalf("onChange text = %q, want %q", got, want)
	}
}
