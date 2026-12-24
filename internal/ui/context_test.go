package ui

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/pivovarit/tdocker/internal/docker"
)

var testContexts = []docker.Context{
	{Name: "default", Current: true, Description: "Current DOCKER_HOST based"},
	{Name: "remote", Current: false, Description: "Remote server"},
}

func TestContextPicker_XKey_CallsFetchContexts(t *testing.T) {
	mc := newStubClient()
	fetched := false
	mc.fetchContexts = func() tea.Cmd {
		fetched = true
		return func() tea.Msg { return nil }
	}
	m := modelWithMock(mc, nil)
	update(m, runeKey("X"))
	if !fetched {
		t.Error("want FetchContexts called on X key")
	}
}

func TestContextPicker_ContextsMsg_SetsCurrentContext(t *testing.T) {
	m := modelWithSorted(nil)
	got := update(m, docker.ContextsMsg(testContexts))
	if got.ctxPicker.current != "default" {
		t.Errorf("want ctxPicker.current=%q, got %q", "default", got.ctxPicker.current)
	}
	if got.ctxPicker.visible {
		t.Error("want ctxPicker.visible=false when not requested")
	}
}

func TestContextPicker_ContextsMsg_OpensPicker(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.requested = true
	got := update(m, docker.ContextsMsg(testContexts))
	if !got.ctxPicker.visible {
		t.Error("want ctxPicker.visible=true after ContextsMsg")
	}
}

func TestContextPicker_ContextsMsg_CursorOnCurrentContext(t *testing.T) {
	contexts := []docker.Context{
		{Name: "other", Current: false},
		{Name: "active", Current: true},
	}
	m := modelWithSorted(nil)
	m.ctxPicker.requested = true
	got := update(m, docker.ContextsMsg(contexts))
	if got.ctxPicker.cursor != 1 {
		t.Errorf("want ctxPicker.cursor=1 (active context), got %d", got.ctxPicker.cursor)
	}
}

