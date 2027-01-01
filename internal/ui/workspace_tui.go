package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mrpunkdasilva/fulgur-cli/internal/agents"
	"github.com/mrpunkdasilva/fulgur-cli/internal/inspector"
	"github.com/mrpunkdasilva/fulgur-cli/internal/status"
)

type wsAgyDoneMsg struct {
	MemberBadge string
	MemberName  string
	Prompt      string
	Result      agents.RunResult
	Err         string
}

type wsMenuTab int

const (
	wsMenuTeam wsMenuTab = iota
	wsMenuReturns
	wsMenuTodo
	wsMenuMessages
	wsMenuSend
	wsMenuCount = 5
)

type wsMember struct {
	ID        string
	Badge     string
	Squad     string
	Name      string
	Role      string
	Avatar    [2]string // 2-line ASCII gravatar face inside a 5-char box
	Status    string    // IDLE | WORKING | NEEDS_YOU
	Task      string
	Progress  int
	StartedAt time.Time `json:"-"`
	ConvID    string    // real Antigravity conversation_id for --resume
}

type wsTodo struct {
	ID     string
	Owner  string
	Title  string
	Status string // todo | doing | done
}

type wsMessage struct {
	ID        string
	Thread    string // target agent badge ("ARCH SOLUTIONS", "ARCH", "SM", "PO", etc.)
	FromBadge string
	FromName  string
	IsUser    bool
	Kind      string // need_dev | need_info | blocker | info
	Body      string
	Action    string // e.g. "add_dev:FRONT" | "reply"
	Resolved  bool
	Time      string
}

type wsReturn struct {
	ID        string
	Time      string
	FromBadge string
	FromName  string
	Title     string
	Summary   string
	Details   []string
	Files     []string
	Checks    []string
}

// WorkspaceModel is the dedicated `fulgur workspace` interactive TUI.
type WorkspaceModel struct {
	root         string
	version      string
	project      string
	projects     []string
	projIdx      int
	squads       []string
	squadIdx     int
	width        int
	height       int
	frame        int
	activeMenu   wsMenuTab
	focusRight   bool
	memberCur    int
	leftScroll   int
	msgCur       int
	returnCur    int
	returnDetail bool
	rightScroll  int

	members  []wsMember
	todos    []wsTodo
	messages []wsMessage
	returns  []wsReturn

	inputMode   bool
	inputTarget string // PO | ARCH SOLUTIONS | ARCH | SELECTED | CHAT
	inputText   string
	chatAll     bool // false = DM with selected agent; true = #geral (all agents)
	liveClient  *agents.Client
	isLive      bool
	hasAgy      bool
	devCounter  int
}

func detectProjectFromCwd(root string, projNames []string) string {
	cwd, err := os.Getwd()
	if err != nil || root == "" {
		return ""
	}
	projectsRoot := filepath.Join(root, "projects")
	rel, err := filepath.Rel(projectsRoot, cwd)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	first := strings.Split(rel, string(filepath.Separator))[0]
	for _, n := range projNames {
		if n == first {
			return n
		}
	}
	return ""
}

// RunWorkspaceTUI launches the dedicated `fulgur workspace` full-screen TUI.
func RunWorkspaceTUI(root, version, project string) error {
	m := NewWorkspaceModel(root, version, project)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

// NewWorkspaceModel initializes the WorkspaceModel with the squad roster and sample items.
func NewWorkspaceModel(root, version, project string) WorkspaceModel {
	var projNames []string
	if root != "" {
		if list, err := status.Collect(root, "all"); err == nil {
			for _, p := range list {
				if p.Name != "_template" {
					projNames = append(projNames, p.Name)
				}
			}
		}
	}
	if project == "" {
		project = detectProjectFromCwd(root, projNames)
	}
	projIdx := 0
	if project != "" {
		for i, n := range projNames {
			if n == project {
				projIdx = i
				break
			}
		}
	} else if len(projNames) > 0 {
		project = projNames[0]
	}

	squads := []string{
		"Todas",
		"Squad Mass Effect",
		"Squad Zelda",
		"Squad Matrix",
		"Squad Ghost in the Shell",
		"Squad Avatar",
	}

	client := agents.NewClientFromEnv()
	hasAgy := agents.HasAgy()

	members := []wsMember{
		{
			ID:     "po",
			Badge:  "PO",
			Squad:  "Squad Mass Effect",
			Name:   "Elend Venture",
			Role:   "PO · Squad Mass Effect",
			Avatar: [2]string{" ◠ ◠ ", "  ◡  "},
			Status: "IDLE",
			Task:   "Aguardando demanda ([p] para enviar)",
		},
		{
			ID:     "sm",
			Badge:  "SM",
			Squad:  "Squad Mass Effect",
			Name:   "Sazed",
			Role:   "SM · Squad Mass Effect",
			Avatar: [2]string{" • • ", "  ‿  "},
			Status: "IDLE",
			Task:   "Pronto para revisar Sprint e impedimentos",
		},
		{
			ID:     "arch-sol",
			Badge:  "ARCH SOLUTIONS",
			Squad:  "Squad Mass Effect",
			Name:   "Vin Venture",
			Role:   "Solutions Arch · Mass Effect",
			Avatar: [2]string{" ◈ ◈ ", "  ═  "},
			Status: "IDLE",
			Task:   "Pronta para arquitetura de solução ([s])",
		},
		{
			ID:     "arch",
			Badge:  "ARCH",
			Squad:  "Squad Mass Effect",
			Name:   "Gandalf",
			Role:   "Squad Arch · Mass Effect",
			Avatar: [2]string{" ⌐■ ■", "  ─  "},
			Status: "IDLE",
			Task:   "Pronto para desenho técnico ([a])",
		},
		{
			ID:     "front",
			Badge:  "FRONT",
			Squad:  "Squad Zelda",
			Name:   "Kvothe",
			Role:   "Frontend · Squad Zelda",
			Avatar: [2]string{" ^ ^ ", "  ▽  "},
			Status: "IDLE",
			Task:   "Pronto para UI (@opalacorp/ametista)",
		},
		{
			ID:     "back",
			Badge:  "BACK",
			Squad:  "Squad Matrix",
			Name:   "Paul Atreides",
			Role:   "Backend/DBA · Squad Matrix",
			Avatar: [2]string{" ◉ ◉ ", "  ▬  "},
			Status: "IDLE",
			Task:   "Pronto para APIs e persistência",
		},
		{
			ID:     "qa-sec",
			Badge:  "QA/SEC",
			Squad:  "Squad Ghost in the Shell",
			Name:   "Yennefer",
			Role:   "QA/Sec · Ghost in the Shell",
			Avatar: [2]string{" ◆ ◆ ", "  ‿  "},
			Status: "IDLE",
			Task:   "Pronta para testes, LGPD e CI/CD",
		},
		{
			ID:     "docs",
			Badge:  "DOCS",
			Squad:  "Squad Avatar",
			Name:   "Bilbo Bolseiro",
			Role:   "Docs/DevRel · Squad Avatar",
			Avatar: [2]string{" ◔ ◔ ", "  ◡  "},
			Status: "IDLE",
			Task:   "Pronto para README, runbooks e DevRel",
		},
	}

	m := WorkspaceModel{
		root:       root,
		version:    version,
		project:    project,
		projects:   projNames,
		projIdx:    projIdx,
		squads:     squads,
		squadIdx:   0,
		width:      124,
		height:     28,
		activeMenu: wsMenuTeam,
		members:    members,
		liveClient: client,
		isLive:     client.Available(),
		hasAgy:     hasAgy,
		devCounter: 1,
	}
	m.loadWorkspaceState()
	m.reloadProjectData()
	return m
}

type wsPersistedState struct {
	Returns      []wsReturn        `json:"returns"`
	Messages     []wsMessage       `json:"messages"`
	ConvIDs      map[string]string `json:"convIds,omitempty"`
	ExtraMembers []wsMember        `json:"extraMembers,omitempty"`
	DevCounter   int               `json:"devCounter,omitempty"`
}

func (m WorkspaceModel) workspaceStatePath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	slug := m.project
	if slug == "" {
		slug = "_root"
	}
	return filepath.Join(home, ".local", "share", "fulgur", "workspace", slug+".json")
}

