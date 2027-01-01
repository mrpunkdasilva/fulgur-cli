package ui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mrpunkdasilva/fulgur-cli/internal/agents"
	"github.com/mrpunkdasilva/fulgur-cli/internal/checks"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ghlabels"
	"github.com/mrpunkdasilva/fulgur-cli/internal/inspector"
	"github.com/mrpunkdasilva/fulgur-cli/internal/scaffold"
	"github.com/mrpunkdasilva/fulgur-cli/internal/status"
)

type tabID int

const (
	tabDeck tabID = iota
	tabLens
	tabForge
	tabChronicle
	tabConduit
	tabAgents
	tabCount = 6
)

type tickMsg time.Time

type auditResultMsg struct {
	lines []string
	err   string
}

type forgeField struct {
	label       string
	value       string
	placeholder string
}

type blueprintKind struct {
	name   string
	desc   string
	fields []forgeField
}

// Model holds the full interactive Bubble Tea state for Fulgur's 5-tab Command Deck.
type Model struct {
	root       string
	version    string
	rootErr    string
	width      int
	height     int
	frame      int
	activeTab  tabID
	focusRight bool // false = left list has ↑/↓ focus; true = right pane has ↑/↓ scroll focus

	// Projects, live filter & cached dossier
	allProjects  []status.ProjectStatus
	projects     []status.ProjectStatus
	filterQuery  string
	filtering    bool
	selectedProj int
	curDossier   inspector.ProjectDossier
	deckScrollY  int

	// Tab 2: Storm-Glass Lens & scrollable report viewport
	scanning    bool
	outputLines []string
	auditErr    string
	scrollY     int

	// Tab 3: Clockwork Forge (7 project-aware blueprints)
	blueprints  []blueprintKind
	bpIndex     int
	fieldCursor int
	forgeDryRun bool
	forgeBurst  int
	forgeStatus string
	forgeIsErr  bool

	// Tab 4: Scrum Chronicle (live Sprint tasks & Backlog stories)
	sprintFile    string
	sprintTasks   []inspector.SprintTask
	stories       []inspector.BacklogStory
	storyCursor   int
	taskCursor    int
	addingStory   bool
	newStoryTitle string
	scrumNotice   string

	// Tab 5: Automaton Conduit & utilities
	conduitScroll int
	conduitNotice []string

	// Tab 6: Agent Deck (PO -> Architect -> Devs via Antigravity ConversationService or local test mode)
	agentClient      *agents.Client
	agentRoster      []agents.Role
	agentConvs       []agents.Conversation
	agentFeed        []agents.FeedEvent
	agentCursor      int
	agentScrollY     int
	agentModel       string
	agentLive        bool
	agentPrompting   bool
	agentPromptRole  string
	agentPromptInput string
}

// RunTUI launches Lady Fulgur's full-screen Steampunk Dark Fantasy Command Deck
// with keyboard and mouse-wheel support.
func RunTUI(root, version string, rootErr error) error {
	m := NewModel(root, version, rootErr)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

// NewModel constructs an initialized TUI Model (exported for deterministic tests).
func NewModel(root, version string, rootErr error) Model {
	m := Model{
		root:        root,
		version:     version,
		width:       124,
		height:      26,
		activeTab:   tabDeck,
		forgeDryRun: true,
	}
	if rootErr != nil {
		m.rootErr = rootErr.Error()
	}
	m.reloadProjects()
	m.blueprints = defaultBlueprints(m.selectedProjectPath())
	m.refreshSelectedProjectContext()
	m.initAgentsTab()
	return m
}

func defaultBlueprints(projDir string) []blueprintKind {
	if projDir == "" {
		projDir = "projects/acme"
	}
	return []blueprintKind{
		{
			name: "New Client Project",
			desc: "Clone project-spine with stack pruning & KPI wiring",
			fields: []forgeField{
				{label: "Slug (kebab-case)", value: "", placeholder: "acme-clinic"},
				{label: "Project Name", value: "", placeholder: "Acme Clinic"},
				{label: "Web Stack (next|vite|astro|none)", value: "next", placeholder: "next"},
				{label: "API Stack (next|nest|node|none)", value: "next", placeholder: "next"},
				{label: "Ticket (BRL)", value: "3500", placeholder: "3500"},
				{label: "Primary Goal / KPI", value: "", placeholder: "Increase WhatsApp bookings"},
			},
		},
		{
			name: "MVVM Web Feature",
			desc: "Forge Ametista-only Duo-style MVVM route feature (zero raw <div>)",
			fields: []forgeField{
				{label: "Target Route Dir", value: filepath.Join(projDir, "web/src/app/(protected)"), placeholder: "projects/acme/web/src/app/(protected)"},
				{label: "Feature Name (kebab-case)", value: "", placeholder: "booking-history"},
			},
		},
		{
			name: "Clean Arch API Module",
			desc: "Forge controller, service, strategy, DTOs, mapper & repository",
			fields: []forgeField{
				{label: "Target API Dir", value: filepath.Join(projDir, "web/src/app/api"), placeholder: "projects/acme/web/src/app/api"},
				{label: "Resource Name (singular)", value: "", placeholder: "booking"},
				{label: "Mode (next|generic)", value: "next", placeholder: "next"},
			},
		},
		{
			name: "Sprint & Retro Pair",
			desc: "Create next numbered sprint-XX.md and retro-XX.md",
			fields: []forgeField{
				{label: "Project Directory", value: projDir, placeholder: "projects/acme"},
				{label: "Sprint Goal", value: "", placeholder: "Deliver primary conversion MVP"},
				{label: "Duration (days)", value: "7", placeholder: "7"},
			},
		},
		{
			name: "Architecture ADR",
			desc: "Record next numbered adr-XXX-<slug>.md technical decision",
			fields: []forgeField{
				{label: "Project Directory", value: projDir, placeholder: "projects/acme"},
				{label: "Decision Title", value: "", placeholder: "Use PostgreSQL for persistence"},
				{label: "Linked Story", value: "US-01", placeholder: "US-01"},
			},
		},
		{
			name: "LGPD Case Study Pack",
			desc: "Draft dated case study + 4-channel authority content pack",
			fields: []forgeField{
				{label: "Project Directory", value: projDir, placeholder: "projects/acme"},
				{label: "Headline (optional)", value: "", placeholder: "How we shipped an MVP on Ametista"},
			},
		},
		{
			name: "Backfill Missing Specs",
			desc: "Non-destructively copy missing AGENTS.md, Makefile & spec/** templates",
			fields: []forgeField{
				{label: "Project Directory", value: projDir, placeholder: "projects/acme"},
			},
		},
	}
}

func (m *Model) syncForgePathsToProject() {
	projDir := m.selectedProjectPath()
	if projDir == "" || len(m.blueprints) < 7 {
		return
	}
	m.blueprints[1].fields[0].value = filepath.Join(projDir, "web/src/app/(protected)")
	m.blueprints[2].fields[0].value = filepath.Join(projDir, "web/src/app/api")
	m.blueprints[3].fields[0].value = projDir
	m.blueprints[4].fields[0].value = projDir
	m.blueprints[5].fields[0].value = projDir
	m.blueprints[6].fields[0].value = projDir
}

func (m *Model) reloadProjects() {
	if m.root == "" {
		return
	}
	items, err := status.Collect(m.root, "all")
	if err != nil {
		m.rootErr = err.Error()
		return
	}
	m.allProjects = items
	m.applyFilter()
}

func (m *Model) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.filterQuery))
	if q == "" {
		m.projects = m.allProjects
	} else {
		var filtered []status.ProjectStatus
		for _, it := range m.allProjects {
			if strings.Contains(strings.ToLower(it.Name), q) {
				filtered = append(filtered, it)
			}
		}
		m.projects = filtered
	}
	if m.selectedProj >= len(m.projects) {
		m.selectedProj = maxInt(0, len(m.projects)-1)
	}
}

