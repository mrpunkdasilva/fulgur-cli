// Package status reports Sprint task progress, backlog story counts,
// and Ametista/client blockers across Opala Consultoria projects.
package status

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ProjectStatus summarizes a single project's active fronts and Sprint progress.
type ProjectStatus struct {
	Name         string `json:"name"`
	HasWeb       bool   `json:"hasWeb"`
	HasMobile    bool   `json:"hasMobile"`
	HasAPI       bool   `json:"hasApi"`
	Stories      int    `json:"stories"`
	Blocked      int    `json:"blocked"`
	LatestSprint string `json:"latestSprint"`
	DoneTasks    int    `json:"doneTasks"`
	TotalTasks   int    `json:"totalTasks"`
}

var (
	storyRe   = regexp.MustCompile(`^### US-[0-9]+`)
	blockedRe = regexp.MustCompile(`(?i)^\s*- \*\*Status\*\*:\s*(Blocked|Needs Ametista)|BLOCKED:\s*Ametista`)
	openRe    = regexp.MustCompile(`^\s*- \[ \]`)
	doneRe    = regexp.MustCompile(`^\s*- \[[xX]\]`)
)

// Collect inspects all projects (when target is "" or "all") or a single
// project directory / slug under <root>/projects/.
func Collect(root, target string) ([]ProjectStatus, error) {
	projectsDir := filepath.Join(root, "projects")

	if target == "" || target == "all" {
		entries, err := os.ReadDir(projectsDir)
		if err != nil {
			return nil, err
		}
		var out []ProjectStatus
		for _, e := range entries {
			if !e.IsDir() || e.Name() == "_template" || e.Name() == "fulgur" {
				continue
			}
			out = append(out, inspectProject(filepath.Join(projectsDir, e.Name())))
		}
		return out, nil
	}

	if info, err := os.Stat(target); err == nil && info.IsDir() {
		return []ProjectStatus{inspectProject(target)}, nil
	}
	candidate := filepath.Join(projectsDir, target)
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return []ProjectStatus{inspectProject(candidate)}, nil
	}
	return nil, fmt.Errorf("project not found: %s", target)
}

func inspectProject(dir string) ProjectStatus {
	st := ProjectStatus{
		Name:         filepath.Base(dir),
		HasWeb:       dirExists(filepath.Join(dir, "web")),
		HasMobile:    dirExists(filepath.Join(dir, "mobile")),
		HasAPI:       dirExists(filepath.Join(dir, "api")),
		LatestSprint: "none",
	}

	if data, err := os.ReadFile(filepath.Join(dir, "spec", "scrum", "backlog.md")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if storyRe.MatchString(line) {
				st.Stories++
			}
			if blockedRe.MatchString(line) {
				st.Blocked++
			}
		}
	}

	sprintsDir := filepath.Join(dir, "spec", "scrum", "sprints")
	if matches, err := filepath.Glob(filepath.Join(sprintsDir, "sprint-*.md")); err == nil && len(matches) > 0 {
		sort.Strings(matches)
		latest := matches[len(matches)-1]
		st.LatestSprint = filepath.Base(latest)
		if data, err := os.ReadFile(latest); err == nil {
			openCount := 0
			for _, line := range strings.Split(string(data), "\n") {
				if openRe.MatchString(line) {
					openCount++
				} else if doneRe.MatchString(line) {
					st.DoneTasks++
				}
			}
			st.TotalTasks = st.DoneTasks + openCount
		}
	}

	return st
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