func (m *WorkspaceModel) loadWorkspaceState() {
	path := m.workspaceStatePath()
	if path == "" {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var st wsPersistedState
	if err := json.Unmarshal(raw, &st); err != nil {
		return
	}
	m.returns = st.Returns
	m.messages = st.Messages
	if st.DevCounter > m.devCounter {
		m.devCounter = st.DevCounter
	}
	for _, em := range st.ExtraMembers {
		em.Status = "IDLE"
		m.members = append(m.members, em)
	}
	for i := range m.members {
		if cid, ok := st.ConvIDs[m.members[i].Badge]; ok && cid != "" {
			m.members[i].ConvID = cid
		}
	}
}

func (m WorkspaceModel) saveWorkspaceState() {
	path := m.workspaceStatePath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	convIDs := map[string]string{}
	var extras []wsMember
	baseBadges := map[string]bool{
		"PO": true, "SM": true, "ARCH SOLUTIONS": true, "ARCH": true, "FRONT": true, "BACK": true, "QA/SEC": true, "DOCS": true,
	}
	for _, mem := range m.members {
		if mem.ConvID != "" {
			convIDs[mem.Badge] = mem.ConvID
		}
		if !baseBadges[mem.Badge] {
			extras = append(extras, mem)
		}
	}
	st := wsPersistedState{
		Returns:      m.returns,
		Messages:     m.messages,
		ConvIDs:      convIDs,
		ExtraMembers: extras,
		DevCounter:   m.devCounter,
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, raw, 0o600)
}

// reloadProjectData loads real backlog/sprint items and real git history for the active project.
func (m *WorkspaceModel) reloadProjectData() {
	projDir := agents.ResolveProjectDir(m.root, m.project)
	var todos []wsTodo

	if _, tasks, err := inspector.LoadLatestSprintTasks(projDir); err == nil {
		for i, t := range tasks {
			st := "todo"
			if t.Done {
				st = "done"
			}
			todos = append(todos, wsTodo{
				ID:     fmt.Sprintf("SP-%02d", i+1),
				Owner:  "SPRINT",
				Title:  t.Text,
				Status: st,
			})
		}
	}

	for _, s := range inspector.LoadBacklogStories(projDir) {
		st := "todo"
		low := strings.ToLower(s.Status)
		if strings.Contains(low, "done") {
			st = "done"
		} else if strings.Contains(low, "progress") || strings.Contains(low, "doing") {
			st = "doing"
		}
		todos = append(todos, wsTodo{
			ID:     s.ID,
			Owner:  s.Priority,
			Title:  s.Title,
			Status: st,
		})
	}
	m.todos = todos

	// Load real git status & recent commits as initial real deliverables if empty
	if len(m.returns) == 0 {
		changed := agents.GitChangedFiles(projDir)
		commits := agents.GitRecentCommits(projDir, 5)
		now := time.Now().Format("15:04")
		if len(changed) > 0 {
			m.returns = append(m.returns, wsReturn{
				ID:        "GIT-DIFF",
				Time:      now,
				FromBadge: "GIT",
				FromName:  "Working Tree",
				Title:     fmt.Sprintf("%d arquivo(s) modificado(s) em %s", len(changed), projOrRoot(m.project)),
				Summary:   "Alterações locais ainda não commitadas detectadas pelo git status.",
				Details:   changed,
				Files:     changed,
			})
		}
		for i, c := range commits {
			m.returns = append(m.returns, wsReturn{
				ID:        fmt.Sprintf("GIT-%02d", i+1),
				Time:      now,
				FromBadge: "GIT",
				FromName:  "Histórico",
				Title:     c,
				Summary:   "Commit registrado no repositório: " + c,
				Details:   []string{c},
			})
		}
	}
}

func (m WorkspaceModel) Init() tea.Cmd {
	return tickCmd()
}

func (m WorkspaceModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		m.frame++
		m.advanceWorkers()
		return m, tickCmd()

	case wsAgyDoneMsg:
		m.handleAgyDone(msg)
		return m, nil

	case tea.MouseMsg:
		return m.handleWsMouse(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *WorkspaceModel) advanceWorkers() {
	for i := range m.members {
		if m.members[i].Status != "WORKING" {
			continue
		}
		if m.hasAgy {
			// Real agy subprocess is running; pulse progress gently until wsAgyDoneMsg arrives
			if m.members[i].Progress < 90 {
				m.members[i].Progress += 2
			}
			continue
		}
		m.members[i].Progress += 2
		if m.members[i].Progress >= 100 {
			m.members[i].Progress = 100
			m.members[i].Status = "IDLE"
			finishedTask := m.members[i].Task
			m.members[i].Task = "Concluído — pronto para próxima tarefa"
			m.returns = append([]wsReturn{{
				ID:        fmt.Sprintf("RET-%02d", len(m.returns)+1),
				Time:      time.Now().Format("15:04"),
				FromBadge: m.members[i].Badge,
				FromName:  m.members[i].Name,
				Title:     truncate(finishedTask, 54),
				Summary:   "Entrega concluída: " + finishedTask,
				Details: []string{
					"Tarefa executada dentro do escopo definido para " + projOrRoot(m.project) + ".",
				},
				Files:  []string{projOrRoot(m.project) + "/"},
				Checks: []string{"Verificação concluída sem erros"},
			}}, m.returns...)
		}
	}
}

func (m *WorkspaceModel) handleAgyDone(msg wsAgyDoneMsg) {
	now := time.Now().Format("15:04")
	for i := range m.members {
		if m.members[i].Badge == msg.MemberBadge {
			m.members[i].Status = "IDLE"
			m.members[i].Progress = 100
			if msg.Result.ConversationID != "" {
				m.members[i].ConvID = msg.Result.ConversationID
			}
			if msg.Err != "" {
				m.members[i].Task = "Erro: " + truncate(msg.Err, 48)
			} else {
				m.members[i].Task = "Concluído — pronto para próxima tarefa"
			}
			break
		}
	}

	if msg.Err != "" {
		m.messages = append(m.messages, wsMessage{
			ID:        fmt.Sprintf("e-%d", time.Now().UnixNano()),
			Thread:    msg.MemberBadge,
			FromBadge: msg.MemberBadge,
			FromName:  msg.MemberName,
			Body:      "Falha ao executar: " + msg.Err,
			Resolved:  true,
			Time:      now,
		})
		return
	}

	resp := strings.TrimSpace(msg.Result.Response)
	if resp == "" {
		resp = "(Concluído sem texto de saída)"
	}

	m.messages = append(m.messages, wsMessage{
		ID:        fmt.Sprintf("a-%d", time.Now().UnixNano()),
		Thread:    msg.MemberBadge,
		FromBadge: msg.MemberBadge,
		FromName:  msg.MemberName,
		Body:      resp,
		Resolved:  true,
		Time:      now,
	})

	var detailLines []string
	for _, ln := range strings.Split(resp, "\n") {
		detailLines = append(detailLines, strings.TrimRight(ln, "\r"))
	}

	m.returns = append([]wsReturn{{
		ID:        fmt.Sprintf("RET-%02d", len(m.returns)+1),
		Time:      now,
		FromBadge: msg.MemberBadge,
		FromName:  msg.MemberName,
		Title:     truncate(msg.Prompt, 64),
		Summary:   truncate(cleanMarkdownLine(resp), 120),
		Details:   detailLines,
		Files:     msg.Result.ChangedFiles,
		Checks:    []string{fmt.Sprintf("agy status=%s · %.1fs", msg.Result.Status, msg.Result.DurationSec)},
	}}, m.returns...)
	m.reloadProjectData()
	m.saveWorkspaceState()
}

func (m WorkspaceModel) cmdRunAgy(badge, name, roleID, resumeID, prompt string) tea.Cmd {
	workDir := agents.ResolveProjectDir(m.root, m.project)
	opalaRoot := m.root
	project := m.project
	return func() tea.Msg {
		res, err := agents.RunAgy(context.Background(), agents.RunOptions{
			OpalaRoot: opalaRoot,
			WorkDir:   workDir,
			ResumeID:  resumeID,
			Role:      roleID,
			Project:   project,
			Mode:      "auto",
			Prompt:    prompt,
		}, nil)
		errStr := ""
		if err != nil {
			errStr = err.Error()
		}
		return wsAgyDoneMsg{
			MemberBadge: badge,
			MemberName:  name,
			Prompt:      prompt,
			Result:      res,
			Err:         errStr,
		}
	}
}

func (m WorkspaceModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}

	if m.inputMode {
		switch key {
		case "esc":
			m.inputMode = false
			m.inputText = ""
			return m, nil
		case "ctrl+u":
			m.inputText = ""
			return m, nil
		case "backspace":
			if len(m.inputText) > 0 {
				r := []rune(m.inputText)
				m.inputText = string(r[:len(r)-1])
			}
			return m, nil
		case "enter":
			text := strings.TrimSpace(m.inputText)
			target := m.inputTarget
			m.inputMode = false
			m.inputText = ""
			if text != "" {
				return m, m.submitWorkspaceInput(target, text)
			}
			return m, nil
		default:
			if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
				m.inputText += string(msg.Runes)
			}
			return m, nil
		}
	}

	switch key {
	case "q":
		return m, tea.Quit
	case "tab":
		m.activeMenu = (m.activeMenu + 1) % wsMenuCount
		m.rightScroll = 0
	case "shift+tab":
		m.activeMenu = (m.activeMenu + wsMenuCount - 1) % wsMenuCount
		m.rightScroll = 0
	case "1":
		m.activeMenu = wsMenuTeam
		m.returnDetail = false
		m.rightScroll = 0
	case "2":
		m.activeMenu = wsMenuReturns
		m.returnDetail = false
		m.rightScroll = 0
	case "3":
		m.activeMenu = wsMenuTodo
		m.returnDetail = false
		m.rightScroll = 0
	case "4":
		m.activeMenu = wsMenuMessages
		m.returnDetail = false
		m.rightScroll = 0
	case "5":
		m.activeMenu = wsMenuSend
		m.returnDetail = false
		m.rightScroll = 0
	case "left", "h":
		m.focusRight = false
	case "right", "l":
		m.focusRight = true
	case "esc":
		if m.activeMenu == wsMenuReturns && m.returnDetail {
			m.returnDetail = false
			m.rightScroll = 0
		}
	case "up", "k":
		if m.focusRight {
			if m.activeMenu == wsMenuReturns && !m.returnDetail {
				if m.returnCur > 0 {
					m.returnCur--
				}
			} else if m.activeMenu == wsMenuMessages && m.msgCur > 0 {
				m.msgCur--
			} else if m.rightScroll > 0 {
				m.rightScroll--
			}
		} else if m.memberCur > 0 {
			m.memberCur--
			if m.memberCur*3 < m.leftScroll {
				m.leftScroll = maxInt(0, m.memberCur*3)
			}
		}
	case "down", "j":
		if m.focusRight {
			if m.activeMenu == wsMenuReturns && !m.returnDetail {
				if m.returnCur < len(m.returns)-1 {
					m.returnCur++
				}
			} else if m.activeMenu == wsMenuMessages && m.msgCur < len(m.messages)-1 {
				m.msgCur++
			} else {
				m.rightScroll++
			}
		} else if vis := m.visibleMemberIndices(); m.memberCur < len(vis)-1 {
			m.memberCur++
			budget := maxInt(6, m.height-9)
			if (m.memberCur+1)*3 > m.leftScroll+budget {
				m.leftScroll = maxInt(0, (m.memberCur+1)*3-budget)
			}
		}
	case "[":
		m.switchSquad(m.squadIdx - 1)
	case "]", "ctrl+s":
		m.switchSquad(m.squadIdx + 1)
	case "<":
		m.switchProject(-1)
	case ">", "ctrl+p":
		m.switchProject(1)
	case "p":
		m.activeMenu = wsMenuSend
		m.inputMode = true
		m.inputTarget = "PO"
		m.inputText = ""
	case "s":
		m.activeMenu = wsMenuSend
		m.inputMode = true
		m.inputTarget = "ARCH SOLUTIONS"
		m.inputText = ""
	case "a":
		m.activeMenu = wsMenuSend
		m.inputMode = true
		m.inputTarget = "ARCH"
		m.inputText = ""
	case "n":
		m.activeMenu = wsMenuSend
		m.inputMode = true
		m.inputTarget = m.members[m.selectedMemberIndex()].Badge
		m.inputText = ""
	case "+":
		m.addDevForActiveSquad()
	case "c":
		if m.activeMenu == wsMenuMessages {
			m.chatAll = !m.chatAll
			m.rightScroll = 0
		}
	case "i", "enter":
		if m.activeMenu == wsMenuReturns && len(m.returns) > 0 {
			m.returnDetail = !m.returnDetail
			m.rightScroll = 0
		} else if m.activeMenu == wsMenuMessages {
			m.inputMode = true
			m.inputTarget = "CHAT"
			m.inputText = ""
		}
	case "y":
		m.resolveSelectedMessage()
	case "r":
		if m.activeMenu == wsMenuMessages {
			m.inputMode = true
			m.inputTarget = "CHAT"
			m.inputText = ""
		} else {
			m.reloadProjectData()
		}
	}
	return m, nil
}

