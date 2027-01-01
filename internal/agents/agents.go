// Package agents integrates Fulgur with the local Antigravity ConversationService
// API and provides a local test-mode fallback when run outside an Antigravity shell.
package agents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Role defines a specialized agent role backed by .agents/skills/<ID>/SKILL.md.
type Role struct {
	ID        string
	Name      string
	Area      string
	Short     string
	Squad     string
	LeadAgent string
}

// Squad defines one of Opala Consultoria's named squads (games/movies/cartoons)
// led by a fantasy/sci-fi book character agent.
type Squad struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Origin     string   `json:"origin"`
	LeadAgent  string   `json:"leadAgent"`
	BookOrigin string   `json:"bookOrigin"`
	RoleFocus  string   `json:"roleFocus"`
	Label      string   `json:"label"`
	Skills     []string `json:"skills"`
}

// DefaultSquads returns the 5 canonical named squads and their fantasy/sci-fi lead agents.
func DefaultSquads() []Squad {
	return []Squad{
		{
			ID:         "squad-mass-effect",
			Name:       "Squad Mass Effect",
			Origin:     "Mass Effect (jogo)",
			LeadAgent:  "Elend Venture",
			BookOrigin: "Mistborn (Brandon Sanderson)",
			RoleFocus:  "Produto, Backlog, Arquitetura/ADRs, UX & Copy",
			Label:      "squad:1-produto-arq",
			Skills:     []string{"product-owner", "architect", "scrum-master", "product-design", "marketing-copy"},
		},
		{
			ID:         "squad-zelda",
			Name:       "Squad Zelda",
			Origin:     "The Legend of Zelda (jogo)",
			LeadAgent:  "Kvothe",
			BookOrigin: "O Nome do Vento (Patrick Rothfuss)",
			RoleFocus:  "Web (web/), Link-in-Bio, Landing Pages & SEO (Ametista-only)",
			Label:      "squad:2-linkbio-landing",
			Skills:     []string{"frontend-dev", "seo-analytics"},
		},
		{
			ID:         "squad-matrix",
			Name:       "Squad Matrix",
			Origin:     "Matrix (filme)",
			LeadAgent:  "Paul Atreides",
			BookOrigin: "Duna (Frank Herbert)",
			RoleFocus:  "Sistema Completo (api/), Banco de Dados & Painel /admin",
			Label:      "squad:3-sistema-completo",
			Skills:     []string{"backend-dev", "data-dba", "frontend-dev"},
		},
		{
			ID:         "squad-ghost-in-the-shell",
			Name:       "Squad Ghost in the Shell",
			Origin:     "Ghost in the Shell (anime/filme)",
			LeadAgent:  "Yennefer de Vengerberg",
			BookOrigin: "The Witcher (Andrzej Sapkowski)",
			RoleFocus:  "QA, Vitest, axe-core, Playwright E2E, LGPD & CI/CD",
			Label:      "squad:4-qa-sec-infra",
			Skills:     []string{"qa-engineer", "cybersec-engineer", "devops-sre"},
		},
		{
			ID:         "squad-avatar",
			Name:       "Squad Avatar",
			Origin:     "Avatar: A Lenda de Aang (desenho)",
			LeadAgent:  "Bilbo Bolseiro",
			BookOrigin: "O Hobbit (J.R.R. Tolkien)",
			RoleFocus:  "Documentação Técnica, Runbooks, Guias do Cliente & DevRel",
			Label:      "squad:5-documentacao",
			Skills:     []string{"tech-writer-devrel", "docs-as-code", "devrel-copy"},
		},
	}
}