func (m *Model) selectedProjectPath() string {
	if m.root == "" || len(m.projects) == 0 || m.selectedProj < 0 || m.selectedProj >= len(m.projects) {
		return ""
	}
	return filepath.Join(m.root, "projects", m.projects[m.selectedProj].Name)
}

func (m *Model) refreshSelectedProjectContext() {
	pDir := m.selectedProjectPath()
	m.deckScrollY = 0
	if pDir == "" {
		m.curDossier = inspector.ProjectDossier{}
		m.sprintFile = ""
		m.sprintTasks = nil
		m.stories = nil
		return
	}
	m.curDossier = inspector.InspectProject(pDir)
	m.sprintFile, m.sprintTasks, _ = inspector.LoadLatestSprintTasks(pDir)
	m.stories = inspector.LoadBacklogStories(pDir)
	if m.taskCursor >= len(m.sprintTasks) {
		m.taskCursor = maxInt(0, len(m.sprintTasks)-1)
	}
	if m.storyCursor >= len(m.stories) {
		m.storyCursor = maxInt(0, len(m.stories)-1)
	}
}

// Init starts the 65ms Steampunk animation clock.
func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Tick(65*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update handles animation ticks, window resizes, keyboard navigation,
// mouse wheel/clicks, live audits, Scrum task toggling, and interactive forging.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		m.frame++
		if m.forgeBurst > 0 {
			m.forgeBurst--
		}
		if m.advanceLocalAgents() {
			m.persistLocalAgents()
		}
		return m, tickCmd()

	case agentsRefreshMsg:
		m.agentLive = msg.live
		if msg.err != "" {
			m.appendAgentFeed("err", "Refresh error: "+msg.err)
		} else {
			m.agentConvs = msg.convs
			m.appendAgentFeed("info", fmt.Sprintf("Loaded %d conversation(s)", len(msg.convs)))
		}
		return m, nil

	case agentsDispatchMsg:
		if msg.err != "" {
			m.appendAgentFeed("err", "Dispatch error: "+msg.err)
		} else {
			m.agentConvs = append([]agents.Conversation{msg.conv}, m.agentConvs...)
			m.appendAgentFeed("dev", "LIVE dispatched: "+msg.conv.Title)
		}
		return m, nil

	case auditResultMsg:
		m.scanning = false
		m.auditErr = msg.err
		m.outputLines = msg.lines
		m.scrollY = 0
		// Auto-focus right report pane if report is taller than viewport so ↑/↓ scrolls immediately!
		if len(m.outputLines) > m.bodyRowsBudget() {
			m.focusRight = true
		}
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	leftBoundary := 34
	if m.activeTab == tabDeck && m.width >= 104 {
		leftBoundary = 74
	} else if m.activeTab == tabChronicle || m.activeTab == tabConduit {
		leftBoundary = 44
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.activeTab == tabForge {
			if m.fieldCursor > 0 {
				m.fieldCursor--
			}
			return m, nil
		}
		if msg.X < leftBoundary {
			m.focusRight = false
			m.moveLeftCursor(-1)
		} else {
			m.focusRight = true
			m.scrollRightPane(-3)
		}
	case tea.MouseButtonWheelDown:
		if m.activeTab == tabForge {
			bp := m.blueprints[m.bpIndex]
			if m.fieldCursor < len(bp.fields)+2 {
				m.fieldCursor++
			}
			return m, nil
		}
		if msg.X < leftBoundary {
			m.focusRight = false
			m.moveLeftCursor(1)
		} else {
			m.focusRight = true
			m.scrollRightPane(3)
		}
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		// Clicking row 3 (tab bar) switches tabs!
		if msg.Y == 3 {
			clickedTab := msg.X / 24
			if clickedTab >= 0 && clickedTab < tabCount {
				m.activeTab = tabID(clickedTab)
				m.focusRight = false
			}
			return m, nil
		}
		if msg.Y > 3 && m.activeTab != tabForge {
			m.focusRight = msg.X >= leftBoundary
		}
	}
	return m, nil
}

func (m *Model) moveLeftCursor(delta int) {
	if m.activeTab == tabChronicle && m.focusRight {
		m.taskCursor = clampInt(m.taskCursor+delta, 0, maxInt(0, len(m.sprintTasks)-1))
		return
	}
	if len(m.projects) == 0 {
		return
	}
	next := clampInt(m.selectedProj+delta, 0, len(m.projects)-1)
	if next != m.selectedProj {
		m.selectedProj = next
		m.refreshSelectedProjectContext()
	}
}

