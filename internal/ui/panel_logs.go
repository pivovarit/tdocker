package ui

import (
	"context"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/pivovarit/tdocker/internal/docker"
)

type logsState struct {
	visible        bool
	lines          []string
	container      string
	containerID    string
	scroll         scrollState
	allMode        bool
	gen            int
	cancel         context.CancelFunc
	searching      bool
	searchQuery    string
	timestamps     bool
	wrap           bool
	grepMode       bool
	isCompose      bool
	composeProject string
}

func (m App) closeLogs() App {
	if m.logs.cancel != nil {
		m.logs.cancel()
	}
	m.logs = logsState{scroll: scrollState{autoScroll: true}}
	m.table.SetHeight(m.tableHeight())
	return m
}

func (m App) restartLogs() (tea.Model, tea.Cmd) {
	if m.logs.cancel != nil {
		m.logs.cancel()
	}
	m.logs.lines = nil
	m.logs.scroll = scrollState{autoScroll: true}
	m.logs.gen++
	ctx, cancel := context.WithCancel(m.ctx)
	m.logs.cancel = cancel
	tail := logsTailDefault
	if m.logs.allMode {
		tail = "all"
	}
	grep := ""
	if m.logs.grepMode {
		grep = m.logs.searchQuery
	}
	return m, m.client.StartLogs(ctx, docker.LogsOpts{
		ContainerID:    m.logs.containerID,
		ComposeProject: m.logs.composeProject,
		Tail:           tail,
		Timestamps:     m.logs.timestamps,
		Grep:           grep,
		Gen:            m.logs.gen,
	})
}

func (m App) logsFiltered() []string {
	if m.logs.searchQuery == "" || m.logs.grepMode {
		return m.logs.lines
	}
	q := strings.ToLower(m.logs.searchQuery)
	out := make([]string, 0, len(m.logs.lines))
	for _, line := range m.logs.lines {
		if strings.Contains(strings.ToLower(stripEscapes(line)), q) {
			out = append(out, line)
		}
	}
	return out
}

const logsIndent = 2

type logsRow struct {
	ts     string
	indent int
	text   string
}

func (m App) logsViewHeight() int { return m.logsPanelHeight() - 2 }

func (m App) logsRows() []logsRow { return m.layoutLogs(m.logsFiltered()) }

func (m App) logsRowCount() int {
	if m.logs.wrap {
		return len(m.logsRows())
	}
	return len(m.logsFiltered())
}

// logsVisibleRows returns the rows in the current viewport. Without wrapping,
// a line is exactly one row, so only the visible lines have to be laid out.
func (m App) logsVisibleRows() []logsRow {
	if m.logs.wrap {
		return visible(m.logsRows(), m.logs.scroll.offset, m.logsViewHeight())
	}
	return m.layoutLogs(visible(m.logsFiltered(), m.logs.scroll.offset, m.logsViewHeight()))
}

func visible[T any](items []T, offset, height int) []T {
	start := min(offset, len(items))
	return items[start:min(start+height, len(items))]
}

func (m App) layoutLogs(lines []string) []logsRow {
	width := m.width - logsIndent
	rows := make([]logsRow, 0, len(lines))
	for _, line := range lines {
		ts, text := "", line
		if m.logs.timestamps {
			if t, rest, ok := strings.Cut(line, " "); ok {
				ts, text = t, rest
			}
		}
		prefix := 0
		if ts != "" {
			prefix = ansi.StringWidth(ts) + 1
		}
		avail := width - prefix
		if width <= 0 || avail <= 0 {
			rows = append(rows, logsRow{ts: ts, text: text})
			continue
		}
		if !m.logs.wrap {
			rows = append(rows, logsRow{ts: ts, text: ansi.Truncate(text, avail, "…")})
			continue
		}
		indent := prefix
		if avail < 10 {
			indent = 0
		}
		parts := strings.Split(ansi.Wrap(text, avail, ""), "\n")
		rows = append(rows, logsRow{ts: ts, text: parts[0]})
		for _, p := range parts[1:] {
			rows = append(rows, logsRow{indent: indent, text: p})
		}
	}
	return rows
}

func (m App) logsScrollToBottom() App {
	m.logs.scroll.offset = max(0, m.logsRowCount()-m.logsViewHeight())
	return m
}

func (m App) logsFollowTail() App {
	if m.logs.scroll.autoScroll {
		return m.logsScrollToBottom()
	}
	return m
}

func (m App) logsClampScroll() App {
	if m.logs.scroll.autoScroll {
		return m.logsScrollToBottom()
	}
	m.logs.scroll.offset = min(m.logs.scroll.offset, max(0, m.logsRowCount()-m.logsViewHeight()))
	return m
}