func TestContextPicker_EscClosesPicker(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	got := update(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if got.ctxPicker.visible {
		t.Error("want ctxPicker.visible=false after esc")
	}
	if got.ctxPicker.contexts != nil {
		t.Error("want ctxPicker.contexts cleared after esc")
	}
}

func TestContextPicker_JKey_MovesCursorDown(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	m.ctxPicker.cursor = 0
	got := update(m, runeKey("j"))
	if got.ctxPicker.cursor != 1 {
		t.Errorf("want ctxPicker.cursor=1 after j, got %d", got.ctxPicker.cursor)
	}
}

func TestContextPicker_DownKey_MovesCursorDown(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	m.ctxPicker.cursor = 0
	got := update(m, tea.KeyPressMsg{Code: tea.KeyDown})
	if got.ctxPicker.cursor != 1 {
		t.Errorf("want ctxPicker.cursor=1 after down, got %d", got.ctxPicker.cursor)
	}
}

func TestContextPicker_KKey_MovesCursorUp(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	m.ctxPicker.cursor = 1
	got := update(m, runeKey("k"))
	if got.ctxPicker.cursor != 0 {
		t.Errorf("want ctxPicker.cursor=0 after k, got %d", got.ctxPicker.cursor)
	}
}

func TestContextPicker_CursorDoesNotUnderflow(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	m.ctxPicker.cursor = 0
	got := update(m, runeKey("k"))
	if got.ctxPicker.cursor != 0 {
		t.Errorf("want ctxPicker.cursor=0 (no underflow), got %d", got.ctxPicker.cursor)
	}
}

func TestContextPicker_CursorDoesNotOverflow(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	m.ctxPicker.cursor = len(testContexts) - 1
	got := update(m, runeKey("j"))
	if got.ctxPicker.cursor != len(testContexts)-1 {
		t.Errorf("want ctxPicker.cursor=%d (no overflow), got %d", len(testContexts)-1, got.ctxPicker.cursor)
	}
}

func TestContextPicker_Enter_CallsSwitchContext(t *testing.T) {
	mc := newStubClient()
	var gotName string
	mc.switchContext = func(name string) tea.Cmd {
		gotName = name
		return func() tea.Msg { return nil }
	}
	m := modelWithMock(mc, nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	m.ctxPicker.cursor = 1
	update(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if gotName != "remote" {
		t.Errorf("want SwitchContext(%q), got %q", "remote", gotName)
	}
}

func TestContextPicker_SwitchMsg_ClosesAndRefreshes(t *testing.T) {
	mc := newStubClient()
	mc.fetchContainers = func(_ bool) tea.Cmd {
		return func() tea.Msg { return nil }
	}
	m := modelWithMock(mc, nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	got, cmd := m.Update(docker.ContextSwitchMsg{})
	app := got.(App)
	if app.ctxPicker.visible {
		t.Error("want ctxPicker.visible=false after switch")
	}
	if !app.fetch.loading {
		t.Error("want loading=true after switch")
	}
	if cmd == nil {
		t.Error("want non-nil fetch cmd after switch")
	}
}

func TestContextPicker_SwitchMsg_ErrorSetsErr(t *testing.T) {
	m := modelWithSorted(nil)
	m.ctxPicker.visible = true
	m.ctxPicker.contexts = testContexts
	got := update(m, docker.ContextSwitchMsg{Err: errors.New("permission denied")})
	if got.err == nil {
		t.Error("want err set on switch failure")
	}
	if got.ctxPicker.visible {
		t.Error("want ctxPicker.visible=false even on error")
	}
}

type bgStream struct {
	ctx context.Context
	gen int
}

func modelRecordingStreams(stats, events *[]bgStream) App {
	record := func(into *[]bgStream) func(context.Context, int) tea.Cmd {
		return func(ctx context.Context, gen int) tea.Cmd {
			*into = append(*into, bgStream{ctx, gen})
			return func() tea.Msg { return nil }
		}
	}
	mc := newStubClient()
	mc.startAllStats = record(stats)
	mc.startEvents = record(events)
	m := modelWithMock(mc, nil)
	m.Init()
	return m
}

func TestContextPicker_SwitchMsg_RestartsBackgroundStreams(t *testing.T) {
	var stats, events []bgStream
	m := modelRecordingStreams(&stats, &events)
	m.inlineStats["old"] = docker.StatsEntry{ID: "old"}

	got := update(m, docker.ContextSwitchMsg{})

	for _, s := range []struct {
		name    string
		streams []bgStream
		gen     int
	}{
		{"stats", stats, got.bgStatsGen},
		{"events", events, got.bgEventsGen},
	} {
		if len(s.streams) != 2 {
			t.Errorf("%s: want stream restarted once, got %d starts", s.name, len(s.streams))
			continue
		}
		before, after := s.streams[0], s.streams[1]
		if before.ctx.Err() == nil {
			t.Errorf("%s: want old stream cancelled", s.name)
		}
		if after.ctx.Err() != nil {
			t.Errorf("%s: want new stream running", s.name)
		}
		if after.gen == before.gen || after.gen != s.gen {
			t.Errorf("%s: want new current gen, got before=%d after=%d current=%d", s.name, before.gen, after.gen, s.gen)
		}
	}
	if len(got.inlineStats) != 0 {
		t.Errorf("want stats from the old context dropped, got %v", got.inlineStats)
	}
}

func TestContextPicker_SwitchMsg_ErrorKeepsBackgroundStreams(t *testing.T) {
	var stats, events []bgStream
	m := modelRecordingStreams(&stats, &events)

	update(m, docker.ContextSwitchMsg{Err: errors.New("permission denied")})

	if len(stats) != 1 || len(events) != 1 {
		t.Fatalf("want no restarts, got %d stats and %d events starts", len(stats), len(events))
	}
	if stats[0].ctx.Err() != nil || events[0].ctx.Err() != nil {
		t.Error("want streams still running after a failed switch")
	}
}
