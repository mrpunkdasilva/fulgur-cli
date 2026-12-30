// Package checks implements automated Opala Consultoria policy gates
// (Ametista-only web UI compliance and secrets/env hygiene).
package checks

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Finding represents a single pass, warning, or failure check item.
type Finding struct {
	Level   string `json:"level"` // "ok", "warn", "fail"
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Report summarizes a policy check execution.
type Report struct {
	Target   string    `json:"target"`
	Failures int       `json:"failures"`
	Warnings int       `json:"warnings"`
	Findings []Finding `json:"findings"`
	Action   string    `json:"action,omitempty"`
}

var (
	forbiddenDeps = []string{
		"@mui/",
		"@chakra-ui/",
		`"antd"`,
		"@mantine/",
		"@headlessui/",
		"daisyui",
		"flowbite",
		"primereact",
		"bootstrap",
		"@radix-ui/",
		"shadcn",
	}
	forbiddenImportRe = regexp.MustCompile(`from ['"](@mui/|@chakra-ui/|antd|@mantine/|@headlessui/|@radix-ui/|primereact|react-bootstrap)`)
	rawDivRe          = regexp.MustCompile(`<div(\s|>|$)`)
	secretPatternRe   = regexp.MustCompile(`(-----BEGIN (RSA |EC |OPENSSH |PRIVATE )?PRIVATE KEY-----|AKIA[0-9A-Z]{16}|ghp_[A-Za-z0-9]{30,}|sk-[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,})`)
	ignoredDirs       = map[string]bool{
		"node_modules": true,
		".git":         true,
		".next":        true,
		"dist":         true,
		"coverage":     true,
	}
)

// CheckAmetista verifies strict @opalacorp/ametista compliance inside webDir.
func CheckAmetista(webDir string) (Report, error) {
	info, err := os.Stat(webDir)
	if err != nil || !info.IsDir() {
		return Report{}, fmt.Errorf("directory not found: %s", webDir)
	}

	rep := Report{Target: webDir}
	pkgPath := filepath.Join(webDir, "package.json")
	if data, err := os.ReadFile(pkgPath); err == nil {
		content := string(data)
		if !strings.Contains(content, `"@opalacorp/ametista"`) {
			rep.addWarn(fmt.Sprintf("@opalacorp/ametista is not listed in %s.", pkgPath), "")
		} else {
			rep.addOK("@opalacorp/ametista declared in package.json.")
		}
		for _, pkg := range forbiddenDeps {
			if strings.Contains(content, pkg) {
				rep.addFail(fmt.Sprintf("Forbidden competing UI dependency detected (%s) in %s.", pkg, pkgPath), "")
			}
		}
	} else {
		rep.addWarn(fmt.Sprintf("No package.json found yet in %s (scaffold stage).", webDir), "")
	}

	for _, rel := range []string{filepath.Join("src", "components", "ui"), filepath.Join("components", "ui")} {
		suspect := filepath.Join(webDir, rel)
		if s, err := os.Stat(suspect); err == nil && s.IsDir() {
			rep.addWarn(fmt.Sprintf("Custom UI folder detected: %s", suspect), "Verify it does not duplicate @opalacorp/ametista components.")
		}
	}

	if hasDir(filepath.Join(webDir, "src")) || hasDir(filepath.Join(webDir, "app")) {
		importHits, divHits, indexHits := scanWebSource(webDir)
		if len(importHits) > 0 {
			rep.addFail("Forbidden competing UI library imports detected.", strings.Join(importHits, "\n"))
		} else {
			rep.addOK("No forbidden UI library imports found in source files.")
		}
		if len(divHits) > 0 {
			rep.addWarn("Raw <div> elements found in pages/views/components (use @opalacorp/ametista primitives).", strings.Join(divHits, "\n"))
		} else {
			rep.addOK("Zero raw <div> elements in pages/views/components.")
		}
		if len(indexHits) > 0 {
			rep.addWarn("Stray index.tsx files found (use explicit <name>.component.tsx / .view.tsx / .hook.tsx).", strings.Join(indexHits, "\n"))
		} else {
			rep.addOK("No stray index.tsx files in components/, views/, or hooks/.")
		}
	}

	if rep.Failures > 0 {
		rep.Action = "STOP, remove competing UI deps/imports, and follow docs/Writerside/topics/scrum/ametista-governance.md."
	}
	return rep, nil
}

// CheckSecrets scans target for unexpected .env files and hardcoded token patterns.
func CheckSecrets(target string) (Report, error) {
	if _, err := os.Stat(target); err != nil {
		return Report{}, fmt.Errorf("path not found: %s", target)
	}

	rep := Report{Target: target}
	var envHits []string
	var secretHits []string

	err := filepath.WalkDir(target, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if ignoredDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.HasPrefix(name, ".env") && name != ".env.example" && name != ".env.sample" && name != ".env.template" {
			rel, _ := filepath.Rel(target, path)
			if strings.Count(filepath.ToSlash(rel), "/") < 4 {
				envHits = append(envHits, path)
			}
			return nil
		}

		if strings.HasPrefix(name, ".env") || name == "check-secrets.sh" || name == "checks.go" || name == "checks_test.go" {
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil || isBinary(data) {
			return nil
		}
		for i, line := range strings.Split(string(data), "\n") {
			if secretPatternRe.MatchString(line) {
				secretHits = append(secretHits, fmt.Sprintf("%s:%d", path, i+1))
			}
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}

	if len(envHits) > 0 {
		rep.addWarn("Local .env file(s) found — verify they are gitignored and never committed:", strings.Join(envHits, "\n"))
	} else {
		rep.addOK("No unexpected .env files found.")
	}

	if len(secretHits) > 0 {
		rep.addFail("Potential hardcoded secret/token patterns detected:", strings.Join(secretHits, "\n"))
		rep.Action = "STOP, rotate any exposed credential, and remove it from code/docs."
	} else {
		rep.addOK("No obvious hardcoded secret/token patterns found.")
	}

	return rep, nil
}

func scanWebSource(webDir string) (importHits, divHits, indexHits []string) {
	_ = filepath.WalkDir(webDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if ignoredDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}

		slashPath := filepath.ToSlash(path)
		if name == "index.tsx" && (strings.Contains(slashPath, "/components/") || strings.Contains(slashPath, "/views/") || strings.Contains(slashPath, "/hooks/")) {
			indexHits = append(indexHits, path)
		}

		ext := filepath.Ext(name)
		if ext != ".ts" && ext != ".tsx" && ext != ".js" && ext != ".jsx" {
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		isDuoUIFile := name == "page.tsx" || strings.HasSuffix(name, ".view.tsx") || strings.HasSuffix(name, ".component.tsx")
		for i, line := range strings.Split(string(data), "\n") {
			if forbiddenImportRe.MatchString(line) {
				importHits = append(importHits, fmt.Sprintf("%s:%d:%s", path, i+1, strings.TrimSpace(line)))
			}
			if isDuoUIFile && rawDivRe.MatchString(line) {
				divHits = append(divHits, fmt.Sprintf("%s:%d:%s", path, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	return importHits, divHits, indexHits
}

func (r *Report) addOK(msg string) {
	r.Findings = append(r.Findings, Finding{Level: "ok", Message: msg})
}

func (r *Report) addWarn(msg, details string) {
	r.Warnings++
	r.Findings = append(r.Findings, Finding{Level: "warn", Message: msg, Details: details})
}

func (r *Report) addFail(msg, details string) {
	r.Failures++
	r.Findings = append(r.Findings, Finding{Level: "fail", Message: msg, Details: details})
}

func hasDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isBinary(data []byte) bool {
	limit := len(data)
	if limit > 512 {
		limit = 512
	}
	for _, b := range data[:limit] {
		if b == 0 {
			return true
		}
	}
	return false
}