func (m WorkspaceModel) activeSquadName() string {
	if len(m.squads) == 0 {
		return "Todas"
	}
	return m.squads[clampInt(m.squadIdx, 0, len(m.squads)-1)]
}

func (m WorkspaceModel) visibleMemberIndices() []int {
	active := m.activeSquadName()
	out := make([]int, 0, len(m.members))
	for i, mem := range m.members {
		if m.squadIdx == 0 || mem.Squad == active {
			out = append(out, i)
		}
	}
	if len(out) == 0 {
		for i := range m.members {
			out = append(out, i)
		}
	}
	return out
}

func (m WorkspaceModel) selectedMemberIndex() int {
	vis := m.visibleMemberIndices()
	if len(vis) == 0 {
		return 0
	}
	return vis[clampInt(m.memberCur, 0, len(vis)-1)]
}

func (m *WorkspaceModel) switchProject(delta int) {
	if len(m.projects) == 0 {
		return
	}
	m.saveWorkspaceState()
	n := len(m.projects)
	m.projIdx = ((m.projIdx+delta)%n + n) % n
	m.project = m.projects[m.projIdx]
	m.returns = nil
	m.messages = nil
	m.memberCur = 0
	m.leftScroll = 0
	m.returnCur = 0
	m.returnDetail = false
	m.rightScroll = 0
	m.loadWorkspaceState()
	m.reloadProjectData()
}

