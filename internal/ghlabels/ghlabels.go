// Package ghlabels provisions Opala Consultoria's standard GitHub labels
// via the `gh` CLI.
package ghlabels

import (
	"errors"
	"fmt"
	"os/exec"
)

// Label defines a standard Opala Consultoria GitHub label.
type Label struct {
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}

// StandardLabels returns the canonical label set for Opala repositories.
func StandardLabels() []Label {
	return []Label{
		{"role:po", "1D76DB", "Product Owner accountability"},
		{"role:sm", "0E8A16", "Scrum Master facilitation"},
		{"role:manager", "5319E7", "Delivery Manager tracking"},
		{"role:architect", "0052CC", "Architect review & ADRs"},
		{"role:design", "D4C5F9", "Product Design (UI/UX)"},
		{"role:copy", "F9D0C4", "Marketing Copy & UX writing"},
		{"role:backend", "006B75", "Backend engineering task"},
		{"role:frontend", "1D76DB", "Frontend engineering task (Ametista-only)"},
		{"role:mobile", "0E8A16", "Mobile engineering task"},
		{"role:qa", "FBCA04", "QA testing & release gate"},
		{"role:cybersec", "B60205", "Cybersecurity, OWASP & LGPD review"},
		{"role:devops", "5319E7", "CI/CD, Docker, deploys & SRE"},
		{"role:seo", "0E8A16", "SEO, Core Web Vitals & analytics"},
		{"role:sales", "D93F0B", "Proposals, upsells & retainers"},
		{"role:dba", "006B75", "Database schema, migrations & indexing"},
		{"role:devrel", "1D76DB", "Docs, case studies & DevRel content"},
		{"area:web", "C2E0C6", "Web application"},
		{"area:mobile", "BFD4F2", "Mobile application"},
		{"area:api", "FEF2C0", "API / Backend"},
		{"area:spec", "E4E669", "Specs, ADRs & docs"},
		{"type:user-story", "0E8A16", "User Story (US-XX)"},
		{"type:task", "1D76DB", "Role subtask"},
		{"type:bug", "D73A4A", "Bug report (BUG-XX)"},
		{"type:adr", "5319E7", "Architecture Decision Record"},
		{"priority:p1", "B60205", "Critical for MVP"},
		{"priority:p2", "D93F0B", "Important"},
		{"priority:p3", "0E8A16", "Nice-to-have / next phase"},
		{"tier:mvp-cash", "0E8A16", "MVP cash-generating scope"},
		{"tier:upsell-p2", "FBCA04", "Phase 2 paid upsell"},
		{"tier:retainer", "5319E7", "Recurring retainer scope"},
		{"gate:dor-ok", "0E8A16", "Definition of Ready verified by PO"},
		{"gate:dod-ok", "0052CC", "Definition of Done verified by PO"},
		{"blocked:ametista", "B60205", "Blocked on missing @opalacorp/ametista item"},
		{"blocked:client-info", "D93F0B", "Waiting on client confirmation"},
		{"territory:thoryn", "5319E7", "Territorio Thoryn (Elend Venture): Squad 1 independente"},
		{"territory:velyr", "0E8A16", "Territorio Velyr (Kaladin Stormblessed): Squad 2 independente"},
		{"territory:sylmar", "1D76DB", "Territorio Sylmar (Kvothe): Squad 3 independente"},
		{"territory:noryn", "0052CC", "Territorio Noryn (Paul Atreides): Squad 4 independente"},
		{"territory:vyrgard", "FBCA04", "Territorio Vyrgard (Hari Seldon + Lyra Belacqua): Plataforma, Ametista, Fulgur & DX"},
		{"territory:eldyr", "B60205", "Territorio Eldyr (Vin Venture): 4 Arquitetos Cross (Like N2)"},
		{"territory:myrhold", "D93F0B", "Territorio Myrhold (Yennefer de Vengerberg): Security Champion independente"},
		{"territory:lyrven", "0075CA", "Territorio Lyrven (Bilbo Bolseiro): Copy, Docs & DevRel"},
		{"territory:kyran", "6F42C1", "Territorio Kyran (Aragorn): Gerencia & alinhamento Cross"},
	}
}

// Apply creates or updates all standard Opala labels on repo using `gh`.
func Apply(repo string, dryRun bool) ([]string, error) {
	if repo == "" {
		return nil, errors.New("repo (<owner>/<repo>) is required")
	}
	if !dryRun {
		if _, err := exec.LookPath("gh"); err != nil {
			return nil, errors.New("GitHub CLI (gh) is not installed")
		}
	}

	labels := StandardLabels()
	logs := make([]string, 0, len(labels))
	for _, lbl := range labels {
		if dryRun {
			logs = append(logs, fmt.Sprintf("[dry-run] gh label create %q --repo %q --color %q --description %q --force", lbl.Name, repo, lbl.Color, lbl.Description))
			continue
		}
		cmd := exec.Command("gh", "label", "create", lbl.Name, "--repo", repo, "--color", lbl.Color, "--description", lbl.Description, "--force")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return logs, fmt.Errorf("failed creating label %s: %w (%s)", lbl.Name, err, string(out))
		}
		logs = append(logs, fmt.Sprintf("applied %s", lbl.Name))
	}
	return logs, nil
}
