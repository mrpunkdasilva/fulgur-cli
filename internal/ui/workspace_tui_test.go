package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWorkspaceTopBarSquadDrillDownAndProjectPicker(t *testing.T) {
	m := NewWorkspaceModel("", "v0.3.0", "hotel-gold-park")
	m.projects = []string{"ametista", "hotel-gold-park", "fulgur"}
	m.projIdx = 1
	m.project = "hotel-gold-park"

	u, _ := m.Update(tea.WindowSizeMsg{Width: 132, Height: 34})
	m = u.(WorkspaceModel)

	// Level 1 default: Squads list
	view := m.View()
	if !strings.Contains(view, "hotel-gold-park") || !strings.Contains(view, "(2/3)") {
		t.Fatalf("expected top bar to show active project and counter (2/3), got:\n%s", view)
	}
	if !strings.Contains(view, "SQUADS (9)") {
		t.Fatalf("expected SQUADS (9) list on initial view, got:\n%s", view)
	}
	for _, sq := range []string{"Thoryn", "Velyr", "Sylmar", "Noryn", "Vyrgard", "Eldyr", "Myrhold", "Lyrven", "Kyran"} {
		if !strings.Contains(view, sq) {
			t.Fatalf("expected territory %q in Squads list, got:\n%s", sq, view)
		}
	}

	// Move down to Velyr (idx 1 -> 2) then Sylmar (idx 2 -> 3) and press Enter to drill in
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(WorkspaceModel)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(WorkspaceModel)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(WorkspaceModel)
	if !m.inSquad || m.activeSquadName() != "Sylmar" || m.members[m.selectedMemberIndex()].Name != "Kvothe" {
		t.Fatalf("expected drill-down into Sylmar -> Kvothe, got inSquad=%v squad=%q", m.inSquad, m.activeSquadName())
	}
	if !strings.Contains(m.View(), "Voltar") {
		t.Fatalf("expected Back/Voltar hint inside squad view")
	}

	// Esc returns to Squads list
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(WorkspaceModel)
	if m.inSquad {
		t.Fatalf("expected Esc to return from squad members to squads list")
	}

	// '/' opens Project Picker, typing "ful" filters to "fulgur", Enter switches project
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = u.(WorkspaceModel)
	if !m.projPicker {
		t.Fatalf("expected '/' to open project picker")
	}
	for _, ch := range "ful" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
		m = u.(WorkspaceModel)
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(WorkspaceModel)
	if m.projPicker || m.project != "fulgur" {
		t.Fatalf("expected project picker to switch to 'fulgur', got projPicker=%v project=%q", m.projPicker, m.project)
	}

	// '<' switches project backward cleanly
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'<'}})
	m = u.(WorkspaceModel)
	if m.project != "hotel-gold-park" {
		t.Fatalf("expected project 'hotel-gold-park' after '<', got %q", m.project)
	}
}