func (m *WorkspaceModel) switchSquad(idx int) {
	if len(m.squads) == 0 {
		return
	}
	n := len(m.squads)
	m.squadIdx = ((idx % n) + n) % n
	m.memberCur = 0
	m.leftScroll = 0
	m.rightScroll = 0
}

func (m *WorkspaceModel) addDevForActiveSquad() {
	switch m.activeSquadName() {
	case "Squad Matrix":
		m.addDevMember("BACK")
	case "Squad Ghost in the Shell":
		m.addDevMember("QA/SEC")
	case "Squad Avatar":
		m.addDevMember("DOCS")
	default:
		m.addDevMember("FRONT")
	}
}

func (m *WorkspaceModel) addDevMember(kind string) {
	m.devCounter++
	names := []string{
		"Kaladin Stormblessed",
		"Ciri",
		"Ged",
		"Darrow O'Lykos",
		"Jasnah Kholin",
		"Hari Seldon",
		"Aragorn",
		"Chani",
	}
	name := names[(m.devCounter-1)%len(names)]
	badge := fmt.Sprintf("%s-%d", kind, m.devCounter)
	squad := "Squad Zelda"
	role := "Frontend Dev · Squad Zelda"
	switch kind {
	case "BACK":
		squad = "Squad Matrix"
		role = "Backend Dev · Squad Matrix"
	case "QA/SEC":
		squad = "Squad Ghost in the Shell"
		role = "QA/Sec · Ghost in the Shell"
	case "DOCS":
		squad = "Squad Avatar"
		role = "Docs/DevRel · Squad Avatar"
	}
	m.members = append(m.members, wsMember{
		ID:     strings.ToLower(badge),
		Badge:  badge,
		Squad:  squad,
		Name:   name,
		Role:   role,
		Avatar: [2]string{" ◇ ◇ ", "  ◡  "},
		Status: "IDLE",
		Task:   "Recém-adicionado à squad — pronto para tarefa",
	})
	m.returns = append([]wsReturn{{
		ID:        fmt.Sprintf("RET-%02d", len(m.returns)+1),
		Time:      time.Now().Format("15:04"),
		FromBadge: "SQUAD",
		FromName:  "Workspace",
		Title:     fmt.Sprintf("Novo dev adicionado: %s (%s)", name, badge),
		Summary:   fmt.Sprintf("Novo membro adicionado na squad: %s (%s).", name, badge),
		Details:   []string{"Membro integrado ao roster ativo e disponível para receber demandas."},
	}}, m.returns...)
	m.saveWorkspaceState()
}

func (m *WorkspaceModel) resolveSelectedMessage() {
	if len(m.messages) == 0 {
		return
	}
	idx := clampInt(m.msgCur, 0, len(m.messages)-1)
	msg := &m.messages[idx]
	if msg.Resolved {
		return
	}
	msg.Resolved = true
	if strings.HasPrefix(msg.Action, "add_dev:") {
		kind := strings.TrimPrefix(msg.Action, "add_dev:")
		m.addDevMember(kind)
	}
	for i := range m.members {
		if m.members[i].Badge == msg.FromBadge && m.members[i].Status == "NEEDS_YOU" {
			m.members[i].Status = "WORKING"
			m.members[i].Progress = 15
			m.members[i].Task = "Pedido aprovado — executando"
		}
	}
	m.returns = append([]wsReturn{{
		ID:        fmt.Sprintf("RET-%02d", len(m.returns)+1),
		Time:      time.Now().Format("15:04"),
		FromBadge: msg.FromBadge,
		FromName:  msg.FromName,
		Title:     "Solicitação atendida/aprovada",
		Summary:   "Solicitação atendida/aprovada: " + msg.Body,
		Details:   []string{"Desbloqueio confirmado pelo usuário e agente retomou execução."},
	}}, m.returns...)
}

