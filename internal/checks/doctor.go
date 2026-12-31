package checks

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mrpunkdasilva/fulgur-cli/internal/inspector"
)

// FleetRow summarizes multi-gate health for a single project across the fleet.
type FleetRow struct {
	Name          string `json:"name"`
	Stack         string `json:"stack"`
	AmetistaState string `json:"ametistaState"` // "PASS", "WARN", "FAIL", "CORE", "N/A"
	SecretsState  string `json:"secretsState"`  // "PASS", "WARN", "FAIL"
	SpecsState    string `json:"specsState"`    // "PASS", "WARN", "FAIL"
	GitState      string `json:"gitState"`      // "CLEAN", "DIRTY", "NO-GIT"
	TotalFailures int    `json:"totalFailures"`
	TotalWarnings int    `json:"totalWarnings"`
}

// CheckProjectAmetistaSmart runs Ametista compliance with smart web-root detection
// and special handling for the core @opalacorp/ametista library itself.
func CheckProjectAmetistaSmart(projectOrWebDir string) (Report, error) {
	info, err := os.Stat(projectOrWebDir)
	if err != nil || !info.IsDir() {
		return Report{}, fmt.Errorf("directory not found: %s", projectOrWebDir)
	}

	// If caller pointed directly at a web/ folder or a folder with src/ + package.json (not ametista root)
	base := filepath.Base(projectOrWebDir)
	if base == "web" || base == "mvp" {
		return CheckAmetista(projectOrWebDir)
	}

	dossier := inspector.InspectProject(projectOrWebDir)
	if dossier.IsCoreAmetista {
		rep := Report{Target: projectOrWebDir}
		rep.addOK(fmt.Sprintf("Core @opalacorp/ametista design system source detected (v%s).", nonEmpty(dossier.AmetistaVersion, "local")))
		counts, cErr := inspector.InspectAmetistaCore(projectOrWebDir)
		if cErr != nil {
			rep.addWarn(cErr.Error(), "")
		} else {
			rep.addOK(fmt.Sprintf("Export inventory: %d primitives, %d components, %d sections, %d domain modules, %d providers.",
				counts["primitives"], counts["components"], counts["sections"], counts["domains"], counts["providers"]))
		}
		return rep, nil
	}

	if dossier.HasWeb && dossier.WebDir != "" {
		return CheckAmetista(dossier.WebDir)
	}

	rep := Report{Target: projectOrWebDir}
	rep.addOK("No web/ frontend detected in this project (Ametista-only gate is N/A).")
	return rep, nil
}

// CheckProjectDoctor audits spec completeness, unresolved [to confirm] markers,
// Writerside XML & TOC integrity, and Git hygiene for projectDir.
func CheckProjectDoctor(projectDir string) (Report, error) {
	info, err := os.Stat(projectDir)
	if err != nil || !info.IsDir() {
		return Report{}, fmt.Errorf("project directory not found: %s", projectDir)
	}

	rep := Report{Target: projectDir}
	d := inspector.InspectProject(projectDir)

	// 1. Stack telemetry
	rep.addOK("Detected stack: " + strings.Join(d.DetectedStack, ", "))

	// 2. Specs completeness
	if len(d.SpecsMissing) == 0 {
		rep.addOK("All 6 canonical Opala specification artifacts are present.")
	} else {
		rep.addWarn(
			fmt.Sprintf("%d canonical spec file(s) missing (%d/%d present).", len(d.SpecsMissing), len(d.SpecsPresent), len(d.SpecsPresent)+len(d.SpecsMissing)),
			"Missing: "+strings.Join(d.SpecsMissing, ", ")+" (tip: run `fulgur new specs --project "+filepath.Base(projectDir)+"`)",
		)
	}

	// 3. Unresolved [to confirm] markers
	if d.ToConfirmCount > 0 {
		rep.addWarn(fmt.Sprintf("%d unresolved `[to confirm]` placeholder(s) found inside spec/.", d.ToConfirmCount), "")
	} else if d.HasSpec {
		rep.addOK("Zero unresolved `[to confirm]` placeholders in spec/.")
	}

	// 4. Writerside XML & ds.tree validation (when present)
	wrsDir := filepath.Join(projectDir, "spec", "docs", "Writerside")
	if hasDir(wrsDir) {
		validateWritersideInstance(wrsDir, &rep)
	}

	// 5. Git health
	if !d.GitInitialized {
		rep.addWarn("No local .git repository initialized in project root (tracked externally or uninitialized).", "")
	} else {
		gitMsg := fmt.Sprintf("Git branch `%s`", nonEmpty(d.GitBranch, "HEAD"))
		if d.GitDirtyFiles > 0 {
			rep.addWarn(fmt.Sprintf("%s has %d uncommitted file(s).", gitMsg, d.GitDirtyFiles), d.GitLastCommit)
		} else {
			rep.addOK(fmt.Sprintf("%s is clean. Last commit: %s", gitMsg, nonEmpty(d.GitLastCommit, "none")))
		}
	}

	return rep, nil
}

