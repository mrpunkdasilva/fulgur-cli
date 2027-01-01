package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mrpunkdasilva/fulgur-cli/internal/agents"
)

type agentsRefreshMsg struct {
	convs []agents.Conversation
	live  bool
	err   string
}

type agentsDispatchMsg struct {
	conv agents.Conversation
	err  string
}

func (m *Model) initAgentsTab() {
	m.agentClient = agents.NewClientFromEnv()
	m.agentRoster = agents.DefaultRoster()
	m.agentModel = "flash"
	m.agentLive = m.agentClient.Available()
	st := agents.LoadLocalState(m.root)
	m.agentConvs = st.Conversations
	m.agentFeed = st.Feed
	if len(m.agentFeed) == 0 {
		mode := "LOCAL TEST MODE"
		if m.agentLive {
			mode = "LIVE Antigravity LS"
		}
		m.agentFeed = []agents.FeedEvent{{
			Time: time.Now().Format("15:04:05"),
			Kind: "info",
			Text: fmt.Sprintf("Agent Deck ready (%s). [p] PO · [a] Architect · [n] Selected role", mode),
		}}
	}
}

func (m Model) cmdRefreshAgents() tea.Cmd {
	client := m.agentClient
	root := m.root
	return func() tea.Msg {
		if client != nil && client.Available() {
			convs, err := client.ListConversations(30)
			if err != nil {
				return agentsRefreshMsg{live: true, err: err.Error()}
			}
			return agentsRefreshMsg{convs: convs, live: true}
		}
		st := agents.LoadLocalState(root)
		return agentsRefreshMsg{convs: st.Conversations, live: false}
	}
}

func (m Model) cmdDispatchAgent(roleID, project, model, task string) tea.Cmd {
	client := m.agentClient
	return func() tea.Msg {
		if client == nil || !client.Available() {
			return agentsDispatchMsg{err: "LS offline"}
		}
		conv, err := client.CreateConversation(agents.CreateRequest{
			Role:    roleID,
			Project: project,
			Model:   model,
			Task:    task,
		})
		if err != nil {
			return agentsDispatchMsg{err: err.Error()}
		}
		return agentsDispatchMsg{conv: conv}
	}
}

func (m *Model) appendAgentFeed(kind, text string) {
	m.agentFeed = append([]agents.FeedEvent{{
		Time: time.Now().Format("15:04:05"),
		Kind: kind,
		Text: text,
	}}, m.agentFeed...)
	if len(m.agentFeed) > 50 {
		m.agentFeed = m.agentFeed[:50]
	}
}

func (m *Model) persistLocalAgents() {
	if m.agentLive {
		return
	}
	_ = agents.SaveLocalState(m.root, agents.LocalState{
		Conversations: m.agentConvs,
		Feed:          m.agentFeed,
	})
}

func (m *Model) selectedAgentRole() agents.Role {
	if len(m.agentRoster) == 0 {
		return agents.Role{ID: "product-owner", Name: "Product Owner", Short: "PO"}
	}
	idx := clampInt(m.agentCursor, 0, len(m.agentRoster)-1)
	return m.agentRoster[idx]
}

func (m *Model) currentProjectSlug() string {
	if len(m.projects) == 0 || m.selectedProj >= len(m.projects) {
		return ""
	}
	return m.projects[m.selectedProj].Name
}

func (m *Model) cycleAgentModel() {
	switch m.agentModel {
	case "flash":
		m.agentModel = "pro"
	case "pro":
		m.agentModel = "flash_lite"
	default:
		m.agentModel = "flash"
	}
	m.appendAgentFeed("info", "Default model switched to "+m.agentModel)
}

func (m *Model) advanceLocalAgents() bool {
	if m.agentLive {
		return false
	}
	changed := false
	for i := range m.agentConvs {
		c := &m.agentConvs[i]
		if !c.LocalOnly || c.RunState != "RUN_STATE_RUNNING" {
			continue
		}
		c.ProgressPct += 4
		if c.ProgressPct >= 100 {
			c.ProgressPct = 100
			c.RunState = "RUN_STATE_DONE"
			c.UpdateTime = time.Now().Format(time.RFC3339)
			m.appendAgentFeed("done", fmt.Sprintf("[%s] finished: %s", agents.FindRole(c.Role).Short, c.Prompt))
		}
		changed = true
	}
	return changed
}

