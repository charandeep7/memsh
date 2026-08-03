package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestTruncateMiddle(t *testing.T) {
	cases := []struct {
		name string
		in   string
		w    int
		want string
	}{
		{"short unchanged", "git status", 20, "git status"},
		{"exact width unchanged", "abcde", 5, "abcde"},
		{"long cut keeps head and tail", "kubectl get pods -n fleetcard", 15, "kubec.....tcard"},
		{"newline collapses to first line", "line one\nline two", 20, "line one"},
		{"tiny width falls back to tail truncate", "hello world", 3, "he…"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncateMiddle(tc.in, tc.w); got != tc.want {
				t.Errorf("truncateMiddle(%q, %d) = %q, want %q", tc.in, tc.w, got, tc.want)
			}
			if got := lipgloss.Width(truncateMiddle(tc.in, tc.w)); got > tc.w {
				t.Errorf("truncateMiddle(%q, %d) width = %d, want <= %d", tc.in, tc.w, got, tc.w)
			}
		})
	}
}

func newTestPickerModel(items []PickerItem, width int, height int) pickerModel {
	input := textinput.New()
	input.Placeholder = "Search commands"
	input.Focus()
	input.CharLimit = 0
	input.Width = 50

	model := pickerModel{
		title:    "memsh suggestions",
		help:     "Type to filter, Up/Down to move, Enter to select, Esc to cancel",
		input:    input,
		allItems: items,
	}
	model.filtered = model.filterItems()

	updated, _ := model.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return updated.(pickerModel)
}

func TestPickerViewFitsTerminalWidth(t *testing.T) {
	longCommand := "Jul 17 14:52  kubectl --context svcs--prvw--use1 -n fleetcard exec fleetcard--prvw--use1--abcdef1234-x9z2 -- bundle exec rails runner 'puts Fleet.count'"
	items := []PickerItem{
		{Display: longCommand},
		{Display: "Jul 28 12:47  kubectl config use-context svcs--prvw--use1"},
		{Display: "Mar 31 14:32  mtv fleetcard-shell prvw"},
	}

	for _, width := range []int{30, 40, 64, 80, 130} {
		model := newTestPickerModel(items, width, 35)
		// Cursor on the long item: the selected row must fit too.
		model.cursor = 0

		for i, line := range strings.Split(model.View(), "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("terminal width %d: line %d is %d cells wide: %q", width, i, got, line)
			}
		}
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		name string
		in   string
		w    int
		want string
	}{
		{"short unchanged", "git status", 20, "git status"},
		{"exact width unchanged", "abcde", 5, "abcde"},
		{"long cut with ellipsis", "kubectl config use-context", 10, "kubectl c…"},
		{"newline collapses to first line", "line one\nline two", 20, "line one"},
		{"newline then truncate", "a very long first line here\nsecond", 10, "a very lo…"},
		{"tiny width", "hello", 1, "…"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncate(tc.in, tc.w); got != tc.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tc.in, tc.w, got, tc.want)
			}
		})
	}
}