// FleetAudit sweeps all active projects under <root>/projects/ across Ametista,
// Secrets, Specs, and Git health.
func FleetAudit(root string) ([]FleetRow, error) {
	projectsDir := filepath.Join(root, "projects")
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil, err
	}

	var rows []FleetRow
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "_template" || e.Name() == "fulgur" {
			continue
		}
		pDir := filepath.Join(projectsDir, e.Name())
		d := inspector.InspectProject(pDir)

		row := FleetRow{
			Name:  e.Name(),
			Stack: strings.Join(d.DetectedStack, ", "),
		}

		// Ametista state
		if d.IsCoreAmetista {
			row.AmetistaState = "CORE"
		} else if !d.HasWeb {
			row.AmetistaState = "N/A"
		} else if aRep, aErr := CheckProjectAmetistaSmart(pDir); aErr == nil {
			row.AmetistaState = stateFromReport(aRep)
			row.TotalFailures += aRep.Failures
			row.TotalWarnings += aRep.Warnings
		} else {
			row.AmetistaState = "WARN"
			row.TotalWarnings++
		}

		// Secrets state
		if sRep, sErr := CheckSecrets(pDir); sErr == nil {
			row.SecretsState = stateFromReport(sRep)
			row.TotalFailures += sRep.Failures
			row.TotalWarnings += sRep.Warnings
		}

		// Specs state
		if len(d.SpecsMissing) == 0 {
			row.SpecsState = "PASS"
		} else if len(d.SpecsPresent) >= 3 {
			row.SpecsState = "WARN"
			row.TotalWarnings++
		} else {
			row.SpecsState = "MISS"
			row.TotalWarnings++
		}

		// Git state
		switch {
		case !d.GitInitialized:
			row.GitState = "NO-GIT"
		case d.GitDirtyFiles > 0:
			row.GitState = fmt.Sprintf("DIRTY(%d)", d.GitDirtyFiles)
		default:
			row.GitState = "CLEAN"
		}

		rows = append(rows, row)
	}
	return rows, nil
}

func validateWritersideInstance(wrsDir string, rep *Report) {
	xmlFiles := []string{"writerside.cfg", "ds.tree", "c.list", "v.list", "cfg/buildprofiles.xml"}
	for _, rel := range xmlFiles {
		full := filepath.Join(wrsDir, rel)
		raw, err := os.ReadFile(full)
		if err != nil {
			rep.addFail("Missing Writerside config file: "+rel, "")
			return
		}
		if err := checkWellFormedXML(raw); err != nil {
			rep.addFail(fmt.Sprintf("Malformed XML in %s: %v", rel, err), "")
			return
		}
	}

	topics := map[string]bool{}
	_ = filepath.WalkDir(filepath.Join(wrsDir, "topics"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			topics[d.Name()] = true
		}
		return nil
	})

	treeRaw, err := os.ReadFile(filepath.Join(wrsDir, "ds.tree"))
	if err == nil {
		missing := findMissingTreeTopics(treeRaw, topics)
		if len(missing) > 0 {
			rep.addFail("Writerside ds.tree references missing topic(s).", strings.Join(missing, ", "))
			return
		}
	}
	rep.addOK(fmt.Sprintf("Writerside documentation valid (%d topic files verified).", len(topics)))
}

func checkWellFormedXML(data []byte) error {
	dec := xml.NewDecoder(strings.NewReader(string(data)))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func findMissingTreeTopics(treeXML []byte, existing map[string]bool) []string {
	dec := xml.NewDecoder(strings.NewReader(string(treeXML)))
	var missing []string
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "toc-element" {
			for _, attr := range se.Attr {
				if attr.Name.Local == "topic" && attr.Value != "" && !existing[attr.Value] {
					missing = append(missing, attr.Value)
				}
			}
		}
	}
	sort.Strings(missing)
	return missing
}

func stateFromReport(r Report) string {
	if r.Failures > 0 {
		return "FAIL"
	}
	if r.Warnings > 0 {
		return "WARN"
	}
	return "PASS"
}

func nonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