func (m *Model) scrollRightPane(delta int) {
	switch m.activeTab {
	case tabDeck:
		m.deckScrollY = maxInt(0, m.deckScrollY+delta)
	case tabLens:
		maxSc := maxInt(0, len(m.outputLines)-m.bodyRowsBudget()+1)
		m.scrollY = clampInt(m.scrollY+delta, 0, maxSc)
	case tabChronicle:
		m.taskCursor = clampInt(m.taskCursor+delta, 0, maxInt(0, len(m.sprintTasks)-1))
	case tabConduit:
		m.conduitScroll = maxInt(0, m.conduitScroll+delta)
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+c" || key == "ctrl+q" {
		return m, tea.Quit
	}

	// Modal text inputs: live project filter ('/' in Deck/Lens)
	if m.filtering {
		switch key {
		case "esc", "enter":
			m.filtering = false
			m.refreshSelectedProjectContext()
		case "ctrl+u":
			m.filterQuery = ""
			m.applyFilter()
			m.refreshSelectedProjectContext()
		case "backspace":
			if len(m.filterQuery) > 0 {
				r := []rune(m.filterQuery)
				m.filterQuery = string(r[:len(r)-1])
				m.applyFilter()
				m.refreshSelectedProjectContext()
			}
		default:
			if msg.Type == tea.KeyRunes {
				m.filterQuery += string(msg.Runes)
				m.applyFilter()
				m.refreshSelectedProjectContext()
			}
		}
		return m, nil
	}

	// Modal text input: quick-adding a new US-XX story in Tab 4 (Chronicle)
	if m.addingStory {
		switch key {
		case "esc":
			m.addingStory = false
			m.newStoryTitle = ""
		case "enter":
			pDir := m.selectedProjectPath()
			if pDir != "" && strings.TrimSpace(m.newStoryTitle) != "" {
				if id, err := inspector.AppendBacklogStory(pDir, m.newStoryTitle, "P1"); err != nil {
					m.scrumNotice = "Fault: " + err.Error()
				} else {
					m.scrumNotice = fmt.Sprintf("Inscribed %s into spec/scrum/backlog.md!", id)
					m.reloadProjects()
					m.refreshSelectedProjectContext()
				}
			}
			m.addingStory = false
			m.newStoryTitle = ""
		case "backspace":
			if len(m.newStoryTitle) > 0 {
				r := []rune(m.newStoryTitle)
				m.newStoryTitle = string(r[:len(r)-1])
			}
		default:
			if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
				m.newStoryTitle += string(msg.Runes)
			}
		}
		return m, nil
	}

	// Route prompt typing in Tab 6 (Agent Deck) before global shortcuts.
	if m.activeTab == tabAgents && m.agentPrompting {
		return m.handleAgentPromptKey(msg)
	}

	// Tab cycling works across every view.
	if key == "tab" {
		m.activeTab = (m.activeTab + 1) % tabCount
		m.focusRight = false
		return m, nil
	}
	if key == "shift+tab" {
		m.activeTab = (m.activeTab + tabCount - 1) % tabCount
		m.focusRight = false
		return m, nil
	}

	// If in Tab 3 (Clockwork Forge) and focused on a text input row, route keys to editor!
	if m.activeTab == tabForge && m.isEditingField() {
		switch key {
		case "esc":
			m.fieldCursor = 0
			return m, nil
		case "ctrl+p":
			m.cycleSelectedProject()
			return m, nil
		case "up":
			m.fieldCursor--
			return m, nil
		case "down", "enter":
			m.fieldCursor++
			return m, nil
		case "ctrl+u":
			m.setCurrentFieldValue("")
			return m, nil
		case "backspace":
			cur := m.currentFieldValue()
			if len(cur) > 0 {
				runes := []rune(cur)
				m.setCurrentFieldValue(string(runes[:len(runes)-1]))
			}
			return m, nil
		default:
			if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
				m.setCurrentFieldValue(m.currentFieldValue() + string(msg.Runes))
			}
			return m, nil
		}
	}

	// Global shortcuts when not typing inside a text input.
	switch key {
	case "q":
		return m, tea.Quit
	case "1":
		m.activeTab = tabDeck
		m.focusRight = false
		return m, nil
	case "2":
		m.activeTab = tabLens
		m.focusRight = false
		return m, nil
	case "3":
		m.activeTab = tabForge
		m.syncForgePathsToProject()
		return m, nil
	case "4":
		m.activeTab = tabChronicle
		m.focusRight = len(m.sprintTasks) > 0
		m.refreshSelectedProjectContext()
		return m, nil
	case "5":
		m.activeTab = tabConduit
		m.focusRight = true
		return m, nil
	case "6":
		m.activeTab = tabAgents
		m.focusRight = false
		return m, m.cmdRefreshAgents()
	case "r":
		m.reloadProjects()
		m.refreshSelectedProjectContext()
		if m.activeTab == tabAgents {
			return m, m.cmdRefreshAgents()
		}
		return m, nil
	}

	switch m.activeTab {
	case tabDeck, tabLens:
		return m.handleDeckAndLensKeys(key)
	case tabForge:
		return m.handleForgeKeys(key)
	case tabChronicle:
		return m.handleChronicleKeys(key)
	case tabConduit:
		return m.handleConduitKeys(key)
	case tabAgents:
		return m.handleAgentsKeys(key)
	}
	return m, nil
}

func (m *Model) cycleSelectedProject() {
	if len(m.projects) == 0 {
		return
	}
	m.selectedProj = (m.selectedProj + 1) % len(m.projects)
	m.refreshSelectedProjectContext()
	m.syncForgePathsToProject()
}

func (m Model) handleDeckAndLensKeys(key string) (tea.Model, tea.Cmd) {
	rightW := m.rightPaneInnerWidth(32)

	switch key {
	case "left", "h":
		m.focusRight = false
		return m, nil
	case "right", "l":
		m.focusRight = true
		return m, nil
	case "/":
		m.focusRight = false
		m.filtering = true
		return m, nil
	case "esc":
		if m.focusRight {
			m.focusRight = false
			return m, nil
		}
		if m.filterQuery != "" {
			m.filterQuery = ""
			m.applyFilter()
			m.refreshSelectedProjectContext()
		}
		return m, nil
	case "up", "k":
		if m.focusRight {
			m.scrollRightPane(-1)
		} else {
			m.moveLeftCursor(-1)
		}
		return m, nil
	case "down", "j":
		if m.focusRight {
			m.scrollRightPane(1)
		} else {
			m.moveLeftCursor(1)
		}
		return m, nil
	case "[", "pgup":
		m.scrollRightPane(-6)
		return m, nil
	case "]", "pgdown":
		m.scrollRightPane(6)
		return m, nil
	case "home", "g":
		if m.focusRight {
			m.scrollY = 0
			m.deckScrollY = 0
		} else if len(m.projects) > 0 {
			m.selectedProj = 0
			m.refreshSelectedProjectContext()
		}
		return m, nil
	case "end", "G":
		if m.focusRight {
			m.scrollRightPane(9999)
		} else if len(m.projects) > 0 {
			m.selectedProj = len(m.projects) - 1
			m.refreshSelectedProjectContext()
		}
		return m, nil
	case "f":
		m.syncForgePathsToProject()
		m.activeTab = tabForge
		return m, nil
	case "c":
		m.refreshSelectedProjectContext()
		m.activeTab = tabChronicle
		m.focusRight = len(m.sprintTasks) > 0
		return m, nil
	case "p":
		m.syncForgePathsToProject()
		m.bpIndex = 6
		m.fieldCursor = 2
		m.activeTab = tabForge
		return m, nil
	case "a", "enter":
		pDir := m.selectedProjectPath()
		if pDir != "" {
			pName := filepath.Base(pDir)
			m.activeTab = tabLens
			m.scanning = true
			root := m.root
			return m, func() tea.Msg {
				time.Sleep(150 * time.Millisecond)
				rep, err := checks.CheckProjectAmetistaSmart(pDir)
				if err != nil {
					return auditResultMsg{err: err.Error()}
				}
				return auditResultMsg{lines: FormatCheckLines("Ametista Gate · "+pName, rep, root, rightW-3)}
			}
		}
	case "s":
		target := m.selectedProjectPath()
		label := "Workspace"
		if target != "" {
			label = filepath.Base(target)
		} else if m.root != "" {
			target = m.root
		} else {
			target = "."
		}
		m.activeTab = tabLens
		m.scanning = true
		root := m.root
		return m, func() tea.Msg {
			time.Sleep(150 * time.Millisecond)
			rep, err := checks.CheckSecrets(target)
			if err != nil {
				return auditResultMsg{err: err.Error()}
			}
			return auditResultMsg{lines: FormatCheckLines("Secrets Gate · "+label, rep, root, rightW-3)}
		}
	case "d":
		pDir := m.selectedProjectPath()
		if pDir != "" {
			pName := filepath.Base(pDir)
			m.activeTab = tabLens
			m.scanning = true
			root := m.root
			return m, func() tea.Msg {
				time.Sleep(150 * time.Millisecond)
				rep, err := checks.CheckProjectDoctor(pDir)
				if err != nil {
					return auditResultMsg{err: err.Error()}
				}
				return auditResultMsg{lines: FormatCheckLines("Project Doctor · "+pName, rep, root, rightW-3)}
			}
		}
	case "b":
		if m.root != "" {
			m.activeTab = tabLens
			m.scanning = true
			root := m.root
			return m, func() tea.Msg {
				time.Sleep(180 * time.Millisecond)
				rows, err := checks.FleetAudit(root)
				if err != nil {
					return auditResultMsg{err: err.Error()}
				}
				return auditResultMsg{lines: FormatFleetLines(rows, rightW-3)}
			}
		}
	case "w":
		target := "."
		if m.root != "" {
			target = m.root
		}
		m.activeTab = tabLens
		m.scanning = true
		root := m.root
		return m, func() tea.Msg {
			time.Sleep(150 * time.Millisecond)
			rep, err := checks.CheckSecrets(target)
			if err != nil {
				return auditResultMsg{err: err.Error()}
			}
			return auditResultMsg{lines: FormatCheckLines("Secrets Gate · Full Workspace", rep, root, rightW-3)}
		}
	}
	return m, nil
}