// DefaultRoster returns the core team roles ordered for PO -> Architect -> Devs handoff.
func DefaultRoster() []Role {
	return []Role{
		{ID: "product-owner", Name: "Product Owner", Area: "Backlog, MVP & Routing", Short: "PO", Squad: "Squad Mass Effect", LeadAgent: "Elend Venture"},
		{ID: "architect", Name: "Architect", Area: "Architecture, ADRs & Contracts", Short: "ARCH", Squad: "Squad Mass Effect", LeadAgent: "Vin Venture"},
		{ID: "frontend-dev", Name: "Frontend Dev", Area: "Web / UI (@opalacorp/ametista)", Short: "FE", Squad: "Squad Zelda", LeadAgent: "Kvothe"},
		{ID: "backend-dev", Name: "Backend Dev", Area: "APIs, Services & Business Logic", Short: "BE", Squad: "Squad Matrix", LeadAgent: "Paul Atreides"},
		{ID: "mobile-dev", Name: "Mobile Dev", Area: "Expo / React Native / Flutter", Short: "MOB", Squad: "Squad Zelda", LeadAgent: "Kaladin Stormblessed"},
		{ID: "qa-engineer", Name: "QA Engineer", Area: "Tests, A11y & Release Gate", Short: "QA", Squad: "Squad Ghost in the Shell", LeadAgent: "Yennefer de Vengerberg"},
		{ID: "cybersec-engineer", Name: "Cybersec Engineer", Area: "AppSec, Secrets & LGPD", Short: "SEC", Squad: "Squad Ghost in the Shell", LeadAgent: "Ciri"},
		{ID: "data-dba", Name: "Data / DBA", Area: "Schemas, Indexes & Migrations", Short: "DBA", Squad: "Squad Matrix", LeadAgent: "Leto Atreides II"},
		{ID: "devops-sre", Name: "DevOps / SRE", Area: "CI/CD, Docker & Deploy", Short: "OPS", Squad: "Squad Ghost in the Shell", LeadAgent: "Ged"},
		{ID: "product-design", Name: "Product Design", Area: "Flows, States & UX Specs", Short: "UX", Squad: "Squad Mass Effect", LeadAgent: "Jasnah Kholin"},
		{ID: "scrum-master", Name: "Scrum Master", Area: "Sprints, DoR/DoD & Blockers", Short: "SM", Squad: "Squad Mass Effect", LeadAgent: "Sazed"},
		{ID: "seo-analytics", Name: "SEO & Analytics", Area: "Core Web Vitals & Funnel", Short: "SEO", Squad: "Squad Zelda", LeadAgent: "Chani"},
		{ID: "marketing-copy", Name: "Marketing Copy", Area: "Voice, CTAs & Microcopy", Short: "COPY", Squad: "Squad Mass Effect", LeadAgent: "Darrow O'Lykos"},
		{ID: "tech-writer-devrel", Name: "Tech Writer", Area: "READMEs, Docs & Case Studies", Short: "DOCS", Squad: "Squad Avatar", LeadAgent: "Bilbo Bolseiro"},
		{ID: "sales-proposals", Name: "Sales Proposals", Area: "MVP Scope & Pricing", Short: "SALES", Squad: "Squad Mass Effect", LeadAgent: "Hari Seldon"},
		{ID: "manager", Name: "Manager", Area: "Status, Timeline & Risks", Short: "MGR", Squad: "Squad Mass Effect", LeadAgent: "Aragorn"},
	}
}

// FindRole returns the matching Role by ID or a synthesized role if unknown.
func FindRole(id string) Role {
	for _, r := range DefaultRoster() {
		if r.ID == id {
			return r
		}
	}
	return Role{ID: id, Name: id, Area: "Custom skill", Short: strings.ToUpper(id)}
}

// Conversation represents either a real Antigravity ConversationService record
// or a local test-mode task entry.
type Conversation struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Role        string   `json:"role"`
	Project     string   `json:"project"`
	Model       string   `json:"model"`
	Summary     string   `json:"summary"`
	Prompt      string   `json:"prompt,omitempty"`
	RunState    string   `json:"runState"` // RUN_STATE_RUNNING | RUN_STATE_IDLE | RUN_STATE_DONE
	Tags        []string `json:"tags,omitempty"`
	UpdateTime  string   `json:"updateTime"`
	LocalOnly   bool     `json:"localOnly,omitempty"`
	RoutedTo    []string `json:"routedTo,omitempty"`
	ProgressPct int      `json:"progressPct,omitempty"`
}

// FeedEvent records an action shown in the Agent Deck activity stream.
type FeedEvent struct {
	Time string `json:"time"`
	Kind string `json:"kind"` // po | arch | dev | done | info | err
	Text string `json:"text"`
}

// CreateRequest holds inputs to dispatch a task to an agent role.
type CreateRequest struct {
	Role    string
	Project string
	Model   string
	Task    string
	Title   string
}

