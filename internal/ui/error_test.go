package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/pivovarit/tdocker/internal/docker"
)

func TestError_FailedOperationSurvivesRefresh(t *testing.T) {
	containers := []docker.Container{runningContainer}
	for name, msg := range map[string]tea.Msg{
		"stop":   docker.StopMsg{Err: errors.New("stop failed")},
		"delete": docker.DeleteMsg{ID: runningContainer.ID, Err: errors.New("delete failed")},
	} {
		m := update(modelWithSorted(containers), msg)
		m = update(m, docker.ContainersMsg(containers))
		if out := m.View().Content; !strings.Contains(out, name+" failed") {
			t.Errorf("%s: want the error shown until dismissed", name)
		}
		m = update(m, runeKey("q"))
		if out := m.View().Content; strings.Contains(out, name+" failed") {
			t.Errorf("%s: want the error gone after q", name)
		}
	}
}

func TestError_PassingErrorClearsOnNextFetch(t *testing.T) {
	for name, msg := range map[string]tea.Msg{
		"fetch":      docker.ErrMsg{Err: errors.New("it failed")},
		"exec shell": docker.ExecDoneMsg{Err: errors.New("it failed")},
	} {
		m := update(modelWithSorted([]docker.Container{runningContainer}), msg)
		if out := m.View().Content; !strings.Contains(out, "it failed") {
			t.Errorf("%s: want the error shown", name)
		}
		m = update(m, docker.ContainersMsg([]docker.Container{runningContainer}))
		if out := m.View().Content; strings.Contains(out, "it failed") {
			t.Errorf("%s: want the error gone once containers load", name)
		}
	}
}

func TestError_FailedFetchKeepsOperationError(t *testing.T) {
	m := modelWithSorted([]docker.Container{runningContainer})
	m = update(m, docker.StopMsg{Err: errors.New("stop failed")})
	m = update(m, docker.ErrMsg{Err: errors.New("daemon down")})
	m = update(m, docker.ContainersMsg([]docker.Container{runningContainer}))
	if out := m.View().Content; !strings.Contains(out, "stop failed") {
		t.Error("want the operation error still shown")
	}
}

func TestError_QDismissesErrorBeforeClosingPanel(t *testing.T) {
	m := logsOpenWithLines([]string{"line"})
	m = update(m, docker.StopMsg{Err: errors.New("stop failed")})
	m = update(m, runeKey("q"))
	if out := m.View().Content; strings.Contains(out, "stop failed") {
		t.Error("want the error dismissed")
	}
	if !m.logs.visible {
		t.Error("want the logs still open")
	}
}

func TestError_NewActionClearsPreviousError(t *testing.T) {
	renaming := func(m App) App {
		m.rename = renameState{active: true, id: runningContainer.ID, input: "new"}
		return m
	}
	for name, act := range map[string]func(App) App{
		"pause":  func(m App) App { return update(m, runeKey("P")) },
		"rename": func(m App) App { return update(renaming(m), tea.KeyPressMsg{Code: tea.KeyEnter}) },
		"debug":  func(m App) App { return update(m, docker.ExecDoneMsg{}) },
	} {
		m := modelWithMock(newStubClient(), []docker.Container{runningContainer})
		m = update(m, docker.StopMsg{Err: errors.New("stop failed")})
		if m = act(m); m.err != nil {
			t.Errorf("%s: want the previous error cleared, got %v", name, m.err)
		}
	}
}