func (m Model) handleForgeKeys(key string) (tea.Model, tea.Cmd) {
	bp := m.blueprints[m.bpIndex]
	maxCursor := len(bp.fields) + 2

	switch key {
	case "ctrl+p":
		m.cycleSelectedProject()
	case "up", "k":
		if m.fieldCursor > 0 {
			m.fieldCursor--
		}
	case "down", "j":
		if m.fieldCursor < maxCursor {
			m.fieldCursor++
		}
	case "left", "h":
		if m.fieldCursor == 0 {
			m.bpIndex = (m.bpIndex + len(m.blueprints) - 1) % len(m.blueprints)
			m.forgeStatus = ""
		} else if m.fieldCursor == len(bp.fields)+1 {
			m.forgeDryRun = !m.forgeDryRun
		}
	case "right", "l":
		if m.fieldCursor == 0 {
			m.bpIndex = (m.bpIndex + 1) % len(m.blueprints)
			m.forgeStatus = ""
		} else if m.fieldCursor == len(bp.fields)+1 {
			m.forgeDryRun = !m.forgeDryRun
		}
	case " ", "enter":
		if m.fieldCursor == len(bp.fields)+1 {
			m.forgeDryRun = !m.forgeDryRun
		} else if m.fieldCursor == len(bp.fields)+2 {
			m.executeForge()
		} else if m.fieldCursor == 0 {
			m.fieldCursor = 1
		}
	}
	return m, nil
}

func (m Model) handleChronicleKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		m.focusRight = false
	case "right", "l":
		m.focusRight = true
	case "ctrl+p":
		m.cycleSelectedProject()
		m.scrumNotice = ""
	case "up", "k":
		if m.focusRight {
			if m.taskCursor > 0 {
				m.taskCursor--
			}
		} else {
			m.moveLeftCursor(-1)
			m.scrumNotice = ""
		}
	case "down", "j":
		if m.focusRight {
			if m.taskCursor < len(m.sprintTasks)-1 {
				m.taskCursor++
			}
		} else {
			m.moveLeftCursor(1)
			m.scrumNotice = ""
		}
	case " ", "enter":
		if !m.focusRight {
			m.focusRight = true
			return m, nil
		}
		if m.sprintFile != "" && len(m.sprintTasks) > 0 && m.taskCursor < len(m.sprintTasks) {
			task := m.sprintTasks[m.taskCursor]
			if err := inspector.ToggleSprintTask(m.sprintFile, task.LineIndex); err != nil {
				m.scrumNotice = "Fault toggling task: " + err.Error()
			} else {
				m.reloadProjects()
				m.refreshSelectedProjectContext()
				m.scrumNotice = "Updated checkbox in " + filepath.Base(m.sprintFile)
			}
		}
	case "n":
		if m.selectedProjectPath() != "" {
			m.addingStory = true
			m.newStoryTitle = ""
		}
	case "+":
		pDir := m.selectedProjectPath()
		if pDir != "" {
			sp, _, err := scaffold.NewSprint(scaffold.SprintOptions{ProjectDir: pDir, Days: 7})
			if err != nil {
				m.scrumNotice = "Fault creating Sprint: " + err.Error()
			} else {
				m.reloadProjects()
				m.refreshSelectedProjectContext()
				m.focusRight = true
				m.scrumNotice = "Forged new Sprint: " + filepath.Base(sp)
			}
		}
	}
	return m, nil
}

func (m Model) handleConduitKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k", "[", "pgup":
		m.conduitScroll = maxInt(0, m.conduitScroll-1)
	case "down", "j", "]", "pgdown":
		m.conduitScroll++
	case "v":
		if m.root != "" {
			rep, err := checks.CheckProjectDoctor(filepath.Join(m.root, "project-spine"))
			if err != nil {
				m.conduitNotice = []string{StyleTextFail.Render("Template check error: " + err.Error())}
			} else {
				m.conduitNotice = FormatCheckLines("Master project-spine Health", rep, m.root, 60)
				m.conduitScroll = 0
			}
		}
	case "g":
		labels := ghlabels.StandardLabels()
		lines := []string{StyleBrassBold.Render(fmt.Sprintf("◈ %d STANDARD OPALA GITHUB LABELS:", len(labels)))}
		for _, lb := range labels[:10] {
			lines = append(lines, fmt.Sprintf("  #%s  %-20s %s", lb.Color, StyleBurntOrange.Render(lb.Name), StyleMuted.Render(lb.Description)))
		}
		lines = append(lines, StyleMuted.Render(fmt.Sprintf("  ... +%d more (`fulgur github labels --repo <owner>/<repo>`).", len(labels)-10)))
		m.conduitNotice = lines
		m.conduitScroll = 0
	}
	return m, nil
}

func (m *Model) executeForge() {
	bp := m.blueprints[m.bpIndex]
	val := func(i int) string {
		if i < len(bp.fields) {
			return strings.TrimSpace(bp.fields[i].value)
		}
		return ""
	}

	var msg string
	var err error

	switch m.bpIndex {
	case 0:
		var dest string
		dest, err = scaffold.NewProject(scaffold.ProjectOptions{
			Root:     m.root,
			Slug:     val(0),
			Name:     val(1),
			WebStack: val(2),
			APIStack: val(3),
			Ticket:   val(4),
			Goal:     val(5),
			DryRun:   m.forgeDryRun,
		})
		msg = formatForgeOutcome("Project", ShortenPath(dest, m.root), m.forgeDryRun)
	case 1:
		var dest string
		dest, err = scaffold.NewFeature(scaffold.FeatureOptions{
			TargetDir:     val(0),
			Name:          val(1),
			WithComponent: true,
			DryRun:        m.forgeDryRun,
		})
		msg = formatForgeOutcome("MVVM Feature", ShortenPath(dest, m.root), m.forgeDryRun)
	case 2:
		var dest string
		dest, err = scaffold.NewAPIModule(scaffold.APIOptions{
			TargetDir: val(0),
			Name:      val(1),
			Mode:      val(2),
			DryRun:    m.forgeDryRun,
		})
		msg = formatForgeOutcome("API Module", ShortenPath(dest, m.root), m.forgeDryRun)
	case 3:
		days, _ := strconv.Atoi(val(2))
		var sp, rt string
		sp, rt, err = scaffold.NewSprint(scaffold.SprintOptions{
			ProjectDir: val(0),
			Goal:       val(1),
			Days:       days,
			DryRun:     m.forgeDryRun,
		})
		msg = formatForgeOutcome("Sprint & Retro", ShortenPath(sp, m.root)+" + "+filepath.Base(rt), m.forgeDryRun)
	case 4:
		var adr string
		adr, err = scaffold.NewADR(scaffold.ADROptions{
			ProjectDir: val(0),
			Title:      val(1),
			Story:      val(2),
			DryRun:     m.forgeDryRun,
		})
		msg = formatForgeOutcome("ADR", ShortenPath(adr, m.root), m.forgeDryRun)
	case 5:
		var cs string
		cs, err = scaffold.NewCaseStudy(scaffold.CaseStudyOptions{
			ProjectDir: val(0),
			Title:      val(1),
			DryRun:     m.forgeDryRun,
		})
		msg = formatForgeOutcome("Case Study", ShortenPath(cs, m.root), m.forgeDryRun)
	case 6:
		var added []string
		added, err = scaffold.BootstrapSpecs(scaffold.BootstrapSpecsOptions{
			Root:       m.root,
			ProjectDir: val(0),
			DryRun:     m.forgeDryRun,
		})
		msg = formatForgeOutcome("Spec Backfill", fmt.Sprintf("%d template file(s) -> %s", len(added), ShortenPath(val(0), m.root)), m.forgeDryRun)
	}

	if err != nil {
		m.forgeIsErr = true
		m.forgeStatus = "Boiler Fault: " + err.Error()
		return
	}
	m.forgeIsErr = false
	m.forgeBurst = 14
	m.forgeStatus = msg
	m.reloadProjects()
	m.refreshSelectedProjectContext()
}

