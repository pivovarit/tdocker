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

func TestHighlightMatches_ColouredLine(t *testing.T) {
	const line = "\x1b[36mlevel\x1b[0m=info m31"
	for _, tc := range []struct{ query, match string }{
		{"LEVEL=info", "level=info"},
		{"31", "31"},
		{"m", "m"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			out := highlightMatches(line, tc.query)
			if got, want := ansi.Strip(out), "level=info m31"; got != want {
				t.Errorf("want text %q, got %q", want, got)
			}
			if n := strings.Count(out, logsHighlightStyle.Render(tc.match)); n != 1 {
				t.Errorf("want %q highlighted once, got %d in %q", tc.match, n, out)
			}
		})
	}
}

func TestHighlightMatches_KeepsColourAfterMatch(t *testing.T) {
	out := highlightMatches("\x1b[31mdisk error found\x1b[0m", "error")
	_, after, ok := strings.Cut(out, logsHighlightStyle.Render("error"))
	if !ok || !strings.Contains(after, "\x1b[31m found") {
		t.Errorf("want text after the match to stay red, got %q", out)
	}
}

func TestLogsFiltered_IgnoresColourCodes(t *testing.T) {
	coloured := "\x1b[36mlevel\x1b[0m=info"
	m := logsOpenWithLines([]string{coloured, "port 36"})
	for query, want := range map[string]string{"level=info": coloured, "36": "port 36"} {
		m.logs.searchQuery = query
		if got := m.logsFiltered(); len(got) != 1 || got[0] != want {
			t.Errorf("search %q: want only %q, got %q", query, want, got)
		}
	}
}