func (m *WorkspaceModel) submitWorkspaceInput(target, text string) tea.Cmd {
	now := time.Now().Format("15:04")
	if target == "CHAT" || target == "REPLY" {
		sel := &m.members[m.selectedMemberIndex()]
		m.messages = append(m.messages, wsMessage{
			ID:        fmt.Sprintf("u-%d", time.Now().UnixNano()),
			Thread:    sel.Badge,
			FromBadge: "VOCÊ",
			FromName:  "Gustavo",
			IsUser:    true,
			Body:      text,
			Resolved:  true,
			Time:      now,
		})

		low := strings.ToLower(text)
		isApproval := strings.Contains(low, "sim") || strings.Contains(low, "pode") ||
			strings.Contains(low, "aprova") || strings.Contains(low, "contrata") ||
			strings.Contains(low, "ok") || strings.Contains(low, "add") || strings.Contains(low, "chama")

		for i := range m.messages {
			if m.messages[i].Thread == sel.Badge && !m.messages[i].Resolved && !m.messages[i].IsUser {
				m.messages[i].Resolved = true
				if strings.HasPrefix(m.messages[i].Action, "add_dev:") && isApproval {
					kind := strings.TrimPrefix(m.messages[i].Action, "add_dev:")
					m.addDevMember(kind)
				}
			}
		}

		sel.Status = "WORKING"
		sel.Progress = 12
		sel.StartedAt = time.Now()
		sel.Task = text

		if m.hasAgy {
			roleID := badgeToRoleID(sel.Badge)
			m.saveWorkspaceState()
			return m.cmdRunAgy(sel.Badge, sel.Name, roleID, sel.ConvID, text)
		}

		replyText := fmt.Sprintf("Confirmado! Executando em %s (modo local sem agy no PATH).", projOrRoot(m.project))
		m.messages = append(m.messages, wsMessage{
			ID:        fmt.Sprintf("a-%d", time.Now().UnixNano()),
			Thread:    sel.Badge,
			FromBadge: sel.Badge,
			FromName:  sel.Name,
			Body:      replyText,
			Resolved:  true,
			Time:      now,
		})
		m.saveWorkspaceState()
		return nil
	}

	// Dispatch from [5] ENVIAR to a specific squad role
	var chosen *wsMember
	for i := range m.members {
		if m.members[i].Badge == target {
			chosen = &m.members[i]
			break
		}
	}
	if chosen == nil && len(m.members) > 0 {
		chosen = &m.members[0]
	}

	if chosen != nil {
		chosen.Status = "WORKING"
		chosen.Progress = 10
		chosen.StartedAt = time.Now()
		chosen.Task = text
		m.messages = append(m.messages, wsMessage{
			ID:        fmt.Sprintf("u-%d", time.Now().UnixNano()),
			Thread:    chosen.Badge,
			FromBadge: "VOCÊ",
			FromName:  "Gustavo",
			IsUser:    true,
			Body:      text,
			Resolved:  true,
			Time:      now,
		})
		m.activeMenu = wsMenuTeam
		m.saveWorkspaceState()
		if m.hasAgy {
			return m.cmdRunAgy(chosen.Badge, chosen.Name, badgeToRoleID(chosen.Badge), chosen.ConvID, text)
		}
	}
	return nil
}

func (m WorkspaceModel) View() string {
	topBar := m.renderWsTopBar()
	budget := maxInt(10, m.height-6)

	leftTotalW := 42
	if m.width < 100 {
		leftTotalW = 34
	}
	leftInnerW := leftTotalW - 4
	rightInnerW := maxInt(36, m.width-leftTotalW-6)

	leftLines := m.renderLeftRoster(leftInnerW)
	rightLines := m.renderRightWorkspace(rightInnerW)

	leftBox := renderFixedBox(leftLines, leftInnerW, budget, m.leftScroll, !m.focusRight, true)
	rightBox := renderFixedBox(rightLines, rightInnerW, budget, m.rightScroll, m.focusRight, true)
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
	footer := m.renderWsFooter()
	return lipgloss.JoinVertical(lipgloss.Left, topBar, body, footer)
}

func (m WorkspaceModel) pendingMsgCount() int {
	n := 0
	for _, msg := range m.messages {
		if !msg.IsUser && !msg.Resolved {
			n++
		}
	}
	return n
}

func badgeToRoleID(badge string) string {
	switch {
	case badge == "PO":
		return "product-owner"
	case badge == "SM":
		return "scrum-master"
	case badge == "ARCH SOLUTIONS" || badge == "ARCH":
		return "architect"
	case strings.HasPrefix(badge, "FRONT"):
		return "frontend-dev"
	case strings.HasPrefix(badge, "BACK"):
		return "backend-dev"
	case strings.HasPrefix(badge, "QA"):
		return "qa-engineer"
	case strings.HasPrefix(badge, "DOCS"):
		return "tech-writer-devrel"
	default:
		return "product-owner"
	}
}

func shortSquadLabel(sq string) string {
	switch sq {
	case "Todas":
		return "Todas"
	case "Squad Ghost in the Shell":
		return "Ghost in the Shell"
	default:
		return strings.TrimPrefix(sq, "Squad ")
	}
}

func (m WorkspaceModel) squadCount(sq string) int {
	if sq == "Todas" {
		return len(m.members)
	}
	n := 0
	for _, mem := range m.members {
		if mem.Squad == sq {
			n++
		}
	}
	return n
}

func (m WorkspaceModel) renderWsTopBar() string {
	gear := GearFrames[(m.frame/2)%len(GearFrames)]
	proj := m.project
	if proj == "" {
		proj = "workspace"
	}
	mode := StyleTextWarn.Render("LOCAL")
	if m.hasAgy {
		mode = StyleTextOK.Render("LIVE: agy")
	} else if m.isLive {
		mode = StyleTextOK.Render("LIVE LS")
	}

	innerW := maxInt(40, m.width-4)

	// Row 1: Brand + interactive Project Switcher strip + Live status
	projStrip := StyleBadgeCopper.Render(proj)
	if len(m.projects) > 1 {
		prevIdx := (m.projIdx - 1 + len(m.projects)) % len(m.projects)
		nextIdx := (m.projIdx + 1) % len(m.projects)
		counter := StyleMuted.Render(fmt.Sprintf("(%d/%d)", m.projIdx+1, len(m.projects)))
		projStrip = fmt.Sprintf("%s %s %s %s %s",
			StyleKeyHint.Render("◀ [<]"),
			StyleMuted.Render(m.projects[prevIdx]+" ·"),
			StyleTabActive.Render(proj),
			counter,
			StyleMuted.Render("· "+m.projects[nextIdx])+" "+StyleKeyHint.Render("[>] ▶"),
		)
	}
	row1Left := fmt.Sprintf("%s %s  │  %s",
		StyleBrassBold.Render(gear),
		StyleBurntOrange.Render("FULGUR WORKSPACE"),
		projStrip,
	)
	gap1 := maxInt(2, innerW-lipgloss.Width(row1Left)-lipgloss.Width(mode))
	row1 := ansi.Truncate(row1Left+strings.Repeat(" ", gap1)+mode, innerW, "…")

	// Row 2: Squad Switcher strip
	var squadTabs []string
	for i, sq := range m.squads {
		lbl := fmt.Sprintf("%s (%d)", shortSquadLabel(sq), m.squadCount(sq))
		if i == m.squadIdx {
			squadTabs = append(squadTabs, StyleTabActive.Render(lbl))
		} else {
			squadTabs = append(squadTabs, StyleTabInactive.Render(lbl))
		}
	}
	row2 := ansi.Truncate(
		StyleBrassBold.Render("SQUADS ")+StyleKeyHint.Render("[/]")+"  "+strings.Join(squadTabs, " "),
		innerW,
		"…",
	)

	return StyleRivetCard.Render(row1 + "\n" + row2)
}