func formatForgeOutcome(kind, dest string, dry bool) string {
	if dry {
		return fmt.Sprintf("[dry-run] Phantom %s preview -> %s", kind, dest)
	}
	return fmt.Sprintf("Forged %s -> %s", kind, dest)
}

func (m Model) isEditingField() bool {
	bp := m.blueprints[m.bpIndex]
	return m.fieldCursor >= 1 && m.fieldCursor <= len(bp.fields)
}

func (m Model) currentFieldValue() string {
	return m.blueprints[m.bpIndex].fields[m.fieldCursor-1].value
}

func (m *Model) setCurrentFieldValue(v string) {
	m.blueprints[m.bpIndex].fields[m.fieldCursor-1].value = v
}

// View renders the complete height-clamped, wrap-proof Steampunk Dark Fantasy interface.
func (m Model) View() string {
	topBar := m.renderTopBar()
	tabs := m.renderTabs()

	var body string
	switch m.activeTab {
	case tabDeck:
		body = m.renderDeckView()
	case tabLens:
		body = m.renderLensView()
	case tabForge:
		body = m.renderForgeView()
	case tabChronicle:
		body = m.renderChronicleView()
	case tabConduit:
		body = m.renderConduitView()
	case tabAgents:
		body = m.renderAgentsView()
	}

	footer := m.renderFooter()
	return lipgloss.JoinVertical(lipgloss.Left, topBar, tabs, body, footer)
}

func (m Model) bodyRowsBudget() int {
	// Top bar (3) + tabs (1) + panel borders (2) + footer (1) = 7 chrome rows.
	return maxInt(8, m.height-7)
}

func (m Model) rightPaneInnerWidth(leftBoxTotalWidth int) int {
	return maxInt(36, m.width-leftBoxTotalWidth-6)
}

// renderFixedBox guarantees EVERY line is ANSI-truncated to innerWidth (preventing soft-wrap
// height blowups!) and pads/slices to exactRows with an optional brass scrollbar.
func renderFixedBox(lines []string, innerWidth, exactRows int, scrollOffset int, focused bool, showScrollbar bool) string {
	if innerWidth < 12 {
		innerWidth = 12
	}
	if exactRows < 4 {
		exactRows = 4
	}

	total := len(lines)
	needsScroll := showScrollbar && total > exactRows
	contentW := innerWidth
	if needsScroll {
		contentW = innerWidth - 2
	}

	maxOffset := maxInt(0, total-exactRows)
	offset := clampInt(scrollOffset, 0, maxOffset)

	thumbPos := 0
	if needsScroll && maxOffset > 0 {
		thumbPos = (offset * (exactRows - 1)) / maxOffset
	}

	out := make([]string, exactRows)
	for r := 0; r < exactRows; r++ {
		idx := offset + r
		var cell string
		if idx < total {
			cell = ansi.Truncate(lines[idx], contentW, "…")
		}
		pad := maxInt(0, contentW-lipgloss.Width(cell))
		rowStr := cell + strings.Repeat(" ", pad)
		if needsScroll {
			glyph := StyleUmber.Render(" │")
			if r == thumbPos {
				glyph = StyleBrightSpark.Render(" █")
			}
			rowStr += glyph
		}
		out[r] = rowStr
	}

	panelStyle := StyleCopperPanel
	if focused {
		panelStyle = StyleActivePanel
	}
	return panelStyle.Render(strings.Join(out, "\n"))
}

func focusBadge(focused bool) string {
	if focused {
		return " " + StyleBadgeCopper.Render("↑/↓ FOCUS")
	}
	return ""
}

func (m Model) renderTopBar() string {
	gear := GearFrames[(m.frame/2)%len(GearFrames)]
	spark := SparkSpinFrames[m.frame%len(SparkSpinFrames)]

	left := fmt.Sprintf("%s %s %s",
		StyleBrassBold.Render(gear),
		StyleBurntOrange.Render("FULGUR :: LADY OF THE STORM-GLASS FORGE"),
		StyleBadgeCopper.Render(m.version),
	)

	rootLabel := m.root
	if rootLabel == "" {
		rootLabel = "(standalone)"
	}
	innerW := maxInt(40, m.width-4)
	maxSanctum := maxInt(10, innerW-lipgloss.Width(left)-16)
	right := fmt.Sprintf("%s %s",
		StyleBrightSpark.Render(spark),
		StyleMuted.Render("Sanctum: "+truncate(rootLabel, maxSanctum)),
	)

	gap := maxInt(1, innerW-lipgloss.Width(left)-lipgloss.Width(right))
	line := ansi.Truncate(left+strings.Repeat(" ", gap)+right, innerW, "…")
	return StyleRivetCard.Render(line)
}

func (m Model) renderTabs() string {
	labels := []string{
		"[1] AETHER DECK",
		"[2] STORM-GLASS LENS",
		"[3] CLOCKWORK FORGE",
		"[4] SCRUM CHRONICLE",
		"[5] CONDUIT & CODEX",
		"[6] AGENT DECK",
	}
	var rendered []string
	for i, lbl := range labels {
		if tabID(i) == m.activeTab {
			rendered = append(rendered, StyleTabActive.Render("◈ "+lbl))
		} else {
			rendered = append(rendered, StyleTabInactive.Render(lbl))
		}
	}
	return ansi.Truncate(" "+strings.Join(rendered, " "), maxInt(40, m.width), "…")
}

