package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func press(m App, key rune, times int) App {
	for range times {
		m = update(m, tea.KeyPressMsg{Code: key})
	}
	return m
}

func visibleTexts(m App) []string {
	var out []string
	for _, row := range m.logsVisibleRows() {
		out = append(out, ansi.Strip(row.text))
	}
	return out
}

func TestLogs_HorizontalScroll(t *testing.T) {
	m := logsWrapModel([]string{"0123456789abcdefghijklmnopqrstuvwxyz", "short"}, 22)

	m = press(m, tea.KeyRight, 1)
	got := visibleTexts(m)
	if want := "…bcdefghijklmnopqrs…"; got[0] != want {
		t.Errorf("want %q, got %q", want, got[0])
	}
	if got[1] != "" {
		t.Errorf("want the short line scrolled out, got %q", got[1])
	}

	m = press(m, tea.KeyRight, 5)
	if got, want := visibleTexts(m)[0], "…hijklmnopqrstuvwxyz"; got != want {
		t.Errorf("want to stop at the end of the longest line: %q, got %q", want, got)
	}

	m = press(m, tea.KeyLeft, 5)
	if got, want := visibleTexts(m)[0], "0123456789abcdefghi…"; got != want {
		t.Errorf("want to be back at the start: %q, got %q", want, got)
	}
}

func TestLogs_HorizontalScroll_KeepsTimestampAndColour(t *testing.T) {
	ts := "2026-12-15T10:00:00Z"
	m := logsWrapModel([]string{ts + " \x1b[31m" + strings.Repeat("a", 30) + "END\x1b[0m"}, 43)
	m.logs.timestamps = true
	m = press(m, tea.KeyRight, 5)
	row := m.logsVisibleRows()[0]
	if row.ts != ts {
		t.Errorf("want the timestamp to stay, got %q", row.ts)
	}
	if !strings.HasPrefix(row.text, "\x1b[31m") || !strings.HasSuffix(ansi.Strip(row.text), "END") {
		t.Errorf("want the red end of the line, got %q", row.text)
	}
}

func TestLogs_HorizontalScroll_ReachesEndOfLineWithTabs(t *testing.T) {
	m := logsWrapModel([]string{"\tat " + strings.Repeat("a", 40) + "END"}, 22)
	m = press(m, tea.KeyRight, 10)
	line := strings.Split(ansi.Strip(m.renderLogsPanel()), "\n")[2]
	if !strings.HasSuffix(line, "END") || ansi.StringWidth(line) > m.width {
		t.Errorf("want the end of the line within %d columns, got %q", m.width, line)
	}
}

func TestLogs_HorizontalScroll_RightDoesNotJumpBackOnShorterLines(t *testing.T) {
	m := logsWrapModel([]string{"short"}, 22)
	m.logs.xOffset = 20
	if m = press(m, tea.KeyRight, 1); m.logs.xOffset != 20 {
		t.Errorf("want offset 20 kept, got %d", m.logs.xOffset)
	}
}

func TestLogs_HorizontalScroll_WrapResetsAndDisablesIt(t *testing.T) {
	m := logsWrapModel([]string{strings.Repeat("a", 100)}, 22)
	m = press(m, tea.KeyRight, 2)
	m = update(m, runeKey("w"))
	m = press(m, tea.KeyRight, 1)
	if m.logs.xOffset != 0 {
		t.Errorf("want offset 0 while wrapping, got %d", m.logs.xOffset)
	}
}
