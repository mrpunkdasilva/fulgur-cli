// Package inspector analyzes project stacks, manifests, Git health,
// Ametista core exports, spec completeness, and Sprint task checklists.
package inspector

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ProjectDossier holds deep live telemetry for a single project under projects/.
type ProjectDossier struct {
	Name            string   `json:"name"`
	Path            string   `json:"path"`
	IsCoreAmetista  bool     `json:"isCoreAmetista"`
	WebDir          string   `json:"webDir,omitempty"`
	HasWeb          bool     `json:"hasWeb"`
	HasMobile       bool     `json:"hasMobile"`
	HasAPI          bool     `json:"hasApi"`
	HasSpec         bool     `json:"hasSpec"`
	HasWriterside   bool     `json:"hasWriterside"`
	DetectedStack   []string `json:"detectedStack"`
	AmetistaVersion string   `json:"ametistaVersion,omitempty"`
	GitInitialized  bool     `json:"gitInitialized"`
	GitBranch       string   `json:"gitBranch,omitempty"`
	GitDirtyFiles   int      `json:"gitDirtyFiles"`
	GitLastCommit   string   `json:"gitLastCommit,omitempty"`
	SpecsPresent    []string `json:"specsPresent"`
	SpecsMissing    []string `json:"specsMissing"`
	ToConfirmCount  int      `json:"toConfirmCount"`
	ADRs            []string `json:"adrs"`
}

// SprintTask represents a single markdown checkbox item inside a sprint-XX.md file.
type SprintTask struct {
	LineIndex int    `json:"lineIndex"`
	Section   string `json:"section"`
	Text      string `json:"text"`
	Done      bool   `json:"done"`
}

// BacklogStory represents a parsed US-XX entry from spec/scrum/backlog.md.
type BacklogStory struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

var (
	checkboxRe    = regexp.MustCompile(`^(\s*-\s*\[)([ xX])(\]\s*)(.+)$`)
	headingRe     = regexp.MustCompile(`^#{2,3}\s+(.+)$`)
	storyHeaderRe = regexp.MustCompile(`^###\s+(US-[0-9]+)\s*[—\-:]?\s*(.*)$`)
	statusLineRe  = regexp.MustCompile(`(?i)^\s*-\s*\*\*Status\*\*:\s*(.+)$`)
	prioLineRe    = regexp.MustCompile(`(?i)^\s*-\s*\*\*Priority\*\*:\s*(.+)$`)
)

// InspectProject builds a complete ProjectDossier for dir.
func InspectProject(dir string) ProjectDossier {
	name := filepath.Base(dir)
	d := ProjectDossier{
		Name:           name,
		Path:           dir,
		IsCoreAmetista: name == "ametista",
		HasMobile:      isDir(filepath.Join(dir, "mobile")),
		HasAPI:         isDir(filepath.Join(dir, "api")),
		HasSpec:        isDir(filepath.Join(dir, "spec")) || isDir(filepath.Join(dir, "specs")),
		HasWriterside:  isFile(filepath.Join(dir, "spec", "docs", "Writerside", "ds.tree")),
	}

	// Smart web root resolution: web/ -> mvp/ -> root package.json (for standalone web repos).
	switch {
	case isDir(filepath.Join(dir, "web")):
		d.HasWeb = true
		d.WebDir = filepath.Join(dir, "web")
	case isDir(filepath.Join(dir, "mvp")) && isFile(filepath.Join(dir, "mvp", "package.json")):
		d.HasWeb = true
		d.WebDir = filepath.Join(dir, "mvp")
	case !d.IsCoreAmetista && isFile(filepath.Join(dir, "package.json")):
		d.HasWeb = true
		d.WebDir = dir
	}

	d.detectManifestStacks()
	d.inspectSpecs()
	d.inspectGit()
	return d
}