func (m Model) handleAgentPromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.agentPrompting = false
		m.agentPromptInput = ""
		return m, nil
	case "ctrl+u":
		m.agentPromptInput = ""
		return m, nil
	case "backspace":
		if len(m.agentPromptInput) > 0 {
			r := []rune(m.agentPromptInput)
			m.agentPromptInput = string(r[:len(r)-1])
		}
		return m, nil
	case "enter":
		task := strings.TrimSpace(m.agentPromptInput)
		roleID := m.agentPromptRole
		proj := m.currentProjectSlug()
		model := m.agentModel
		m.agentPrompting = false
		m.agentPromptInput = ""
		if task == "" {
			return m, nil
		}
		if m.agentLive {
			m.appendAgentFeed("info", fmt.Sprintf("Dispatching to %s (%s)...", agents.FindRole(roleID).Short, model))
			return m, m.cmdDispatchAgent(roleID, proj, model, task)
		}
		// Local test mode simulation so PO -> Architect -> Devs flow works immediately
		r := agents.FindRole(roleID)
		conv := agents.Conversation{
			ID:          fmt.Sprintf("local-%d", time.Now().UnixNano()),
			Title:       fmt.Sprintf("[%s] %s", r.Short, truncate(task, 38)),
			Role:        roleID,
			Project:     proj,
			Model:       model,
			Prompt:      task,
			Summary:     agents.BuildPrompt(roleID, proj, task),
			RunState:    "RUN_STATE_RUNNING",
			UpdateTime:  time.Now().Format(time.RFC3339),
			LocalOnly:   true,
			ProgressPct: 6,
		}
		if roleID == "product-owner" {
			conv.RoutedTo = agents.SuggestRoutes(task)
			m.appendAgentFeed("po", fmt.Sprintf("[PO] received task; press [d] to forward to: %s", strings.Join(conv.RoutedTo, ", ")))
		} else if roleID == "architect" {
			m.appendAgentFeed("arch", fmt.Sprintf("[ARCH] analyzing for %s: %s", projOrRoot(proj), task))
		} else {
			m.appendAgentFeed("dev", fmt.Sprintf("[%s] started on %s: %s", r.Short, projOrRoot(proj), task))
		}
		m.agentConvs = append([]agents.Conversation{conv}, m.agentConvs...)
		m.persistLocalAgents()
		return m, nil
	default:
		if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
			m.agentPromptInput += string(msg.Runes)
		}
		return m, nil
	}
}

func (m Model) handleAgentsKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		m.focusRight = false
	case "right", "l":
		m.focusRight = true
	case "up", "k":
		if m.focusRight {
			if m.agentScrollY > 0 {
				m.agentScrollY--
			}
		} else if m.agentCursor > 0 {
			m.agentCursor--
		}
	case "down", "j":
		if m.focusRight {
			m.agentScrollY++
		} else if m.agentCursor < len(m.agentRoster)-1 {
			m.agentCursor++
		}
	case "p":
		m.agentPrompting = true
		m.agentPromptRole = "product-owner"
		m.agentPromptInput = ""
	case "a":
		m.agentPrompting = true
		m.agentPromptRole = "architect"
		m.agentPromptInput = ""
	case "n":
		m.agentPrompting = true
		m.agentPromptRole = m.selectedAgentRole().ID
		m.agentPromptInput = ""
	case "m":
		m.cycleAgentModel()
	case "d":
		// Forward latest PO task to suggested specialist roles
		m.forwardLatestPOTask()
	case "x":
		m.archiveTopConversation()
	case "ctrl+p":
		m.cycleSelectedProject()
	case "r":
		m.appendAgentFeed("info", "Refreshing agent conversations...")
		return m, m.cmdRefreshAgents()
	}
	return m, nil
}

