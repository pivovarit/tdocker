package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func logsWrapModel(lines []string, width int) App {
	m := logsOpenWithLines(lines)
	m.width = width
	m.height = 40
	return m
}

func TestLogsRows_NoWrap_OneRowPerLine(t *testing.T) {
	m := logsWrapModel([]string{strings.Repeat("a", 50), "short"}, 20)
	rows := m.logsRows()
	if len(rows) != 2 {
		t.Fatalf("want 2 rows without wrap, got %d", len(rows))
	}
}

func TestLogsRows_Wrap_SplitsLongLine(t *testing.T) {
	m := logsWrapModel([]string{strings.Repeat("a", 50)}, 20)
	m.logs.wrap = true
	rows := m.logsRows()
	if len(rows) != 3 {
		t.Fatalf("want 3 rows with wrap, got %d", len(rows))
	}
	var joined string
	for _, r := range rows {
		joined += r.text
	}
	if joined != strings.Repeat("a", 50) {
		t.Errorf("wrapped rows lost content: %q", joined)
	}
}

func TestLogsRows_Wrap_TimestampContinuationAligned(t *testing.T) {
	ts := "2026-12-15T10:00:00Z"
	m := logsWrapModel([]string{ts + " " + strings.Repeat("b", 60)}, 50)
	m.logs.wrap = true
	m.logs.timestamps = true
	rows := m.logsRows()
	if len(rows) < 2 {
		t.Fatalf("want wrapped rows, got %d", len(rows))
	}
	if rows[0].ts != ts {
		t.Errorf("want first row ts=%q, got %q", ts, rows[0].ts)
	}
	if rows[1].ts != "" || rows[1].indent != len(ts)+1 {
		t.Errorf("want continuation indent %d, got ts=%q indent=%d", len(ts)+1, rows[1].ts, rows[1].indent)
	}
}

func TestLogs_WKey_TogglesWrap(t *testing.T) {
	m := logsWrapModel([]string{"x"}, 80)
	got := update(m, runeKey("w"))
	if !got.logs.wrap {
		t.Fatal("want wrap=true after w")
	}
	got = update(got, runeKey("w"))
	if got.logs.wrap {
		t.Fatal("want wrap=false after second w")
	}
}

func TestLogs_Wrap_AutoScrollLandsOnLastRow(t *testing.T) {
	m := logsWrapModel(nil, 20)
	m.logs.wrap = true
	m.logs.scroll = scrollState{autoScroll: true}
	viewH := m.logsPanelHeight() - 2
	for i := 0; i < viewH; i++ {
		m.logs.lines = append(m.logs.lines, "short")
	}
	m = m.logsFollowTail()
	m.logs.lines = append(m.logs.lines, strings.Repeat("z", 50))
	m = m.logsFollowTail()
	want := len(m.logsRows()) - viewH
	if m.logs.scroll.offset != want {
		t.Errorf("want offset=%d (last row visible), got %d", want, m.logs.scroll.offset)
	}
}

func TestLogs_Render_NoWrap_TruncatesToWidth(t *testing.T) {
	m := logsWrapModel([]string{strings.Repeat("a", 200)}, 40)
	out := m.renderLogsPanel()
	for _, l := range strings.Split(out, "\n") {
		if w := ansi.StringWidth(l); w > 40 {
			t.Errorf("rendered line exceeds width 40: %d", w)
		}
	}
	if !strings.Contains(out, "…") {
		t.Error("want ellipsis on truncated line")
	}
}

func TestLogs_Render_Wrap_FitsWidthAndPanelHeight(t *testing.T) {
	m := logsWrapModel([]string{strings.Repeat("a", 200)}, 40)
	m.logs.wrap = true
	out := m.renderLogsPanel()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > 40 {
			t.Errorf("rendered line exceeds width 40: %d", w)
		}
	}
	if len(lines) != m.logsPanelHeight() {
		t.Errorf("want %d panel lines, got %d", m.logsPanelHeight(), len(lines))
	}
}

func TestLogs_ToggleWrap_ClampsOffset(t *testing.T) {
	m := logsWrapModel([]string{strings.Repeat("a", 500)}, 20)
	m.logs.wrap = true
	m.logs.scroll = scrollState{offset: 20}
	got := update(m, runeKey("w"))
	if got.logs.scroll.offset != 0 {
		t.Errorf("want offset clamped to 0 after disabling wrap, got %d", got.logs.scroll.offset)
	}
}