func (d *ProjectDossier) detectManifestStacks() {
	seen := map[string]bool{}
	add := func(label string) {
		if !seen[label] {
			seen[label] = true
			d.DetectedStack = append(d.DetectedStack, label)
		}
	}

	if d.IsCoreAmetista {
		add("Design System (@opalacorp/ametista)")
	}

	pkgCandidates := []string{
		filepath.Join(d.Path, "web", "package.json"),
		filepath.Join(d.Path, "mvp", "package.json"),
		filepath.Join(d.Path, "package.json"),
		filepath.Join(d.Path, "api", "package.json"),
		filepath.Join(d.Path, "mobile", "package.json"),
	}

	for _, p := range pkgCandidates {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var pkg struct {
			Version         string            `json:"version"`
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		if json.Unmarshal(raw, &pkg) != nil {
			continue
		}
		if d.IsCoreAmetista && p == filepath.Join(d.Path, "package.json") && pkg.Version != "" {
			d.AmetistaVersion = pkg.Version
		}
		allDeps := map[string]string{}
		for k, v := range pkg.Dependencies {
			allDeps[k] = v
		}
		for k, v := range pkg.DevDependencies {
			allDeps[k] = v
		}
		if v, ok := allDeps["@opalacorp/ametista"]; ok {
			d.AmetistaVersion = v
			add("Ametista " + v)
		}
		if _, ok := allDeps["next"]; ok {
			add("Next.js")
		}
		if _, ok := allDeps["astro"]; ok {
			add("Astro")
		}
		if _, ok := allDeps["vite"]; ok {
			add("Vite")
		}
		if _, ok := allDeps["@nestjs/core"]; ok {
			add("NestJS")
		}
		if _, ok := allDeps["fastify"]; ok {
			add("Fastify")
		}
		if _, ok := allDeps["express"]; ok {
			add("Express")
		}
		if _, ok := allDeps["expo"]; ok {
			add("Expo / RN")
		}
		if _, ok := allDeps["prisma"]; ok {
			add("Prisma")
		} else if _, ok := allDeps["@prisma/client"]; ok {
			add("Prisma")
		}
		if _, ok := allDeps["drizzle-orm"]; ok {
			add("Drizzle")
		}
		if _, ok := allDeps["mongoose"]; ok {
			add("MongoDB")
		}
		if _, ok := allDeps["vitest"]; ok {
			add("Vitest")
		}
		if _, ok := allDeps["@playwright/test"]; ok {
			add("Playwright")
		}
	}

	if isFile(filepath.Join(d.Path, "mobile", "pubspec.yaml")) {
		add("Flutter")
	}
	if isFile(filepath.Join(d.Path, "go.mod")) {
		add("Go")
	}
	if len(d.DetectedStack) == 0 {
		d.DetectedStack = []string{"Unconfigured / Scaffold"}
	}
}

func (d *ProjectDossier) inspectSpecs() {
	expected := []struct {
		label string
		rel   string
	}{
		{"AGENTS.md", "AGENTS.md"},
		{"Backlog", "spec/scrum/backlog.md"},
		{"API Contract", "spec/architecture/api-contract.md"},
		{"Revenue & Offers", "spec/business/revenue-and-offers.md"},
		{"Release Checklist", "spec/qa/release-checklist.md"},
		{"Writerside Docs", "spec/docs/Writerside/ds.tree"},
	}
	for _, item := range expected {
		if isFile(filepath.Join(d.Path, item.rel)) {
			d.SpecsPresent = append(d.SpecsPresent, item.label)
		} else {
			d.SpecsMissing = append(d.SpecsMissing, item.label)
		}
	}

	specDir := filepath.Join(d.Path, "spec")
	if isDir(specDir) {
		_ = filepath.WalkDir(specDir, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				return nil
			}
			if strings.HasPrefix(entry.Name(), "adr-") {
				d.ADRs = append(d.ADRs, entry.Name())
			}
			if data, rErr := os.ReadFile(path); rErr == nil {
				lower := strings.ToLower(string(data))
				d.ToConfirmCount += strings.Count(lower, "[to confirm]") + strings.Count(lower, "[a confirmar]")
			}
			return nil
		})
		sort.Strings(d.ADRs)
	}
}

func (d *ProjectDossier) inspectGit() {
	if !isDir(filepath.Join(d.Path, ".git")) {
		return
	}
	d.GitInitialized = true
	if out, err := exec.Command("git", "-C", d.Path, "rev-parse", "--abbrev-ref", "HEAD").Output(); err == nil {
		d.GitBranch = strings.TrimSpace(string(out))
	}
	if out, err := exec.Command("git", "-C", d.Path, "status", "--porcelain").Output(); err == nil {
		trimmed := strings.TrimSpace(string(out))
		if trimmed != "" {
			d.GitDirtyFiles = len(strings.Split(trimmed, "\n"))
		}
	}
	if out, err := exec.Command("git", "-C", d.Path, "log", "-1", "--pretty=%h %s (%cr)").Output(); err == nil {
		d.GitLastCommit = strings.TrimSpace(string(out))
	}
}

// InspectAmetistaCore summarizes the @opalacorp/ametista design system source directory.
func InspectAmetistaCore(ametistaDir string) (map[string]int, error) {
	srcDir := filepath.Join(ametistaDir, "src")
	if !isDir(srcDir) {
		return nil, fmt.Errorf("ametista src/ directory not found at %s", srcDir)
	}
	counts := map[string]int{
		"components": 0,
		"primitives": 0,
		"sections":   0,
		"domains":    0,
		"providers":  0,
	}
	for bucket := range counts {
		bDir := filepath.Join(srcDir, bucket)
		if !isDir(bDir) {
			continue
		}
		_ = filepath.WalkDir(bDir, func(path string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && (strings.HasSuffix(entry.Name(), ".tsx") || strings.HasSuffix(entry.Name(), ".ts")) && !strings.Contains(entry.Name(), ".test.") && !strings.Contains(entry.Name(), ".stories.") {
				counts[bucket]++
			}
			return nil
		})
	}
	return counts, nil
}

