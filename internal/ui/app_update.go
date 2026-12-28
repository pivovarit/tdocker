package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/pivovarit/tdocker/internal/docker"
)

func isContainerLifecycleEvent(ev docker.Event) bool {
	if ev.Type != "container" {
		return false
	}
	switch ev.Action {
	case "start", "stop", "die", "kill", "create", "destroy", "pause", "unpause", "rename", "oom":
		return true
	}
	return false
}

func fetchTimerCmd() tea.Cmd {
	return func() tea.Msg {
		time.Sleep(100 * time.Millisecond)
		return fetchTimerTickMsg{}
	}
}

func periodicRefreshCmd() tea.Cmd {
	return tea.Tick(10*time.Second, func(time.Time) tea.Msg {
		return periodicRefreshMsg{}
	})
}

func fetchSlowCmd(gen int) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(30 * time.Second)
		return fetchSlowMsg{gen: gen}
	}
}

func opSlowCmd(gen int) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(10 * time.Second)
		return opSlowMsg{gen: gen}
	}
}

func opDisplayCmd(gen int) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(150 * time.Millisecond)
		return opDisplayMsg{gen: gen}
	}
}

func (m App) startFetch() (App, tea.Cmd) {
	m.fetch.loading = true
	m.fetch.start = time.Now()
	m.fetch.gen++
	m.fetch.slow = false
	return m, tea.Batch(m.client.FetchContainers(m.showAll), fetchTimerCmd(), fetchSlowCmd(m.fetch.gen))
}

func (m App) handleLifecycleMsg(err error) (tea.Model, tea.Cmd) {
	m.op = operationState{}
	m.warnMsg = ""
	if err != nil {
		m.err = err
		return m, nil
	}
	return m.startFetch()
}

