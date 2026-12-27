package ui

import (
	"strings"
	"testing"

	"github.com/pivovarit/tdocker/internal/docker"
)

const slowWarning = "taking a long time"

func stopInProgress(m App) App {
	m = update(m, runeKey("S"))
	m = update(m, runeKey("y"))
	return update(m, opDisplayMsg{gen: m.opGen})
}

func TestOperation_SlowWarningShownNextToLabel(t *testing.T) {
	m := stopInProgress(modelWithSorted([]docker.Container{runningContainer}))
	m = update(m, opSlowMsg{gen: m.opGen})

	out := m.View().Content
	for _, want := range []string{"Stopping container…", slowWarning} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in view, got:\n%s", want, out)
		}
	}
}

func TestOperation_SlowTimerOfFinishedOperationIgnored(t *testing.T) {
	m := stopInProgress(modelWithSorted([]docker.Container{runningContainer}))
	finishedGen := m.opGen
	m = update(m, docker.StopMsg{})
	m = stopInProgress(m)

	m = update(m, opSlowMsg{gen: finishedGen})
	if m.warnMsg != "" {
		t.Errorf("want no warning from the previous operation's timer, got %q", m.warnMsg)
	}
}

func TestOperation_DeleteClearsSlowWarning(t *testing.T) {
	m := modelWithSorted([]docker.Container{stoppedContainer})
	m = update(m, runeKey("D"))
	m = update(m, runeKey("y"))
	m = update(m, opSlowMsg{gen: m.opGen})
	m = update(m, docker.DeleteMsg{ID: stoppedContainer.ID})
	if m.warnMsg != "" {
		t.Errorf("want warning cleared once the delete finished, got %q", m.warnMsg)
	}
}

func TestOperation_PauseAndUnpauseHaveLabels(t *testing.T) {
	paused := docker.Container{ID: "pause333", Names: "cache", State: docker.StatePaused}
	for _, tc := range []struct {
		container docker.Container
		want      string
	}{
		{runningContainer, "Pausing container…"},
		{paused, "Unpausing container…"},
	} {
		m := update(modelWithSorted([]docker.Container{tc.container}), runeKey("P"))
		m = update(m, opDisplayMsg{gen: m.opGen})
		if out := m.View().Content; !strings.Contains(out, tc.want) {
			t.Errorf("want %q in view, got:\n%s", tc.want, out)
		}
	}
}