func (m Model) renderDeckView() string {
	budget := m.bodyRowsBudget()
	totalStories, totalBlocks, totalDone, totalTasks := m.aggregateStats()

	// Left column (shown on wide screens >= 106 cols): Lady Fulgur portrait + boiler telemetry
	showPortraitCol := m.width >= 106
	var leftBox string
	leftColTotalW := 0
	if showPortraitCol {
		var portrait string
		if budget >= 17 {
			portrait = RenderFulgurPortrait(m.frame)
		} else {
			portrait = RenderFulgurBust(m.frame)
		}
		var pLines []string
		pLines = append(pLines, StyleBrassBold.Render("◈ LADY FULGUR"))
		pLines = append(pLines, strings.Split(portrait, "\n")...)
		pLines = append(pLines,
			StyleBurntOrange.Render(fmt.Sprintf("Realms: %d · US: %d · Tasks: %d/%d", len(m.allProjects), totalStories, totalDone, totalTasks)),
			renderBlockerCount(totalBlocks),
		)
		if budget >= 13 {
			pLines = append(pLines, StyleQuote.Render(truncate(QuoteForFrame(m.frame), 34)))
		}
		leftBox = renderFixedBox(pLines, 35, budget, 0, false, false)
		leftColTotalW = 39 + 1 // border(2)+pad(2)+inner(35) + gap(1)
	}

	// Middle column: scrollable, filterable Realm selector
	midInnerW := 28
	var midLines []string
	if m.filtering {
		midLines = append(midLines, StyleMoltenAmber.Render("◈ FILTER: ")+StyleBrightSpark.Render(m.filterQuery+"█"))
	} else if m.filterQuery != "" {
		midLines = append(midLines, StyleBrassBold.Render("◈ REALMS ")+StyleTextWarn.Render("["+truncate(m.filterQuery, 9)+"]")+focusBadge(!m.focusRight))
	} else {
		midLines = append(midLines, StyleBrassBold.Render("◈ REALMS")+focusBadge(!m.focusRight)+" "+StyleMuted.Render("[/]"))
	}

	listRows := maxInt(3, budget-2)
	if len(m.projects) == 0 {
		midLines = append(midLines, StyleMuted.Render(" (no matching realms)"))
	} else {
		start, end := windowAround(m.selectedProj, len(m.projects), listRows)
		for i := start; i < end; i++ {
			p := m.projects[i]
			cur := "  "
			st := StyleParchment
			if i == m.selectedProj {
				cur = StyleBrightSpark.Render("» ")
				st = StyleMoltenAmber
			}
			midLines = append(midLines, fmt.Sprintf("%s%s %s",
				cur,
				st.Render(fmt.Sprintf("%-18s", truncate(p.Name, 18))),
				compactFrontFlags(p),
			))
		}
		if len(m.projects) > listRows {
			midLines = append(midLines, StyleMuted.Render(fmt.Sprintf("  ▲▼ %d/%d realms", m.selectedProj+1, len(m.projects))))
		}
	}
	midBox := renderFixedBox(midLines, midInnerW, budget, 0, !m.focusRight, false)
	midTotalW := midInnerW + 4

	// Right column: Live Alchemical Dossier + Quick Actions
	rightInnerW := maxInt(34, m.width-leftColTotalW-midTotalW-5)
	var rightLines []string
	if m.curDossier.Name != "" {
		dossierLines := FormatDossierLines(m.curDossier, rightInnerW-2)
		if len(dossierLines) > 0 {
			dossierLines[0] += focusBadge(m.focusRight)
		}
		rightLines = append(rightLines, dossierLines...)
		rightLines = append(rightLines,
			"",
			StyleBrassBold.Render("◈ QUICK MECHANISMS"),
			" "+StyleKeyHint.Render("[a]")+" Ametista  "+StyleKeyHint.Render("[s]")+" Secrets  "+StyleKeyHint.Render("[d]")+" Doctor  "+StyleKeyHint.Render("[b]")+" Fleet",
			" "+StyleKeyHint.Render("[f]")+" Forge     "+StyleKeyHint.Render("[c]")+" Scrum    "+StyleKeyHint.Render("[p]")+" Backfill Specs",
		)
	} else {
		rightLines = append(rightLines, StyleMuted.Render("Select a project to inspect its live dossier."))
	}
	rightBox := renderFixedBox(rightLines, rightInnerW, budget, m.deckScrollY, m.focusRight, true)

	if !showPortraitCol {
		return lipgloss.JoinHorizontal(lipgloss.Top, midBox, " ", rightBox)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", midBox, " ", rightBox)
}

func (m Model) renderLensView() string {
	budget := m.bodyRowsBudget()
	leftInnerW := 28

	var leftLines []string
	leftLines = append(leftLines, StyleBrassBold.Render("◈ REALMS")+focusBadge(!m.focusRight))

	// Reserve 7 rows at bottom for single-line Gates menu; list gets remaining rows (min 2).
	gatesMenu := []string{
		StyleBrassBold.Render("◈ GATES"),
		" " + StyleKeyHint.Render("[a]") + " " + StyleParchment.Render("Ametista Gate"),
		" " + StyleKeyHint.Render("[s]") + " " + StyleParchment.Render("Project Secrets"),
		" " + StyleKeyHint.Render("[d]") + " " + StyleParchment.Render("Project Doctor"),
		" " + StyleKeyHint.Render("[b]") + " " + StyleParchment.Render("Fleet Matrix"),
		" " + StyleKeyHint.Render("[w]") + " " + StyleParchment.Render("Workspace Scan"),
	}
	listRows := maxInt(2, budget-len(gatesMenu)-2)

	if len(m.projects) == 0 {
		leftLines = append(leftLines, StyleMuted.Render(" (workspace only)"))
	} else {
		start, end := windowAround(m.selectedProj, len(m.projects), listRows)
		for i := start; i < end; i++ {
			p := m.projects[i]
			prefix := "  "
			st := StyleMuted
			if i == m.selectedProj {
				prefix = StyleBrightSpark.Render("» ")
				st = StyleMoltenAmber
			}
			leftLines = append(leftLines, fmt.Sprintf("%s%s %s",
				prefix,
				st.Render(fmt.Sprintf("%-18s", truncate(p.Name, 18))),
				compactFrontFlags(p),
			))
		}
		if len(m.projects) > listRows {
			leftLines = append(leftLines, StyleMuted.Render(fmt.Sprintf("  ▲▼ %d/%d", m.selectedProj+1, len(m.projects))))
		}
	}
	leftLines = append(leftLines, gatesMenu...)
	leftBox := renderFixedBox(leftLines, leftInnerW, budget, 0, !m.focusRight, false)

	rightInnerW := m.rightPaneInnerWidth(leftInnerW + 4)
	var rightLines []string

	if m.scanning {
		sweepWidth := minInt(32, rightInnerW-6)
		pos := (m.frame * 2) % maxInt(4, sweepWidth)
		beam := strings.Repeat("─", pos) + "◈*+" + strings.Repeat("─", maxInt(0, sweepWidth-pos-3))
		rightLines = []string{
			StyleMoltenAmber.Render("◈ CALIBRATING STORM-GLASS LENS..."),
			"",
			" " + StyleBrightSpark.Render("["+beam+"]"),
			"",
			" " + StyleQuote.Render(`"Peering through copper and quartz for forbidden runes..."`),
		}
	} else if m.auditErr != "" {
		rightLines = append(rightLines, StyleBrassBold.Render("◈ LENS REPORT")+focusBadge(m.focusRight), "")
		for _, wl := range WrapPlain(ShortenPath(m.auditErr, m.root), rightInnerW-14) {
			rightLines = append(rightLines, StyleBadgeFail.Render("FAULT")+" "+StyleTextFail.Render(wl))
		}
	} else if len(m.outputLines) > 0 {
		rightLines = make([]string, len(m.outputLines))
		copy(rightLines, m.outputLines)
		rightLines[0] += focusBadge(m.focusRight)
	} else {
		rightLines = []string{
			StyleBrassBold.Render("◈ STORM-GLASS AUDIT CHAMBER") + focusBadge(m.focusRight),
			"",
			" " + StyleParchment.Render("Select a realm on the left (↑/↓) and ignite one of the 5 inspection lenses:"),
			"",
			" " + StyleKeyHint.Render("[a]") + " " + StyleBurntOrange.Render("Ametista Gate") + StyleMuted.Render(" — checks web/, mvp/, or core @opalacorp/ametista inventory."),
			" " + StyleKeyHint.Render("[s]") + " " + StyleBurntOrange.Render("Secrets Gate") + StyleMuted.Render("  — scans for .env vials, private keys & API tokens."),
			" " + StyleKeyHint.Render("[d]") + " " + StyleBurntOrange.Render("Project Doctor") + StyleMuted.Render(" — audits canonical specs, [to confirm], Writerside XML & Git."),
			" " + StyleKeyHint.Render("[b]") + " " + StyleBurntOrange.Render("Fleet Matrix") + StyleMuted.Render("  — batch-audits all 11 realms into a copper health matrix."),
			" " + StyleKeyHint.Render("[w]") + " " + StyleBurntOrange.Render("Workspace Scan") + StyleMuted.Render(" — sweeps the entire sanctum for leaked credentials."),
			"",
			" " + StyleBrass.Render("Navigation: Use ←/→ (or mouse click/wheel) to switch ↑/↓ between Realms and Report Scroll!"),
		}
	}

	rightBox := renderFixedBox(rightLines, rightInnerW, budget, m.scrollY, m.focusRight, true)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m Model) renderForgeView() string {
	budget := m.bodyRowsBudget()
	bp := m.blueprints[m.bpIndex]
	projBadge := "(none)"
	if len(m.projects) > 0 {
		projBadge = m.projects[m.selectedProj].Name
	}

	var lines []string
	lines = append(lines,
		StyleBrassBold.Render("◈ AETHER-FORGE ANVIL")+"  "+
			StyleMuted.Render("Active Realm: ")+StyleBadgeCopper.Render(projBadge)+" "+
			StyleMuted.Render("(Ctrl+P cycle realm · ←/→ switch blueprint)"))

	selCursor := "  "
	if m.fieldCursor == 0 {
		selCursor = StyleBrightSpark.Render("» ")
	}
	lines = append(lines, fmt.Sprintf("%s%s %s %s %s  %s",
		selCursor,
		StyleBrassBold.Render("Blueprint:"),
		StyleBrightSpark.Render("«"),
		StyleBadgeCopper.Render(fmt.Sprintf("%d/%d · %s", m.bpIndex+1, len(m.blueprints), bp.name)),
		StyleBrightSpark.Render("»"),
		StyleMuted.Render(bp.desc),
	))

	for i, f := range bp.fields {
		rowIdx := i + 1
		focused := m.fieldCursor == rowIdx
		prefix := "  "
		lblStyle := StyleBrass
		disp := ShortenPath(f.value, m.root)
		var valDisplay string
		if disp == "" {
			valDisplay = StyleUmber.Render(ShortenPath(f.placeholder, m.root))
		} else {
			valDisplay = StyleParchment.Render(disp)
		}
		if focused {
			prefix = StyleBrightSpark.Render("» ")
			lblStyle = StyleMoltenAmber
			cursorGlyph := "█"
			if (m.frame/4)%2 == 1 {
				cursorGlyph = "▒"
			}
			valDisplay = StyleBrightSpark.Render(f.value) + StyleMoltenAmber.Render(cursorGlyph)
		}
		lines = append(lines, fmt.Sprintf("%s%-32s │ %s",
			prefix,
			lblStyle.Render(fmt.Sprintf("%-32s", f.label)),
			valDisplay,
		))
	}

	dryRow := len(bp.fields) + 1
	dryPrefix := "  "
	if m.fieldCursor == dryRow {
		dryPrefix = StyleBrightSpark.Render("» ")
	}
	dryBadge := StyleBadgeOK.Render("OFF (WRITE REAL FILES)")
	if m.forgeDryRun {
		dryBadge = StyleBadgeWarn.Render("ON (SAFE PHANTOM PREVIEW)")
	}
	lines = append(lines, fmt.Sprintf("%s%-32s │ %s", dryPrefix, StyleBrass.Render("Phantom Dry-Run Valve"), dryBadge))

	btnRow := len(bp.fields) + 2
	btnPrefix := "  "
	btnStyle := StyleBadgeCopper
	if m.fieldCursor == btnRow {
		btnPrefix = StyleBrightSpark.Render("» ")
		btnStyle = StyleTabActive
	}
	sparkDecor := ""
	if m.forgeBurst > 0 {
		sparkDecor = "  " + StyleBrightSpark.Render("* + ~ ◈ BLUEPRINT TEMPERED IN LIGHTNING! ◈ ~ + *")
	}
	lines = append(lines, btnPrefix+btnStyle.Render("◈ IGNITE AETHER-FORGE & SEAL BLUEPRINT ◈")+sparkDecor)

	if m.forgeStatus != "" {
		st := StyleTextOK
		if m.forgeIsErr {
			st = StyleTextFail
		}
		lines = append(lines, "  "+st.Render("◈ "+m.forgeStatus))
	}

	innerW := maxInt(60, m.width-6)
	scroll := maxInt(0, m.fieldCursor-budget+4)
	return renderFixedBox(lines, innerW, budget, scroll, true, true)
}

func (m Model) renderChronicleView() string {
	budget := m.bodyRowsBudget()
	leftInnerW := 34

	var leftLines []string
	leftLines = append(leftLines, StyleBrassBold.Render("◈ REALMS & BACKLOG")+focusBadge(!m.focusRight))

	// Show compact project selector + stories
	projListRows := minInt(4, maxInt(2, budget/3))
	if len(m.projects) > 0 {
		start, end := windowAround(m.selectedProj, len(m.projects), projListRows)
		for i := start; i < end; i++ {
			p := m.projects[i]
			cur := "  "
			st := StyleMuted
			if i == m.selectedProj {
				cur = StyleBrightSpark.Render("» ")
				st = StyleMoltenAmber
			}
			leftLines = append(leftLines, fmt.Sprintf("%s%-20s US:%d", cur, st.Render(truncate(p.Name, 20)), p.Stories))
		}
	}
	leftLines = append(leftLines, StyleUmber.Render(" "+strings.Repeat("─", leftInnerW-2)))

	if m.addingStory {
		leftLines = append(leftLines,
			StyleMoltenAmber.Render(" New Story Title:"),
			" "+StyleBrightSpark.Render(m.newStoryTitle+"█"),
			StyleMuted.Render(" (Enter save · Esc cancel)"),
		)
	} else if len(m.stories) == 0 {
		leftLines = append(leftLines, StyleMuted.Render(" No US-XX in backlog.md."), StyleMuted.Render(" Press [n] to add US-01!"))
	} else {
		for _, st := range m.stories {
			leftLines = append(leftLines, fmt.Sprintf(" %s %s %s",
				StyleBurntOrange.Render(st.ID),
				StyleBadgeCopper.Render(truncate(st.Priority, 3)),
				StyleParchment.Render(truncate(st.Title, 19)),
			))
		}
	}
	leftBox := renderFixedBox(leftLines, leftInnerW, budget, 0, !m.focusRight, true)

	rightInnerW := m.rightPaneInnerWidth(leftInnerW + 4)
	var rightLines []string
	sprintLabel := "none (press [+] to forge sprint-01.md)"
	if m.sprintFile != "" {
		sprintLabel = filepath.Base(m.sprintFile)
	}
	rightLines = append(rightLines,
		StyleBrassBold.Render("◈ SPRINT TASKS :: "+sprintLabel)+focusBadge(m.focusRight),
		StyleMuted.Render(" ←/→ switch pane · ↑/↓ select task · Space toggle [x] · [n] new US · [+] new sprint"),
		"",
	)

	if len(m.sprintTasks) == 0 {
		rightLines = append(rightLines, StyleMuted.Render(" No checklist items (`- [ ]`) found in active Sprint."))
	} else {
		taskBudget := maxInt(3, budget-5)
		start, end := windowAround(m.taskCursor, len(m.sprintTasks), taskBudget)
		for i := start; i < end; i++ {
			tk := m.sprintTasks[i]
			cur := "  "
			if i == m.taskCursor {
				cur = StyleBrightSpark.Render("» ")
			}
			box := StyleMuted.Render("[ ]")
			txtStyle := StyleParchment
			if tk.Done {
				box = StyleTextOK.Render("[x]")
				txtStyle = StyleMuted
			}
			rightLines = append(rightLines, fmt.Sprintf("%s%s %s",
				cur, box, txtStyle.Render(truncate(tk.Text, rightInnerW-10))))
		}
	}
	if m.scrumNotice != "" {
		rightLines = append(rightLines, "", " "+StyleBrightSpark.Render("◈ "+m.scrumNotice))
	}

	rightBox := renderFixedBox(rightLines, rightInnerW, budget, 0, m.focusRight, true)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m Model) renderConduitView() string {
	budget := m.bodyRowsBudget()
	leftInnerW := 38

	var portrait string
	if budget >= 16 {
		portrait = RenderFulgurPortrait(m.frame)
	} else {
		portrait = RenderFulgurBust(m.frame)
	}

	var leftLines []string
	leftLines = append(leftLines, StyleBrassBold.Render("◈ CODEX :: LADY FULGUR"))
	leftLines = append(leftLines, strings.Split(portrait, "\n")...)
	leftLines = append(leftLines,
		StyleMuted.Render("Stdio MCP: fulgur mcp --root <path>"),
		StyleKeyHint.Render("[g]")+" "+StyleParchment.Render("Preview 34 GitHub Labels"),
		StyleKeyHint.Render("[v]")+" "+StyleParchment.Render("Verify project-spine Health"),
	)
	leftBox := renderFixedBox(leftLines, leftInnerW, budget, 0, false, false)

	tools := [][2]string{
		{"opala_sprint_status", "Collect realm fronts, stories & blockers"},
		{"opala_inspect_project", "Deep stack, Git, ADR & spec dossier"},
		{"opala_check_ametista", "Smart @opalacorp/ametista gate"},
		{"opala_check_secrets", "Scan for .env vials & leaked tokens"},
		{"opala_check_doctor", "Specs, [to confirm], Writerside XML & Git"},
		{"opala_fleet_audit", "Batch multi-gate sweep across all realms"},
		{"opala_new_project", "Scaffold client project from project-spine"},
		{"opala_new_feature", "Forge Ametista-only MVVM web feature"},
		{"opala_new_api_module", "Forge Clean Architecture API module"},
		{"opala_new_sprint", "Create next sprint-XX & retro-XX pair"},
		{"opala_new_adr", "Create next numbered ADR decision"},
		{"opala_new_case_study", "Draft LGPD-gated case study pack"},
		{"opala_bootstrap_specs", "Non-destructively backfill missing specs"},
		{"opala_setup_github_labels", "Provision 34 standard GitHub labels"},
	}

	rightInnerW := m.rightPaneInnerWidth(leftInnerW + 4)
	var rightLines []string
	if len(m.conduitNotice) > 0 {
		rightLines = append(rightLines, m.conduitNotice...)
		rightLines = append(rightLines, "")
	}
	rightLines = append(rightLines, StyleBrassBold.Render(fmt.Sprintf("◈ AUTOMATON CONDUIT :: %d MCP TOOLS", len(tools)))+focusBadge(true))
	for _, t := range tools {
		rightLines = append(rightLines, fmt.Sprintf(" %-26s %s",
			StyleBurntOrange.Render(t[0]),
			StyleMuted.Render(truncate(t[1], maxInt(14, rightInnerW-30))),
		))
	}

	rightBox := renderFixedBox(rightLines, rightInnerW, budget, m.conduitScroll, true, true)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m Model) renderFooter() string {
	var hints []string
	switch {
	case m.filtering:
		hints = []string{
			StyleKeyHint.Render("[Type]") + " Filter realms",
			StyleKeyHint.Render("[Enter/Esc]") + " Done",
			StyleKeyHint.Render("[Ctrl+U]") + " Clear",
		}
	case m.addingStory:
		hints = []string{
			StyleKeyHint.Render("[Type]") + " Story title",
			StyleKeyHint.Render("[Enter]") + " Save US-XX",
			StyleKeyHint.Render("[Esc]") + " Cancel",
		}
	case m.activeTab == tabForge && m.isEditingField():
		hints = []string{
			StyleKeyHint.Render("[Type]") + " Edit",
			StyleKeyHint.Render("[↑/↓/Enter]") + " Next",
			StyleKeyHint.Render("[Ctrl+P]") + " Cycle Realm",
			StyleKeyHint.Render("[Ctrl+U]") + " Clear",
			StyleKeyHint.Render("[Esc]") + " Exit Field",
			StyleKeyHint.Render("[Ctrl+Q]") + " Quit",
		}
	default:
		upDownRole := "Select Realm"
		if m.focusRight {
			upDownRole = "Scroll Pane"
		}
		hints = []string{
			StyleKeyHint.Render("[1-6/Tab]") + " Deck",
			StyleKeyHint.Render("[←/→]") + " Switch Pane",
			StyleKeyHint.Render("[↑/↓/Wheel]") + " " + upDownRole,
			StyleKeyHint.Render("[/]") + " Filter",
			StyleKeyHint.Render("[a/s/d/b]") + " Gates",
			StyleKeyHint.Render("[f]") + " Forge",
			StyleKeyHint.Render("[q]") + " Quit",
		}
	}
	return ansi.Truncate(" "+StyleMuted.Render(strings.Join(hints, " · ")), maxInt(40, m.width), "…")
}

func compactFrontFlags(p status.ProjectStatus) string {
	if p.Name == "ametista" {
		return StyleBadgeCopper.Render("CORE")
	}
	w := StyleUmber.Render("·")
	if p.HasWeb {
		w = StyleBurntOrange.Render("W")
	}
	mb := StyleUmber.Render("·")
	if p.HasMobile {
		mb = StyleBrassBold.Render("M")
	}
	ap := StyleUmber.Render("·")
	if p.HasAPI {
		ap = StyleBrightSpark.Render("A")
	}
	return w + mb + ap
}

func windowAround(cursor, total, size int) (int, int) {
	if total <= size {
		return 0, total
	}
	start := cursor - size/2
	if start < 0 {
		start = 0
	}
	end := start + size
	if end > total {
		end = total
		start = end - size
	}
	return start, end
}

func (m Model) aggregateStats() (stories, blocked, done, total int) {
	for _, p := range m.allProjects {
		stories += p.Stories
		blocked += p.Blocked
		done += p.DoneTasks
		total += p.TotalTasks
	}
	return stories, blocked, done, total
}

func renderBlockerCount(n int) string {
	if n > 0 {
		return StyleTextFail.Render(fmt.Sprintf("Blockers: %d", n))
	}
	return StyleTextOK.Render("Blockers: 0 (Clear)")
}

func clampInt(v, low, high int) int {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