func (m App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m = m.rebuildTable(m.currentSelectedID())
		if m.logs.visible {
			m = m.logsClampScroll()
		}
		return m, nil

	case tea.KeyPressMsg:
		m.copiedName = ""
		m.warnMsg = ""
		if msg.String() == keyForceQuit {
			if m.logs.visible {
				m = m.closeLogs()
			}
			return m, tea.Quit
		}
		if msg.String() == keyQuit {
			switch {
			case m.rename.active:
				return m.handleRenameKey(msg)
			case m.filtering:
				return m.handleFilterKey(msg)
			case m.helpVisible:
				m.helpVisible = false
				return m, nil
			case m.logs.searching:
				return m.handleLogsKey(msg)
			case m.shownErr() != nil:
				return m.clearErr(), nil
			case m.logs.visible && m.logs.searchQuery != "":
				return m.clearLogsSearch()
			case m.logs.visible:
				m = m.closeLogs()
				return m, nil
			case m.inspect.visible:
				m = m.closeInspect()
				return m, nil
			case m.diagnostic.visible:
				m = m.closeDiagnostic()
				return m, nil
			case m.stats.visible:
				m = m.closeStats()
				return m, nil
			case m.events.visible:
				m = m.closeEvents()
				return m, nil
			case m.ctxPicker.visible:
				m.ctxPicker = ctxPickerState{}
				return m, nil
			case m.op.kind == OpConfirming:
				m.op = operationState{}
				return m, nil
			case m.filterQuery != "":
				m.filterQuery = ""
				m = m.rebuildTable("")
				return m, nil
			default:
				return m, tea.Quit
			}
		}
		if m.helpVisible {
			if msg.String() == keyHelp || msg.Code == tea.KeyEsc {
				m.helpVisible = false
			}
			return m, nil
		}
		if m.logs.visible {
			return m.handleLogsKey(msg)
		}
		if m.inspect.visible {
			return m.handleInspectKey(msg)
		}
		if m.diagnostic.visible {
			return m.handleDiagnosticKey(msg)
		}
		if m.stats.visible {
			return m.handleStatsKey(msg)
		}
		if m.events.visible {
			return m.handleEventsKey(msg)
		}
		if m.op.kind == OpConfirming {
			return m.handleConfirmKey(msg)
		}
		if m.rename.active {
			return m.handleRenameKey(msg)
		}
		if m.filtering {
			return m.handleFilterKey(msg)
		}
		if m.ctxPicker.visible {
			return m.handleContextKey(msg)
		}
		return m.handleMainKey(msg)

	case fetchTimerTickMsg:
		if m.fetch.loading {
			m.fetch.visible = true
			return m, fetchTimerCmd()
		}
		return m, nil

	case opDisplayMsg:
		if msg.gen == m.opGen && m.op.kind != OpNone && m.op.kind != OpConfirming {
			m.op.visible = true
		}
		return m, nil

	case updateAvailableMsg:
		m.updateAvailable = msg.version
		return m, nil

	case fetchSlowMsg:
		if m.fetch.loading && msg.gen == m.fetch.gen {
			m.fetch.slow = true
		}
		return m, nil

	case opSlowMsg:
		if msg.gen == m.opGen && m.op.kind != OpNone && m.op.kind != OpConfirming {
			m.warnMsg = "Docker is taking a long time to respond…"
		}
		return m, nil

	case docker.ContainersMsg:
		selectedID := m.currentSelectedID()
		m.containers = msg
		m.sorted = docker.Sort(m.containers)
		m.containersByID = indexContainers(m.containers)
		for id := range m.expandedContainers {
			if _, exists := m.containersByID[id]; !exists {
				delete(m.expandedContainers, id)
			}
		}
		m.fetch.loading = false
		m.fetch.visible = false
		m.fetch.slow = false
		m.passingErr = nil
		m = m.rebuildTable(selectedID)
		return m, nil

	case docker.ErrMsg:
		m.passingErr = msg.Err
		m.fetch.loading = false
		m.fetch.visible = false
		m.fetch.slow = false
		return m, nil

	case docker.StopMsg, docker.StartMsg, docker.RestartMsg,
		docker.PauseMsg, docker.UnpauseMsg, docker.RenameMsg,
		docker.ComposeStopMsg, docker.ComposeStartMsg, docker.ComposeRestartMsg:
		return m.handleLifecycleMsg(msg.(docker.LifecycleMsg).GetErr())

	case docker.DeleteMsg:
		m.op = operationState{}
		m.warnMsg = ""
		if msg.Err != nil {
			m.err = msg.Err
			return m, nil
		}
		if msg.Err == nil && m.diagnostic.visible && msg.ID == m.diagnostic.containerID {
			name := m.diagnostic.container
			m = m.closeDiagnostic()
			m.warnMsg = "container " + name + " removed"
		}
		selectedID := m.currentSelectedID()
		kept := m.containers[:0]
		for _, c := range m.containers {
			if c.ID != msg.ID {
				kept = append(kept, c)
			}
		}
		m.containers = kept
		m.sorted = docker.Sort(m.containers)
		m.containersByID = indexContainers(m.containers)
		m = m.rebuildTable(selectedID)
		return m, nil

	case clipboardMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.copiedName = msg.name
		}
		return m, nil

	case docker.LogsLineMsg:
		if m.diagnostic.visible && msg.Gen == m.diagnostic.logsGen {
			m.diagnostic.logs = append(m.diagnostic.logs, msg.Line)
			if len(m.diagnostic.logs) > 50 {
				m.diagnostic.logs = m.diagnostic.logs[len(m.diagnostic.logs)-50:]
			}
			m = m.rebuildDiagnosticLines()
			return m, msg.Next
		}
		if !m.logs.visible || msg.Gen != m.logs.gen {
			return m, nil
		}
		m.logs.lines = append(m.logs.lines, msg.Line)
		m = m.logsFollowTail()
		return m, msg.Next

	case docker.LogsEndMsg:
		if m.diagnostic.visible && msg.Gen == m.diagnostic.logsGen {
			if msg.Err != nil {
				m.diagnostic.logs = append(m.diagnostic.logs, "(logs ended: "+firstLine(msg.Err.Error())+")")
				m = m.rebuildDiagnosticLines()
			}
			return m, nil
		}
		if !m.logs.visible || msg.Gen != m.logs.gen {
			return m, nil
		}
		if msg.Err != nil {
			m.err = msg.Err
			m = m.closeLogs()
		}
		return m, nil

	case docker.InspectMsg:
		if m.diagnostic.visible {
			if msg.Err != nil {
				m.diagnostic.err = msg.Err
				m.diagnostic.loading = false
				return m, nil
			}
			m.diagnostic.data = msg.Data
			m.diagnostic.loading = false
			m = m.rebuildDiagnosticLines()
			return m, nil
		}
		if m.inspect.visible {
			if msg.Err != nil {
				m.err = msg.Err
				m = m.closeInspect()
				return m, nil
			}
			m.inspect.lines = buildInspectLines(msg.Data, m.width)
			return m, nil
		}
		return m, nil

	case docker.ContainerEventsMsg:
		if !m.diagnostic.visible || msg.ContainerID != m.diagnostic.containerID {
			return m, nil
		}
		if msg.Err != nil {
			// Events unavailable — render in section, don't close panel.
			m.diagnostic.events = nil
			m.diagnostic.eventsErr = msg.Err
			m = m.rebuildDiagnosticLines()
			return m, nil
		}
		m.diagnostic.events = appendDiagnosticEvents(nil, msg.Events...)
		m.diagnostic.eventsErr = nil
		m = m.rebuildDiagnosticLines()
		return m, nil

	case docker.ExpandInspectMsg:
		if msg.Err != nil {
			delete(m.expandedContainers, msg.ContainerID)
			m.err = msg.Err
			return m.rebuildTable(m.currentSelectedID()), nil
		}
		m.expandedContainers[msg.ContainerID] = msg.Data
		return m.rebuildTable(m.currentSelectedID()), nil

	case docker.ShellAvailableMsg:
		if !msg.Available {
			m.err = fmt.Errorf("shell not found in container (distroless/scratch image?) - press 'x' to use docker debug")
			return m, nil
		}
		return m, m.client.ExecContainer(msg.ID, msg.Shell)

	case docker.DebugAvailableMsg:
		if !msg.Available {
			m.err = fmt.Errorf("docker debug is not available (requires Docker Desktop or the debug plugin)")
			return m, nil
		}
		return m, m.client.DebugContainer(msg.ID)

	case docker.ExecDoneMsg:
		if msg.Err != nil {
			// Usually just the exit status of the last command in the shell.
			m.passingErr = msg.Err
			return m, nil
		}
		return m.clearErr().startFetch()

	case docker.ContextsMsg:
		m.ctxPicker.contexts = []docker.Context(msg)
		if i := slices.IndexFunc(m.ctxPicker.contexts, func(c docker.Context) bool { return c.Current }); i >= 0 {
			m.ctxPicker.current = m.ctxPicker.contexts[i].Name
			if m.ctxPicker.requested {
				m.ctxPicker.cursor = i
				if i >= ctxPanelMaxRows {
					m.ctxPicker.viewportStart = i - ctxPanelMaxRows + 1
				}
			}
		}
		if m.ctxPicker.requested {
			m.ctxPicker.visible = true
			m.ctxPicker.requested = false
		}
		return m, nil

	case docker.EventLineMsg:
		if msg.Gen != m.bgEventsGen {
			return m, msg.Next
		}
		var inspectCmd tea.Cmd
		// docker ps reports short IDs, docker events full ones.
		if m.diagnostic.visible && strings.HasPrefix(msg.Event.Actor.ID, m.diagnostic.containerID) {
			m.diagnostic.events = appendDiagnosticEvents(m.diagnostic.events, msg.Event)
			m = m.rebuildDiagnosticLines()
			// Health events carry the result, e.g. "health_status: healthy".
			action, _, _ := strings.Cut(msg.Event.Action, ":")
			switch action {
			case "start", "die", "restart", "oom", "health_status":
				inspectCmd = m.client.InspectContainer(m.diagnostic.containerID)
			}
		}
		var debounceCmd tea.Cmd
		opIdle := m.op.kind == OpNone || m.op.kind == OpConfirming
		if !m.fetch.loading && !m.pendingRefresh && opIdle && isContainerLifecycleEvent(msg.Event) {
			m.pendingRefresh = true
			debounceCmd = tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg {
				return autoRefreshMsg{}
			})
		}
		if m.events.visible {
			const maxEvents = 500
			if len(m.events.events) >= maxEvents {
				m.events.events = m.events.events[1:]
			}
			m.events.events = append(m.events.events, msg.Event)
			if m.events.scroll.autoScroll {
				m.events.scroll.offset = max(0, len(m.events.events)-(m.eventsPanelHeight()-2))
			}
		}
		return m, tea.Batch(msg.Next, inspectCmd, debounceCmd)

	case autoRefreshMsg:
		m.pendingRefresh = false
		if !m.fetch.loading {
			return m.startFetch()
		}
		return m, nil

	case periodicRefreshMsg:
		var fetchCmd tea.Cmd
		if !m.fetch.loading {
			m, fetchCmd = m.startFetch()
		}
		return m, tea.Batch(fetchCmd, periodicRefreshCmd())

	case docker.EventEndMsg:
		if msg.Gen != m.bgEventsGen {
			return m, nil
		}
		m.bgEventsGen++
		newGen := m.bgEventsGen
		return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg {
			return bgEventsRestartMsg{gen: newGen}
		})

	case bgEventsRestartMsg:
		if msg.gen != m.bgEventsGen {
			return m, nil
		}
		return m, m.client.StartEvents(m.bgCtx, m.bgEventsGen)

	case docker.StatsLineMsg:
		if msg.Gen != m.bgStatsGen {
			return m, msg.Next
		}
		m.inlineStats[msg.Entry.ID] = msg.Entry
		m.statsDirty = true
		if !m.statsPendingFlush {
			m.statsPendingFlush = true
			return m, tea.Batch(msg.Next, tea.Tick(200*time.Millisecond, func(time.Time) tea.Msg {
				return inlineStatsFlushMsg{}
			}))
		}
		return m, msg.Next

	case inlineStatsFlushMsg:
		m.statsPendingFlush = false
		if m.statsDirty {
			m.statsDirty = false
			if m.showInlineStats {
				m = m.rebuildTable(m.currentSelectedID())
			}
			if m.stats.visible {
				if e, ok := m.inlineStats[m.stats.containerID]; ok {
					if m.stats.entry != nil {
						m.stats.prevEntry = m.stats.entry
					}
					m.stats.entry = &e
					if cpu, ok := parsePercent(e.CPUPerc); ok {
						m.stats.cpuHistory[m.stats.historyPos] = cpu
					}
					if mem, ok := parsePercent(e.MemPerc); ok {
						m.stats.memHistory[m.stats.historyPos] = mem
					}
					m.stats.historyPos = (m.stats.historyPos + 1) % sparklineMaxSamples
					if m.stats.historyLen < sparklineMaxSamples {
						m.stats.historyLen++
					}
				}
			}
		}
		return m, nil

	case docker.StatsEndMsg:
		if msg.Gen != m.bgStatsGen {
			return m, nil
		}
		m.bgStatsGen++
		newGen := m.bgStatsGen
		return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg {
			return bgStatsRestartMsg{gen: newGen}
		})

	case bgStatsRestartMsg:
		if msg.gen != m.bgStatsGen {
			return m, nil
		}
		return m, m.client.StartAllStats(m.bgCtx, m.bgStatsGen)

	case docker.GrepSupportMsg:
		m.grepSupported = msg.Available
		return m, nil

	case docker.ContextSwitchMsg:
		if m.diagnostic.visible {
			m = m.closeDiagnostic()
		}
		m.ctxPicker.visible = false
		m.ctxPicker.contexts = nil
		m.ctxPicker.cursor = 0
		if msg.Err != nil {
			m.err = msg.Err
			return m, nil
		}
		m.err = nil
		// Running docker processes stay connected to the previous context.
		m = m.resetBgContext()
		m.bgStatsGen++
		m.bgEventsGen++
		m.inlineStats = map[string]docker.StatsEntry{}
		m, fetchCmd := m.startFetch()
		return m, tea.Batch(
			fetchCmd,
			m.client.FetchContexts(),
			m.client.StartAllStats(m.bgCtx, m.bgStatsGen),
			m.client.StartEvents(m.bgCtx, m.bgEventsGen),
		)
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	m = m.ensureCursorVisible()
	return m, cmd
}