// LoadLatestSprintTasks reads the latest sprint-XX.md in projectDir and returns its path and checklist tasks.
func LoadLatestSprintTasks(projectDir string) (string, []SprintTask, error) {
	sprintsDir := filepath.Join(projectDir, "spec", "scrum", "sprints")
	matches, err := filepath.Glob(filepath.Join(sprintsDir, "sprint-*.md"))
	if err != nil || len(matches) == 0 {
		return "", nil, nil
	}
	sort.Strings(matches)
	latest := matches[len(matches)-1]
	raw, err := os.ReadFile(latest)
	if err != nil {
		return latest, nil, err
	}

	var tasks []SprintTask
	section := "General"
	for idx, line := range strings.Split(string(raw), "\n") {
		if hm := headingRe.FindStringSubmatch(strings.TrimSpace(line)); len(hm) == 2 {
			section = hm[1]
			continue
		}
		if cm := checkboxRe.FindStringSubmatch(line); len(cm) == 5 {
			done := cm[2] == "x" || cm[2] == "X"
			tasks = append(tasks, SprintTask{
				LineIndex: idx,
				Section:   section,
				Text:      strings.TrimSpace(cm[4]),
				Done:      done,
			})
		}
	}
	return latest, tasks, nil
}

// ToggleSprintTask flips a markdown checkbox at lineIndex inside sprintFile.
func ToggleSprintTask(sprintFile string, lineIndex int) error {
	raw, err := os.ReadFile(sprintFile)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	if lineIndex < 0 || lineIndex >= len(lines) {
		return fmt.Errorf("line index %d out of range", lineIndex)
	}
	cm := checkboxRe.FindStringSubmatch(lines[lineIndex])
	if len(cm) != 5 {
		return fmt.Errorf("line %d is not a task checkbox", lineIndex)
	}
	mark := "x"
	if cm[2] == "x" || cm[2] == "X" {
		mark = " "
	}
	lines[lineIndex] = cm[1] + mark + cm[3] + cm[4]
	return os.WriteFile(sprintFile, []byte(strings.Join(lines, "\n")), 0o644)
}

// LoadBacklogStories parses US-XX headings from spec/scrum/backlog.md.
func LoadBacklogStories(projectDir string) []BacklogStory {
	raw, err := os.ReadFile(filepath.Join(projectDir, "spec", "scrum", "backlog.md"))
	if err != nil {
		return nil
	}
	var stories []BacklogStory
	var cur *BacklogStory
	for _, line := range strings.Split(string(raw), "\n") {
		if m := storyHeaderRe.FindStringSubmatch(strings.TrimSpace(line)); len(m) == 3 {
			if cur != nil {
				stories = append(stories, *cur)
			}
			title := strings.TrimSpace(m[2])
			if title == "" {
				title = "(untitled story)"
			}
			cur = &BacklogStory{ID: m[1], Title: title, Status: "Draft", Priority: "P1"}
			continue
		}
		if cur != nil {
			if sm := statusLineRe.FindStringSubmatch(line); len(sm) == 2 {
				cur.Status = strings.TrimSpace(sm[1])
			} else if pm := prioLineRe.FindStringSubmatch(line); len(pm) == 2 {
				cur.Priority = strings.TrimSpace(pm[1])
			}
		}
	}
	if cur != nil {
		stories = append(stories, *cur)
	}
	return stories
}

// AppendBacklogStory appends a new numbered US-XX story stub into spec/scrum/backlog.md.
func AppendBacklogStory(projectDir, title, priority string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", fmt.Errorf("story title is required")
	}
	if priority == "" {
		priority = "P1"
	}
	backlogPath := filepath.Join(projectDir, "spec", "scrum", "backlog.md")
	if err := os.MkdirAll(filepath.Dir(backlogPath), 0o755); err != nil {
		return "", err
	}
	existing := LoadBacklogStories(projectDir)
	nextID := fmt.Sprintf("US-%02d", len(existing)+1)

	var content string
	if raw, err := os.ReadFile(backlogPath); err == nil {
		content = strings.TrimRight(string(raw), "\n") + "\n\n"
	} else {
		content = "# Product Backlog\n\n"
	}

	entry := fmt.Sprintf(`### %s — %s
- **Status**: Draft
- **Priority**: %s
- **Tier**: MVP-Cash
- **Acceptance Criteria**:
  - Given [initial context], when [user action], then [measurable outcome].
`, nextID, strings.TrimSpace(title), strings.ToUpper(strings.TrimSpace(priority)))

	if err := os.WriteFile(backlogPath, []byte(content+entry), 0o644); err != nil {
		return "", err
	}
	return nextID, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