func (m App) handleLogsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.logs.searching {
		return m.handleLogsSearchKey(msg)
	}
	if msg.String() == "ctrl+g" && m.grepSupported && m.logs.searchQuery != "" && !m.logs.isCompose {
		m.logs.grepMode = !m.logs.grepMode
		return m.restartLogs()
	}
	switch msg.Code {
	case tea.KeyEsc:
		if m.logs.searchQuery != "" {
			return m.clearLogsSearch()
		}
		m = m.closeLogs()
	case 'l':
		m = m.closeLogs()
	case '/':
		m.logs.searching = true
	case 'f':
		m.logs.allMode = !m.logs.allMode
		return m.restartLogs()
	case 't':
		if msg.Text == "T" {
			m.logs.timestamps = !m.logs.timestamps
			return m.restartLogs()
		}
	case 'w':
		m.logs.wrap = !m.logs.wrap
		m = m.logsClampScroll()
	default:
		m.logs.scroll, _ = m.logs.scroll.handleKey(msg, m.logsRowCount(), m.logsViewHeight())
	}
	return m, nil
}

func (m App) clearLogsSearch() (tea.Model, tea.Cmd) {
	wasGrep := m.logs.grepMode
	m.logs.searchQuery = ""
	m.logs.grepMode = false
	m.logs.scroll = scrollState{autoScroll: true}
	if wasGrep {
		return m.restartLogs()
	}
	return m.logsScrollToBottom(), nil
}

func (m App) confirmLogsSearch() App {
	m.logs.searching = false
	if m.logs.searchQuery != "" {
		m.logs.scroll = scrollState{}
	}
	return m
}

func (m App) handleLogsSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.Code {
	case tea.KeyEsc:
		m.logs.searching = false
		m.logs.searchQuery = ""
		m.logs.scroll = scrollState{autoScroll: true}
		m = m.logsScrollToBottom()
	case tea.KeyEnter:
		m = m.confirmLogsSearch()
	case tea.KeyBackspace:
		if len(m.logs.searchQuery) > 0 {
			m.logs.searchQuery = trimLastRune(m.logs.searchQuery)
		}
		m.logs.scroll = scrollState{}
	case tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyEnd:
		m = m.confirmLogsSearch()
		return m.handleLogsKey(msg)
	default:
		if msg.Text != "" {
			m.logs.searchQuery += msg.Text
			m.logs.scroll = scrollState{}
		}
	}
	return m, nil
}

var escapeRe = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

func stripEscapes(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	return escapeRe.ReplaceAllString(s, "")
}

// textOffsets returns the offset in s of every byte of stripEscapes(s).
func textOffsets(s string) []int {
	offsets := make([]int, 0, len(s))
	pos := 0
	for _, esc := range append(escapeRe.FindAllStringIndex(s, -1), []int{len(s), len(s)}) {
		for ; pos < esc[0]; pos++ {
			offsets = append(offsets, pos)
		}
		pos = esc[1]
	}
	return offsets
}

func highlightMatches(s, query string) string {
	if query == "" {
		return logsLineStyle.Render(s)
	}
	// Matching on strings.ToLower(s) would yield offsets that don't apply to s,
	// as lowercasing can change the byte length of a character.
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(query))
	if err != nil {
		return logsLineStyle.Render(s)
	}
	text := stripEscapes(s)
	offsets := textOffsets(s)
	var b strings.Builder
	pos := 0
	colour := ""
	for _, match := range re.FindAllStringIndex(text, -1) {
		start, end := offsets[match[0]], offsets[match[1]-1]+1
		if start > pos {
			b.WriteString(logsLineStyle.Render(colour + s[pos:start]))
		}
		b.WriteString(logsHighlightStyle.Render(text[match[0]:match[1]]))
		// The highlight resets the line's own colours, so set them again.
		colour = strings.Join(escapeRe.FindAllString(s[:end], -1), "")
		pos = end
	}
	b.WriteString(logsLineStyle.Render(colour + s[pos:]))
	return b.String()
}

func (m App) renderLogsPanel() string {
	logsModeLabel := " (last 200)"
	if m.logs.allMode {
		logsModeLabel = " (all)"
	}
	if m.logs.timestamps {
		logsModeLabel += " (timestamps)"
	}
	if m.logs.wrap {
		logsModeLabel += " (wrap)"
	}
	composeLabel := ""
	if m.logs.isCompose {
		composeLabel = " (compose)"
	}
	searchLabel := ""
	if m.logs.searchQuery != "" || m.logs.searching {
		prefix := " [/"
		if m.logs.grepMode {
			prefix = " [grep: "
		}
		searchLabel = prefix + m.logs.searchQuery
		if m.logs.searching {
			searchLabel += "▌"
		}
		searchLabel += "]"
	}
	rows := m.logsVisibleRows()
	query := m.logs.searchQuery
	return m.renderPanel(" Logs: "+m.logs.container+composeLabel+logsModeLabel+searchLabel, func(b *strings.Builder) {
		maxLines := m.logsViewHeight()
		pad := strings.Repeat(" ", logsIndent)
		for _, row := range rows {
			switch {
			case row.ts != "":
				b.WriteString(logsTimestampStyle.Render(pad+row.ts) + " " + highlightMatches(row.text, query))
			default:
				b.WriteString(highlightMatches(pad+strings.Repeat(" ", row.indent)+row.text, query))
			}
			b.WriteString("\n")
		}
		panelPad(b, len(rows), maxLines)
	})
}
