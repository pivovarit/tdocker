package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestHighlightMatches(t *testing.T) {
	for _, tc := range []struct {
		name, line, query, match string
	}{
		{"case insensitive", "an ERROR here", "error", "ERROR"},
		{"regexp characters are literal", "took 5ms (avg)", "(avg)", "(avg)"},
		{"lowercase form is longer", "ȺȺȺȺ err", "err", "err"},
		{"lowercase form is shorter", "\u212A\u212A err!", "err", "err"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := highlightMatches(tc.line, tc.query)
			if got := ansi.Strip(out); got != tc.line {
				t.Errorf("want text %q unchanged, got %q", tc.line, got)
			}
			if want := logsHighlightStyle.Render(tc.match); !strings.Contains(out, want) {
				t.Errorf("want %q highlighted, got %q", tc.match, out)
			}
		})
	}
}