func (m WorkspaceModel) renderLeftRoster(innerW int) []string {
	contentW := maxInt(16, innerW-2)
	vis := m.visibleMemberIndices()
	title := strings.ToUpper(m.activeSquadName())
	if m.squadIdx == 0 {
		title = "TODAS AS SQUADS"
	}
	lines := []string{
		StyleBurntOrange.Render(fmt.Sprintf("◆ %s (%d)", title, len(vis))) + focusBadge(!m.focusRight),
		StyleUmber.Render(strings.Repeat("─", contentW)),
	}

	for vIdx, memIdx := range vis {
		mem := m.members[memIdx]
		sel := vIdx == m.memberCur
		statusText := StyleMuted.Render("IDLE")
		switch mem.Status {
		case "WORKING":
			spin := SparkSpinFrames[(m.frame+memIdx)%len(SparkSpinFrames)]
			if m.hasAgy && !mem.StartedAt.IsZero() {
				elapsed := int(time.Since(mem.StartedAt).Seconds())
				statusText = StyleTextOK.Render(fmt.Sprintf("%s WORKING %ds", spin, elapsed))
			} else {
				statusText = StyleTextOK.Render(fmt.Sprintf("%s WORKING %d%%", spin, mem.Progress))
			}
		case "NEEDS_YOU":
			statusText = StyleTextWarn.Render("! PRECISA DE VOCÊ")
		}

		borderStyle := StyleUmber
		nameStyle := StyleParchment
		prefix := "  "
		if sel {
			borderStyle = StyleBrightSpark
			nameStyle = StyleBrassBold
			prefix = StyleBrightSpark.Render("▸ ")
		}

		boxTop := borderStyle.Render("┌─────┐")
		boxMid := borderStyle.Render("│") + StyleBrightSpark.Render(mem.Avatar[0]) + borderStyle.Render("│")
		boxBot := borderStyle.Render("└─────┘")

		badge := StyleBadgeCopper.Render(mem.Badge)
		lines = append(lines,
			fmt.Sprintf("%s%s %s %s", prefix, boxTop, badge, statusText),
			fmt.Sprintf("  %s %s", boxMid, nameStyle.Render(mem.Name)),
			fmt.Sprintf("  %s %s", boxBot, StyleMuted.Render(mem.Role)),
		)
	}
	return lines
}

