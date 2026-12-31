package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// BootstrapSpecsOptions configures non-destructive spec backfilling from _template.
type BootstrapSpecsOptions struct {
	Root       string `json:"root"`
	ProjectDir string `json:"project"`
	DryRun     bool   `json:"dryRun,omitempty"`
}

// BootstrapSpecs copies any missing AGENTS.md or spec/** files from
// projects/_template into an existing project without overwriting existing files.
func BootstrapSpecs(opts BootstrapSpecsOptions) ([]string, error) {
	if opts.Root == "" {
		return nil, errors.New("opala-consultoria root is required")
	}
	if !isDir(opts.ProjectDir) {
		return nil, fmt.Errorf("project directory not found: %s", opts.ProjectDir)
	}

	templateDir := filepath.Join(opts.Root, "projects", "_template")
	if !isDir(templateDir) {
		return nil, fmt.Errorf("template directory not found: %s", templateDir)
	}

	slug := filepath.Base(opts.ProjectDir)
	today := time.Now().Format("2006-01-02")
	replacements := map[string]string{
		"<Project Name>":   slug,
		"<client-slug>":    slug,
		"YYYY-MM-DD":       today,
		"__WEB_STACK__":    "[to confirm]",
		"__MOBILE_STACK__": "[to confirm]",
		"__API_STACK__":    "[to confirm]",
		"__TICKET_BRL__":   "[to confirm]",
		"__PRIMARY_GOAL__": "[to confirm]",
	}

	var added []string

	copyMissing := func(relPath string) error {
		src := filepath.Join(templateDir, relPath)
		dst := filepath.Join(opts.ProjectDir, relPath)
		if _, err := os.Stat(dst); err == nil {
			return nil // never overwrite existing project specs!
		}
		added = append(added, dst)
		if opts.DryRun {
			return nil
		}
		raw, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		content := string(raw)
		if strings.HasSuffix(relPath, ".md") || relPath == "Makefile" {
			for oldVal, newVal := range replacements {
				content = strings.ReplaceAll(content, oldVal, newVal)
			}
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, []byte(content), 0o644)
	}

	for _, topFile := range []string{"AGENTS.md", "Makefile"} {
		if err := copyMissing(topFile); err != nil {
			return added, err
		}
	}

	templateSpec := filepath.Join(templateDir, "spec")
	err := filepath.WalkDir(templateSpec, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(templateDir, path)
		if err != nil {
			return err
		}
		return copyMissing(rel)
	})
	return added, err
}