func (m *Model) forwardLatestPOTask() {
	var poConv *agents.Conversation
	for i := range m.agentConvs {
		if m.agentConvs[i].Role == "product-owner" && len(m.agentConvs[i].RoutedTo) > 0 {
			poConv = &m.agentConvs[i]
			break
		}
	}
	if poConv == nil {
		m.appendAgentFeed("err", "No PO task with routes found. Press [p] to send work to the PO first.")
		return
	}
	routes := append([]string{}, poConv.RoutedTo...)
	task := poConv.Prompt
	proj := poConv.Project
	poConv.RoutedTo = nil
	poConv.RunState = "RUN_STATE_DONE"
	poConv.ProgressPct = 100
	for _, roleID := range routes {
		r := agents.FindRole(roleID)
		m.agentConvs = append([]agents.Conversation{{
			ID:          fmt.Sprintf("local-%d-%s", time.Now().UnixNano(), roleID),
			Title:       fmt.Sprintf("[%s] %s", r.Short, truncate(task, 34)),
			Role:        roleID,
			Project:     proj,
			Model:       m.agentModel,
			Prompt:      task,
			RunState:    "RUN_STATE_RUNNING",
			UpdateTime:  time.Now().Format(time.RFC3339),
			LocalOnly:   true,
			ProgressPct: 5,
		}}, m.agentConvs...)
		m.appendAgentFeed("dev", fmt.Sprintf("PO forwarded to [%s]: %s", r.Short, truncate(task, 42)))
	}
	m.persistLocalAgents()
}

func (m *Model) archiveTopConversation() {
	if len(m.agentConvs) == 0 {
		return
	}
	top := m.agentConvs[0]
	if m.agentLive && m.agentClient != nil && m.agentClient.Available() && !top.LocalOnly {
		_ = m.agentClient.ArchiveConversation(top.ID)
	}
	m.agentConvs = m.agentConvs[1:]
	m.appendAgentFeed("info", "Archived: "+top.Title)
	m.persistLocalAgents()
}

func projOrRoot(proj string) string {
	if proj == "" {
		return "workspace"
	}
	return "projects/" + proj
}