func (m WorkspaceModel) renderRightWorkspace(innerW int) []string {
	menuLabels := []string{
		"[1] O QUE FAZEM",
		"[2] RETORNOS",
		"[3] A FAZER",
		fmt.Sprintf("[4] CHAT (%d)", m.pendingMsgCount()),
		"[5] ENVIAR",
	}
	var tabs []string
	for i, lbl := range menuLabels {
		if wsMenuTab(i) == m.activeMenu {
			tabs = append(tabs, StyleTabActive.Render(lbl))
		} else {
			tabs = append(tabs, StyleTabInactive.Render(lbl))
		}
	}

	contentW := maxInt(16, innerW-2)
	lines := []string{
		ansi.Truncate(strings.Join(tabs, " "), contentW, "…"),
		StyleUmber.Render(strings.Repeat("─", contentW)),
	}

	switch m.activeMenu {
	case wsMenuTeam:
		teamTitle := "O QUE CADA MEMBRO DO TIME ESTÁ FAZENDO"
		if m.squadIdx > 0 {
			teamTitle = strings.ToUpper(m.activeSquadName()) + " — O QUE ESTÃO FAZENDO"
		}
		lines = append(lines, StyleBurntOrange.Render(teamTitle)+focusBadge(m.focusRight), "")
		for _, memIdx := range m.visibleMemberIndices() {
			mem := m.members[memIdx]
			st := StyleMuted.Render("[IDLE]")
			if mem.Status == "WORKING" {
				if m.hasAgy && !mem.StartedAt.IsZero() {
					elapsed := int(time.Since(mem.StartedAt).Seconds())
					st = StyleTextOK.Render(fmt.Sprintf("[WORKING %ds]", elapsed))
				} else {
					st = StyleTextOK.Render(fmt.Sprintf("[WORKING %3d%%]", mem.Progress))
				}
			} else if mem.Status == "NEEDS_YOU" {
				st = StyleTextWarn.Render("[NEEDS YOU]")
			}
			lines = append(lines,
				fmt.Sprintf("  %s %s  %s  %s", StyleBrassBold.Render(mem.Badge), StyleMuted.Render("("+mem.Name+")"), StyleMuted.Render("["+mem.Squad+"]"), st),
			)
			for _, w := range wrapText(mem.Task, contentW-6) {
				lines = append(lines, "     "+w)
			}
			lines = append(lines, "")
		}

	case wsMenuReturns:
		if m.returnDetail && len(m.returns) > 0 {
			r := m.returns[clampInt(m.returnCur, 0, len(m.returns)-1)]
			lines = append(lines,
				fmt.Sprintf("%s  %s %s  %s",
					StyleKeyHint.Render("[Esc/Enter] ← Voltar"),
					StyleBrassBold.Render(r.ID),
					StyleBadgeCopper.Render(r.FromBadge),
					StyleMuted.Render(r.FromName+" · "+r.Time),
				),
				StyleUmber.Render(strings.Repeat("─", contentW)),
				StyleBurntOrange.Render(r.Title),
				"",
			)
			if len(r.Details) > 0 {
				lines = append(lines, renderMarkdownLines(strings.Join(r.Details, "\n"), contentW)...)
			} else if r.Summary != "" {
				lines = append(lines, renderMarkdownLines(r.Summary, contentW)...)
			}
			if len(r.Files) > 0 {
				lines = append(lines, "", StyleBrassBold.Render("ARQUIVOS TOCADOS:"))
				for _, f := range r.Files {
					lines = append(lines, "  "+StyleMoltenAmber.Render(truncate(f, contentW-4)))
				}
			}
			if len(r.Checks) > 0 {
				lines = append(lines, "", StyleBrassBold.Render("VERIFICAÇÕES / CHECKS:"))
				for _, c := range r.Checks {
					lines = append(lines, "  "+StyleTextOK.Render("✓ "+truncate(c, contentW-6)))
				}
			}
			break
		}

		lines = append(lines,
			StyleBurntOrange.Render("RETORNOS E ENTREGAS DOS AGENTS")+focusBadge(m.focusRight),
			StyleMuted.Render("  [→] Focar lista · [↑/↓] Selecionar · [Enter] Abrir entrega detalhada"),
			"",
		)
		if len(m.returns) == 0 {
			lines = append(lines, StyleMuted.Render("  Nenhuma entrega registrada ainda."))
		}
		for i, r := range m.returns {
			cur := "  "
			titleStyle := StyleParchment
			if i == m.returnCur {
				cur = StyleBrightSpark.Render("▸ ")
				titleStyle = StyleBrassBold
			}
			title := r.Title
			if title == "" {
				title = r.Summary
			}
			lines = append(lines,
				fmt.Sprintf("%s%s %s %s  %s", cur, StyleMuted.Render(r.Time), StyleBadgeCopper.Render(r.FromBadge), StyleMuted.Render(r.FromName), titleStyle.Render(truncate(title, maxInt(20, contentW-34)))),
			)
			for _, w := range wrapText(cleanMarkdownLine(r.Summary), contentW-7) {
				lines = append(lines, "     "+StyleMuted.Render(w))
			}
			lines = append(lines, "")
		}

	case wsMenuTodo:
		lines = append(lines, StyleBurntOrange.Render("O QUE TEMOS PARA FAZER (BACKLOG)")+focusBadge(m.focusRight), "")
		if len(m.todos) == 0 {
			lines = append(lines,
				StyleMuted.Render("  Sem tarefas encontradas em spec/scrum/ para "+projOrRoot(m.project)+"."),
				StyleMuted.Render("  Aperte [p] para passar uma nova demanda ao PO."),
			)
		}
		for _, t := range m.todos {
			box := "[ ]"
			st := StyleMuted
			if t.Status == "doing" {
				box = "[~]"
				st = StyleBrightSpark
			} else if t.Status == "done" {
				box = "[x]"
				st = StyleTextOK
			}
			lines = append(lines, fmt.Sprintf("  %s %s  %s — %s",
				st.Render(box),
				StyleBrassBold.Render(t.ID),
				StyleBadgeCopper.Render(t.Owner),
				truncate(t.Title, maxInt(20, contentW-26)),
			))
		}

	case wsMenuMessages:
		sel := m.members[m.selectedMemberIndex()]
		headerLeft := StyleBrassBold.Render("@"+sel.Name) + " " + StyleMuted.Render("("+sel.Badge+")")
		headerRight := StyleMuted.Render("[c] #geral · [i] escrever")
		if m.chatAll {
			headerLeft = StyleBrassBold.Render("#geral") + " " + StyleMuted.Render("(todos os agents)")
			headerRight = StyleMuted.Render("[c] DM · [i] escrever")
		}
		gap := maxInt(2, contentW-lipgloss.Width(headerLeft)-lipgloss.Width(headerRight))
		lines = append(lines,
			headerLeft+strings.Repeat(" ", gap)+headerRight,
			StyleUmber.Render(strings.Repeat("─", contentW)),
		)

		var visible []wsMessage
		for _, msg := range m.messages {
			if m.chatAll || msg.Thread == sel.Badge {
				visible = append(visible, msg)
			}
		}

		if len(visible) == 0 {
			lines = append(lines, "", StyleMuted.Render("  Nenhuma mensagem ainda. Aperte [i] ou [Enter] para mandar uma mensagem."))
		} else {
			lines = append(lines, "")
			for _, msg := range visible {
				if msg.IsUser {
					lines = append(lines, fmt.Sprintf("  %s  %s", StyleTextOK.Render("Você"), StyleMuted.Render(msg.Time)))
				} else {
					dot := ""
					if !msg.Resolved {
						dot = " " + StyleTextWarn.Render("•")
					}
					lines = append(lines, fmt.Sprintf("  %s  %s%s", StyleBrassBold.Render(msg.FromName), StyleMuted.Render(msg.FromBadge+" · "+msg.Time), dot))
				}
				for _, w := range renderMarkdownLines(msg.Body, contentW-4) {
					lines = append(lines, "  "+w)
				}
				lines = append(lines, "")
			}
		}

		// Pin clean input bar at bottom of the chat pane
		budget := maxInt(10, m.height-6)
		for len(lines) < budget-4 {
			lines = append(lines, "")
		}
		lines = append(lines, StyleUmber.Render(strings.Repeat("─", contentW)))
		if m.inputMode && m.inputTarget == "CHAT" {
			lines = append(lines,
				StyleBrightSpark.Render("  > "+m.inputText+"█"),
				StyleMuted.Render("  Enter enviar · Esc cancelar"),
			)
		} else {
			lines = append(lines,
				StyleMuted.Render(fmt.Sprintf("  > Mensagem para %s…  (aperte [i] ou [Enter])", sel.Name)),
			)
		}

	case wsMenuSend:
		lines = append(lines, StyleBurntOrange.Render("ENVIAR DEMANDA / CONVERSAR COM O TIME")+focusBadge(m.focusRight), "")
		if m.inputMode {
			lines = append(lines,
				StyleBrassBold.Render(fmt.Sprintf("Para %s (projeto: %s):", m.inputTarget, m.project)),
				StyleBrightSpark.Render("> "+m.inputText+"█"),
				"",
				StyleMuted.Render("[Enter] Enviar · [Esc] Cancelar · [Ctrl+U] Limpar"),
			)
		} else {
			sel := m.members[m.selectedMemberIndex()]
			lines = append(lines,
				fmt.Sprintf("  %s Passar trabalho para o %s (quebra e encaminha)", StyleKeyHint.Render("[p]"), StyleBrassBold.Render("PO")),
				fmt.Sprintf("  %s Conversar com %s", StyleKeyHint.Render("[s]"), StyleBrassBold.Render("ARCH SOLUTIONS")),
				fmt.Sprintf("  %s Conversar com %s", StyleKeyHint.Render("[a]"), StyleBrassBold.Render("ARCH (Squad)")),
				fmt.Sprintf("  %s Mandar tarefa para %s", StyleKeyHint.Render("[n]"), StyleBrassBold.Render(sel.Badge+" ("+sel.Name+")")),
				fmt.Sprintf("  %s Adicionar mais 1 Dev na squad", StyleKeyHint.Render("[+]")),
			)
		}
	}

	return lines
}

var mdLinkRe = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)

func cleanMarkdownLine(s string) string {
	s = mdLinkRe.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "`", "")
	return strings.TrimSpace(s)
}

func isMarkdownTableSep(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "|") {
		return false
	}
	stripped := strings.NewReplacer("|", "", "-", "", ":", "", " ", "").Replace(trimmed)
	return stripped == ""
}