// Client talks to the local Antigravity language server when env vars exist.
type Client struct {
	Address   string
	CSRFToken string
	ProjectID string
	HTTP      *http.Client
}

// NewClientFromEnv constructs a Client from standard Antigravity shell variables.
func NewClientFromEnv() *Client {
	return &Client{
		Address:   strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS")),
		CSRFToken: strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN")),
		ProjectID: strings.TrimSpace(os.Getenv("ANTIGRAVITY_PROJECT_ID")),
		HTTP:      &http.Client{Timeout: 8 * time.Second},
	}
}

// Available reports whether the live Antigravity ConversationService endpoint is configured.
func (c *Client) Available() bool {
	return c != nil && c.Address != "" && c.CSRFToken != ""
}

func (c *Client) post(method string, reqBody any, respOut any) error {
	if !c.Available() {
		return fmt.Errorf("ANTIGRAVITY_LS_ADDRESS / ANTIGRAVITY_CSRF_TOKEN not set in this shell")
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://%s/product.v1.ConversationService/%s", c.Address, method)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", c.CSRFToken)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("ConversationService/%s returned HTTP %d: %s", method, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if respOut != nil && len(body) > 0 {
		if err := json.Unmarshal(body, respOut); err != nil {
			return err
		}
	}
	return nil
}

type apiConversation struct {
	ID       string `json:"id"`
	Metadata struct {
		Tags []string `json:"tags"`
	} `json:"metadata"`
	Annotations struct {
		Title string   `json:"title"`
		Tags  []string `json:"tags"`
	} `json:"annotations"`
	State struct {
		Summary    string `json:"summary"`
		RunState   string `json:"runState"`
		UpdateTime string `json:"updateTime"`
	} `json:"state"`
}

func mapAPIConversation(ac apiConversation) Conversation {
	tags := append([]string{}, ac.Metadata.Tags...)
	tags = append(tags, ac.Annotations.Tags...)
	role := ""
	project := ""
	for _, t := range tags {
		if strings.HasPrefix(t, "role:") && role == "" {
			role = strings.TrimPrefix(t, "role:")
		}
		if strings.HasPrefix(t, "project:") && project == "" {
			project = strings.TrimPrefix(t, "project:")
		}
	}
	title := ac.Annotations.Title
	if title == "" {
		title = ac.State.Summary
	}
	if title == "" {
		title = ac.ID
	}
	return Conversation{
		ID:         ac.ID,
		Title:      title,
		Role:       role,
		Project:    project,
		Summary:    ac.State.Summary,
		RunState:   ac.State.RunState,
		Tags:       tags,
		UpdateTime: ac.State.UpdateTime,
	}
}

// ListConversations returns active Antigravity conversations.
func (c *Client) ListConversations(pageSize int) ([]Conversation, error) {
	if pageSize <= 0 {
		pageSize = 30
	}
	payload := map[string]any{
		"pageSize":        pageSize,
		"includeArchived": false,
	}
	if c.ProjectID != "" {
		payload["projectId"] = c.ProjectID
	}
	var out struct {
		Conversations []apiConversation `json:"conversations"`
	}
	if err := c.post("ListConversations", payload, &out); err != nil {
		return nil, err
	}
	res := make([]Conversation, 0, len(out.Conversations))
	for _, ac := range out.Conversations {
		res = append(res, mapAPIConversation(ac))
	}
	return res, nil
}

// BuildPrompt creates a role-aware prompt pointing the agent to its workspace skill.
func BuildPrompt(roleID, project, task string) string {
	projCtx := "the workspace root"
	if project != "" {
		projCtx = fmt.Sprintf("projects/%s/", project)
	}
	switch roleID {
	case "product-owner":
		return fmt.Sprintf(
			"Load skill .agents/skills/product-owner/SKILL.md and work inside %s. "+
				"Act as Product Owner: break down this request into scoped tasks, define acceptance criteria, "+
				"and route/delegate execution to the right specialists (architect, frontend-dev, backend-dev, mobile-dev, qa-engineer). "+
				"Request: %s",
			projCtx, task,
		)
	case "architect":
		return fmt.Sprintf(
			"Load skill .agents/skills/architect/SKILL.md and work inside %s. "+
				"Act as Software Architect: analyze constraints, architecture, contracts, and trade-offs, and respond clearly. "+
				"Question/Task: %s",
			projCtx, task,
		)
	default:
		return fmt.Sprintf(
			"Load skill .agents/skills/%s/SKILL.md and work inside %s. "+
				"Execute the following task directly and verify your changes: %s",
			roleID, projCtx, task,
		)
	}
}