func (m Model) renderAgentsView() string {
	budget := m.bodyRowsBudget()
	leftTotalW := 34
	leftInnerW := leftTotalW - 4
	rightInnerW := m.rightPaneInnerWidth(leftTotalW)

	// Left pane: Agent Roster
	leftLines := []string{
		StyleBurntOrange.Render("◆ TEAM ROSTER") + focusBadge(!m.focusRight),
		StyleUmber.Render(strings.Repeat("─", leftInnerW)),
	}

	roleRunCount := map[string]int{}
	for _, c := range m.agentConvs {
		if c.RunState == "RUN_STATE_RUNNING" {
			roleRunCount[c.Role]++
		}
	}

	for i, r := range m.agentRoster {
		cursor := "  "
		name := r.Name
		if i == m.agentCursor {
			cursor = StyleBrightSpark.Render("▸ ")
			name = StyleBrassBold.Render(r.Name)
		}
		badge := StyleMuted.Render("IDLE")
		if cnt := roleRunCount[r.ID]; cnt > 0 {
			badge = StyleTextOK.Render(fmt.Sprintf("RUN×%d", cnt))
		}
		row := fmt.Sprintf("%s%-5s %s %s", cursor, StyleMoltenAmber.Render(r.Short), name, badge)
		leftLines = append(leftLines, row)
	}
	leftLines = append(leftLines,
		"",
		StyleMuted.Render("Realm: "+projOrRoot(m.currentProjectSlug())),
		StyleMuted.Render("Model: "+m.agentModel+" ([m] cycle)"),
		StyleMuted.Render("[Ctrl+P] Switch realm"),
	)

	// Right pane: Live Board & Activity Feed
	modeBadge := StyleTextWarn.Render("LOCAL TEST MODE")
	if m.agentLive {
		modeBadge = StyleTextOK.Render("LIVE: Antigravity LS")
	}
	running := 0
	for _, c := range m.agentConvs {
		if c.RunState == "RUN_STATE_RUNNING" {
			running++
		}
	}

	rightLines := []string{
		fmt.Sprintf("%s  %s  %s%s",
			StyleBurntOrange.Render("◆ AGENT DECK"),
			modeBadge,
			StyleMuted.Render(fmt.Sprintf("Active:%d Total:%d", running, len(m.agentConvs))),
			focusBadge(m.focusRight),
		),
		StyleUmber.Render(strings.Repeat("─", rightInnerW)),
	}

	if m.agentPrompting {
		r := m.selectedAgentRole()
		if m.agentPromptRole != "" {
			r = agents.FindRole(m.agentPromptRole)
		}
		rightLines = append(rightLines,
			StyleBrassBold.Render(fmt.Sprintf("Assign to %s (%s) on %s:", r.Name, r.Short, projOrRoot(m.currentProjectSlug()))),
			StyleBrightSpark.Render("> "+m.agentPromptInput+"█"),
			StyleMuted.Render("[Enter] Dispatch · [Esc] Cancel · [Ctrl+U] Clear"),
			StyleUmber.Render(strings.Repeat("─", rightInnerW)),
		)
	} else {
		selRole := m.selectedAgentRole()
		rightLines = append(rightLines,
			fmt.Sprintf("%s (%s) · %s · %s",
				StyleBrassBold.Render(selRole.LeadAgent),
				StyleMoltenAmber.Render(selRole.Name),
				StyleBadgeCopper.Render(selRole.Squad),
				StyleMuted.Render(selRole.Area),
			),
			StyleMuted.Render("Keys: [p] PO (routes work) · [a] Architect · [n] Selected · [d] Forward PO→Devs · [x] Archive"),
			StyleUmber.Render(strings.Repeat("─", rightInnerW)),
		)
	}

	rightLines = append(rightLines, StyleBurntOrange.Render("ACTIVE CONVERSATIONS / WORKERS"))
	if len(m.agentConvs) == 0 {
		rightLines = append(rightLines, StyleMuted.Render("  (none yet — press [p] for PO, [a] for Architect, or [n] for selected role)"))
	} else {
		maxShow := 10
		if len(m.agentConvs) < maxShow {
			maxShow = len(m.agentConvs)
		}
		for i := 0; i < maxShow; i++ {
			c := m.agentConvs[i]
			stateTag := StyleMuted.Render("IDLE")
			if c.RunState == "RUN_STATE_RUNNING" {
				spin := SparkSpinFrames[(m.frame+i)%len(SparkSpinFrames)]
				stateTag = StyleTextOK.Render(spin + " RUN")
			} else if c.RunState == "RUN_STATE_DONE" {
				stateTag = StyleBrass.Render("✓ DONE")
			}
			prog := ""
			if c.LocalOnly {
				prog = fmt.Sprintf(" %3d%%", c.ProgressPct)
			}
			projLabel := ""
			if c.Project != "" {
				projLabel = " [" + c.Project + "]"
			}
			rightLines = append(rightLines, fmt.Sprintf("  %s%s %s%s", stateTag, prog, c.Title, StyleMuted.Render(projLabel)))
			if len(c.RoutedTo) > 0 {
				rightLines = append(rightLines, "      "+StyleTextWarn.Render("→ PO routes ready ([d]): "+strings.Join(c.RoutedTo, ", ")))
			}
		}
	}

	rightLines = append(rightLines,
		"",
		StyleBurntOrange.Render("LIVE ACTIVITY FEED"),
	)
	for _, ev := range m.agentFeed {
		prefix := StyleMuted.Render(ev.Time)
		text := ev.Text
		switch ev.Kind {
		case "po":
			text = StyleBrassBold.Render(ev.Text)
		case "arch":
			text = StyleMoltenAmber.Render(ev.Text)
		case "dev":
			text = StyleBrightSpark.Render(ev.Text)
		case "done":
			text = StyleTextOK.Render(ev.Text)
		case "err":
			text = StyleTextFail.Render(ev.Text)
		}
		rightLines = append(rightLines, fmt.Sprintf("  %s  %s", prefix, text))
	}

	leftBox := renderFixedBox(leftLines, leftInnerW, budget, 0, !m.focusRight, true)
	rightBox := renderFixedBox(rightLines, rightInnerW, budget, m.agentScrollY, m.focusRight, true)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