func renderMarkdownLines(md string, width int) []string {
	if width < 20 {
		width = 20
	}
	var out []string
	rawLines := strings.Split(md, "\n")
	inTableHeader := true

	for _, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			inTableHeader = true
			continue
		}

		// Headings: #, ##, ###
		if strings.HasPrefix(trimmed, "#") {
			heading := cleanMarkdownLine(strings.TrimLeft(trimmed, "# "))
			if heading != "" {
				out = append(out, "", StyleBrassBold.Render(heading))
			}
			inTableHeader = true
			continue
		}

		// Markdown table separator (| :--- | :--- |)
		if isMarkdownTableSep(trimmed) {
			inTableHeader = false
			continue
		}

		// Markdown table row
		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			parts := strings.Split(strings.Trim(trimmed, "|"), "|")
			var cells []string
			for _, p := range parts {
				c := cleanMarkdownLine(p)
				if c != "" {
					cells = append(cells, c)
				}
			}
			if len(cells) == 0 {
				continue
			}
			joined := strings.Join(cells, " · ")
			if inTableHeader {
				out = append(out, "  "+StyleMuted.Render(joined))
			} else {
				for j, w := range wrapText(joined, width-6) {
					prefix := "  • "
					if j > 0 {
						prefix = "    "
					}
					out = append(out, prefix+StyleParchment.Render(w))
				}
			}
			continue
		}
		inTableHeader = true

		// Bullet list item
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			item := cleanMarkdownLine(trimmed[2:])
			for j, w := range wrapText(item, width-6) {
				prefix := "  • "
				if j > 0 {
					prefix = "    "
				}
				out = append(out, prefix+StyleParchment.Render(w))
			}
			continue
		}

		// Normal paragraph line
		clean := cleanMarkdownLine(trimmed)
		for _, w := range wrapText(clean, width-4) {
			out = append(out, "  "+StyleParchment.Render(w))
		}
	}
	return out
}

func wrapText(s string, maxW int) []string {
	if maxW < 16 {
		maxW = 16
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var out []string
	cur := words[0]
	for _, w := range words[1:] {
		if lipgloss.Width(cur+" "+w) <= maxW {
			cur += " " + w
		} else {
			out = append(out, cur)
			cur = w
		}
	}
	out = append(out, cur)
	return out
}

func (m WorkspaceModel) handleWsMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	leftTotalW := 42
	if m.width < 100 {
		leftTotalW = 34
	}
	onRight := msg.X >= leftTotalW

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if onRight {
			if m.rightScroll > 0 {
				m.rightScroll--
			}
		} else if m.leftScroll > 0 {
			m.leftScroll--
		}
	case tea.MouseButtonWheelDown:
		if onRight {
			m.rightScroll++
		} else {
			m.leftScroll++
		}
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		// Top bar row 1: Project Strip (< prev | active | next >)
		if msg.Y == 1 {
			if msg.X < m.width/2 {
				m.switchProject(-1)
			} else {
				m.switchProject(1)
			}
			return m, nil
		}
		// Top bar row 2: Squad Switcher Strip
		if msg.Y == 2 {
			cursorX := 13 // width of "SQUADS [/]  " + left card padding
			for i, sq := range m.squads {
				lbl := fmt.Sprintf(" %s (%d) ", shortSquadLabel(sq), m.squadCount(sq))
				w := lipgloss.Width(lbl)
				if msg.X >= cursorX && msg.X < cursorX+w {
					m.switchSquad(i)
					return m, nil
				}
				cursorX += w + 1
			}
			return m, nil
		}
		if onRight {
			m.focusRight = true
			// Row 5 inside the top of the right panel holds the menu tabs
			if msg.Y == 5 {
				relX := msg.X - leftTotalW - 2
				switch {
				case relX >= 0 && relX < 18:
					m.activeMenu = wsMenuTeam
					m.returnDetail = false
				case relX >= 18 && relX < 34:
					m.activeMenu = wsMenuReturns
					m.returnDetail = false
				case relX >= 34 && relX < 49:
					m.activeMenu = wsMenuTodo
					m.returnDetail = false
				case relX >= 49 && relX < 64:
					m.activeMenu = wsMenuMessages
					m.returnDetail = false
				case relX >= 64:
					m.activeMenu = wsMenuSend
					m.returnDetail = false
				}
				m.rightScroll = 0
			}
		} else {
			m.focusRight = false
			// Roster starts around Y=7, 3 rows per member
			if msg.Y >= 7 {
				vis := m.visibleMemberIndices()
				idx := (msg.Y - 7 + m.leftScroll) / 3
				if idx >= 0 && idx < len(vis) {
					m.memberCur = idx
				}
			}
		}
	}
	return m, nil
}

func (m WorkspaceModel) renderWsFooter() string {
	var hints []string
	switch {
	case m.inputMode:
		hints = []string{
			StyleKeyHint.Render("[Enter]") + " Enviar",
			StyleKeyHint.Render("[Ctrl+U]") + " Limpar",
			StyleKeyHint.Render("[Esc]") + " Cancelar",
		}
	case m.activeMenu == wsMenuReturns && m.returnDetail:
		hints = []string{
			StyleKeyHint.Render("[Esc/Enter]") + " Voltar",
			StyleKeyHint.Render("[↑/↓/Wheel]") + " Rolar",
			StyleKeyHint.Render("[1-5/Tab]") + " Menu",
			StyleKeyHint.Render("[q]") + " Sair",
		}
	case m.activeMenu == wsMenuReturns:
		hints = []string{
			StyleKeyHint.Render("[→]") + " Focar lista",
			StyleKeyHint.Render("[↑/↓]") + " Selecionar",
			StyleKeyHint.Render("[Enter]") + " Abrir entrega",
			StyleKeyHint.Render("[1-5/Tab]") + " Menu",
			StyleKeyHint.Render("[q]") + " Sair",
		}
	case m.activeMenu == wsMenuMessages:
		hints = []string{
			StyleKeyHint.Render("[i/Enter]") + " Escrever",
			StyleKeyHint.Render("[c]") + " DM/#geral",
			StyleKeyHint.Render("[↑/↓]") + " Trocar agent",
			StyleKeyHint.Render("[1-5/Tab]") + " Menu",
			StyleKeyHint.Render("[q]") + " Sair",
		}
	default:
		hints = []string{
			StyleKeyHint.Render("[1-5/Tab]") + " Menu",
			StyleKeyHint.Render("[ [/] ]") + " Squad",
			StyleKeyHint.Render("[</>/Ctrl+P]") + " Projeto",
			StyleKeyHint.Render("[←/→]") + " Painel",
			StyleKeyHint.Render("[↑/↓]") + " Navegar",
			StyleKeyHint.Render("[p]") + " PO",
			StyleKeyHint.Render("[a]") + " Arch",
			StyleKeyHint.Render("[+]") + " +Dev",
			StyleKeyHint.Render("[q]") + " Sair",
		}
	}
	return ansi.Truncate(" "+StyleMuted.Render(strings.Join(hints, " · ")), maxInt(40, m.width), "…")
}
