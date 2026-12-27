package docker

import (
	"os/exec"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func streamLineLengths(t *testing.T, script string) []int {
	t.Helper()
	type lineMsg struct {
		length int
		next   tea.Cmd
	}
	type endMsg struct{ err error }

	ctx := t.Context()
	next := streamCmd(ctx, exec.CommandContext(ctx, "sh", "-c", script),
		func(line string, next tea.Cmd) tea.Msg { return lineMsg{len(line), next} },
		func(err error) tea.Msg { return endMsg{err} },
	)

	var lengths []int
	for {
		switch msg := next().(type) {
		case lineMsg:
			lengths = append(lengths, msg.length)
			next = msg.next
		case endMsg:
			if msg.err != nil {
				t.Fatalf("stream ended with error after lines %v: %v", lengths, msg.err)
			}
			return lengths
		}
	}
}

func TestStreamCmd_LineOver64KB(t *testing.T) {
	got := streamLineLengths(t, `head -c 100000 /dev/zero | tr '\0' x; echo; echo after`)
	if want := []int{100000, 5}; !slices.Equal(got, want) {
		t.Errorf("want line lengths %v, got %v", want, got)
	}
}

func TestStreamCmd_LineOverMaxIsSplit(t *testing.T) {
	got := streamLineLengths(t, `head -c 1500000 /dev/zero | tr '\0' x; echo; echo after`)
	if want := []int{1 << 20, 1500000 - 1<<20, 5}; !slices.Equal(got, want) {
		t.Errorf("want line lengths %v, got %v", want, got)
	}
}
