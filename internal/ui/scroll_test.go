package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestScroll_PageKeys(t *testing.T) {
	const content, view = 100, 10
	for _, tc := range []struct {
		name  string
		key   rune
		start scrollState
		want  scrollState
	}{
		{"down", tea.KeyPgDown, scrollState{offset: 20}, scrollState{offset: 30}},
		{"down stops at the bottom and follows", tea.KeyPgDown, scrollState{offset: 85}, scrollState{offset: 90, autoScroll: true}},
		{"up", tea.KeyPgUp, scrollState{offset: 30}, scrollState{offset: 20}},
		{"up stops at the top", tea.KeyPgUp, scrollState{offset: 5}, scrollState{}},
		{"up stops following", tea.KeyPgUp, scrollState{offset: 90, autoScroll: true}, scrollState{offset: 80}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, handled := tc.start.handleKey(tea.KeyPressMsg{Code: tc.key}, content, view)
			if !handled || got != tc.want {
				t.Errorf("want %+v, got %+v (handled=%v)", tc.want, got, handled)
			}
		})
	}
}

func TestScroll_PageKeysWithShortContent(t *testing.T) {
	for _, key := range []rune{tea.KeyPgDown, tea.KeyPgUp} {
		start := scrollState{autoScroll: true}
		if got, _ := start.handleKey(tea.KeyPressMsg{Code: key}, 3, 10); got != start {
			t.Errorf("want %+v unchanged, got %+v", start, got)
		}
	}
}

func TestLogs_PageKeyConfirmsSearch(t *testing.T) {
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "error"
	}
	m := logsOpenWithLines(lines)
	m.height = 30
	m.logs.searching = true
	m.logs.searchQuery = "error"
	m = update(m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.logs.searching {
		t.Error("want the search confirmed")
	}
	if want := m.logsViewHeight(); m.logs.scroll.offset != want {
		t.Errorf("want offset %d, got %d", want, m.logs.scroll.offset)
	}
}