// CreateConversation dispatches a new Antigravity conversation with an initial prompt.
func (c *Client) CreateConversation(req CreateRequest) (Conversation, error) {
	if req.Model == "" {
		req.Model = "flash"
	}
	if req.Role == "" {
		req.Role = "product-owner"
	}
	title := req.Title
	if title == "" {
		r := FindRole(req.Role)
		if req.Project != "" {
			title = fmt.Sprintf("[%s] %s", r.Short, req.Project)
		} else {
			title = fmt.Sprintf("[%s] %s", r.Short, truncateText(req.Task, 40))
		}
	}
	tags := []string{"fulgur", "role:" + req.Role}
	if req.Project != "" {
		tags = append(tags, "project:"+req.Project)
	}
	prompt := BuildPrompt(req.Role, req.Project, req.Task)
	payload := map[string]any{
		"title":  title,
		"model":  req.Model,
		"tags":   tags,
		"prompt": []map[string]string{{"text": prompt}},
	}
	if c.ProjectID != "" {
		payload["projectId"] = c.ProjectID
	}
	var out struct {
		Conversation apiConversation `json:"conversation"`
	}
	if err := c.post("CreateConversation", payload, &out); err != nil {
		return Conversation{}, err
	}
	conv := mapAPIConversation(out.Conversation)
	conv.Model = req.Model
	conv.Prompt = req.Task
	return conv, nil
}

// ArchiveConversation archives a conversation without deleting its history.
func (c *Client) ArchiveConversation(id string) error {
	payload := map[string]any{
		"conversationId": id,
		"annotations":    map[string]any{"archived": true},
	}
	return c.post("UpdateConversation", payload, nil)
}

// LocalState persists local test-mode dispatches when run outside an Antigravity shell.
type LocalState struct {
	Conversations []Conversation `json:"conversations"`
	Feed          []FeedEvent    `json:"feed"`
}

func statePath(root string) string {
	if root == "" {
		return ".fulgur-agents.json"
	}
	return filepath.Join(root, ".fulgur-agents.json")
}

// LoadLocalState reads the optional local board state file.
func LoadLocalState(root string) LocalState {
	raw, err := os.ReadFile(statePath(root))
	if err != nil {
		return LocalState{}
	}
	var st LocalState
	if err := json.Unmarshal(raw, &st); err != nil {
		return LocalState{}
	}
	return st
}

// SaveLocalState writes the local board state file.
func SaveLocalState(root string, st LocalState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(root), raw, 0o600)
}

// SuggestRoutes heuristically suggests which specialist roles a PO would route a task to.
func SuggestRoutes(task string) []string {
	low := strings.ToLower(task)
	var out []string
	add := func(role string) {
		for _, cur := range out {
			if cur == role {
				return
			}
		}
		out = append(out, role)
	}
	if strings.Contains(low, "arquitet") || strings.Contains(low, "adr") || strings.Contains(low, "design") || strings.Contains(low, "contract") {
		add("architect")
	}
	if strings.Contains(low, "api") || strings.Contains(low, "back") || strings.Contains(low, "mongo") || strings.Contains(low, "db") || strings.Contains(low, "auth") {
		add("backend-dev")
	}
	if strings.Contains(low, "ui") || strings.Contains(low, "front") || strings.Contains(low, "page") || strings.Contains(low, "tela") || strings.Contains(low, "readme") {
		add("frontend-dev")
	}
	if strings.Contains(low, "mobile") || strings.Contains(low, "app") || strings.Contains(low, "expo") || strings.Contains(low, "flutter") {
		add("mobile-dev")
	}
	if strings.Contains(low, "test") || strings.Contains(low, "qa") || strings.Contains(low, "bug") || strings.Contains(low, "a11y") {
		add("qa-engineer")
	}
	if len(out) == 0 {
		out = []string{"architect", "frontend-dev", "qa-engineer"}
	}
	return out
}

func truncateText(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max-1]) + "…"
}
