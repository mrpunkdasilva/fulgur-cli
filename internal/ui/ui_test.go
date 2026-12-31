package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mrpunkdasilva/fulgur-cli/internal/checks"
	"github.com/mrpunkdasilva/fulgur-cli/internal/status"
)

func TestRenderPortraitBustAndBannerAcrossFrames(t *testing.T) {
	p0 := RenderFulgurPortrait(0)
	pBlink := RenderFulgurPortrait(26)
	b0 := RenderFulgurBust(0)
	if p0 == "" || pBlink == "" || b0 == "" {
		t.Fatal("expected non-empty ASCII portraits")
	}
	if p0 == pBlink {
		t.Fatal("expected blink frame to differ from open-eyes frame")
	}

	banner := RenderHeroBanner("v0.3.0", 4)
	if !strings.Contains(banner, "LADY FULGUR") {
		t.Fatalf("expected hero banner to include LADY FULGUR title, got:\n%s", banner)
	}
}

func TestFormatCheckLinesNeverOverflowsWidth(t *testing.T) {
	rep := checks.Report{
		Target:   "/home/user/opala-consultoria/projects/appdiva/web",
		Failures: 0,
		Warnings: 1,
		Findings: []checks.Finding{
			{
				Level:   "warn",
				Message: "@opalacorp/ametista is not listed in /home/user/opala-consultoria/projects/appdiva/web/package.json.",
			},
			{
				Level:   "ok",
				Message: "Zero raw <div> elements in pages/views/components.",
			},
		},
	}

	maxW := 72
	lines := FormatCheckLines("Ametista Gate · appdiva", rep, "/home/user/opala-consultoria", maxW)
	for i, l := range lines {
		if strings.Contains(l, "/home/user/opala-consultoria") {
			t.Fatalf("line %d still contained unshortened root path: %s", i, l)
		}
		if w := lipgloss.Width(l); w > maxW+4 {
			t.Fatalf("line %d exceeded maxWidth (%d > %d): %s", i, w, maxW+4, l)
		}
	}
}

func TestRenderCLIScrollsAndLedgers(t *testing.T) {
	ledger := RenderStatusLedger([]status.ProjectStatus{
		{Name: "acme-clinic", HasWeb: true, Stories: 4, Blocked: 0, LatestSprint: "sprint-01.md", DoneTasks: 3, TotalTasks: 5},
	})
	if !strings.Contains(ledger, "acme-clinic") {
		t.Fatal("expected ledger to contain project name")
	}

	card := RenderBlueprintCard("MVVM Feature", []string{"/tmp/booking"}, true)
	if !strings.Contains(card, "/tmp/booking") {
		t.Fatal("expected blueprint card to contain path")
	}
}

func TestTUIAll5TabsCompactHeightAndTypingSafety(t *testing.T) {
	m := NewModel("", "v0.3.0", nil)
	// Simulate VS Code integrated bottom terminal (20 rows x 124 cols)!
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 124, Height: 20})
	m = updated.(Model)

	for _, key := range []string{"1", "2", "3", "4", "5"} {
		u, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = u.(Model)
		view := m.View()
		if view == "" {
			t.Fatalf("expected non-empty view for tab key %s", key)
		}
		// Ensure compact view fits comfortably without overflowing horizontally
		for idx, row := range strings.Split(view, "\n") {
			if w := lipgloss.Width(row); w > 126 {
				t.Fatalf("tab %s row %d overflowed terminal width (%d > 126)", key, idx, w)
			}
		}
	}

	// Switch to Tab 3 (Clockwork Forge), switch to Blueprint 0 (New Client Project),
	// move down to field 1, and type "quasar" without triggering quit!
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	m = u.(Model)
	m.bpIndex = 0
	m.fieldCursor = 1

	for _, ch := range "quasar" {
		var cmd tea.Cmd
		u, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
		m = u.(Model)
		if cmd != nil {
			t.Fatalf("typing %q inside forge input unexpectedly triggered a command (quit?)", ch)
		}
	}
	if got := m.currentFieldValue(); got != "quasar" {
		t.Fatalf("expected forge field value 'quasar', got %q", got)
	}

	// Tick advances animation frame cleanly.
	u, _ = m.Update(tickMsg(time.Now()))
	m = u.(Model)
	if m.frame != 1 {
		t.Fatalf("expected frame=1 after tick, got %d", m.frame)
	}
}

func TestTUIUpDownNavigationPaneFocusAndHeightClamp(t *testing.T) {
	m := NewModel("", "v0.3.1", nil)
	m.allProjects = []status.ProjectStatus{
		{Name: "alpha", HasWeb: true},
		{Name: "bravo", HasWeb: true},
		{Name: "charlie", HasWeb: true},
	}
	m.applyFilter()

	// Compact 20-row VS Code terminal
	u, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 20})
	m = u.(Model)

	// Switch to Tab 2 (Storm-Glass Lens) — left pane focused by default: ↓ selects bravo, ↑ selects alpha!
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(Model)
	if m.selectedProj != 1 {
		t.Fatalf("expected selectedProj=1 after KeyDown on left pane, got %d", m.selectedProj)
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = u.(Model)
	if m.selectedProj != 0 {
		t.Fatalf("expected selectedProj=0 after KeyUp on left pane, got %d", m.selectedProj)
	}

	// Simulate a huge 100-line audit report (like deposito-ebenezer)!
	bigReport := make([]string, 100)
	for i := range bigReport {
		bigReport[i] = "line content that is long enough to test truncation and scrolling cleanly"
	}
	u, _ = m.Update(auditResultMsg{lines: bigReport})
	m = u.(Model)

	// View height MUST stay strictly clamped <= 20 rows so top bar & left sidebar NEVER scroll off-screen!
	renderedLines := strings.Split(m.View(), "\n")
	if len(renderedLines) > 20 {
		t.Fatalf("expected View() height <= 20 rows even with 100-line report, got %d rows", len(renderedLines))
	}

	// Long report auto-focuses right pane so ↓ / ↑ scrolls immediately!
	if !m.focusRight {
		t.Fatal("expected focusRight=true when 100-line report arrives")
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(Model)
	if m.scrollY != 1 {
		t.Fatalf("expected scrollY=1 after KeyDown on focused report pane, got %d", m.scrollY)
	}

	// Pressing ← shifts focus back to Left Project List so ↓ selects project 1 again!
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = u.(Model)
	if m.focusRight {
		t.Fatal("expected focusRight=false after KeyLeft")
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(Model)
	if m.selectedProj != 1 {
		t.Fatalf("expected selectedProj=1 after switching focus left and pressing KeyDown, got %d", m.selectedProj)
	}
}
