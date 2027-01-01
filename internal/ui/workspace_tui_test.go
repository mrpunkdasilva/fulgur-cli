package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWorkspaceTopBarSquadAndProjectNavigation(t *testing.T) {
	m := NewWorkspaceModel("", "v0.3.0", "hotel-gold-park")
	m.projects = []string{"ametista", "hotel-gold-park", "fulgur"}
	m.projIdx = 1
	m.project = "hotel-gold-park"

	u, _ := m.Update(tea.WindowSizeMsg{Width: 132, Height: 30})
	m = u.(WorkspaceModel)

	view := m.View()
	if !strings.Contains(view, "hotel-gold-park") || !strings.Contains(view, "(2/3)") {
		t.Fatalf("expected top bar to show active project and counter (2/3), got:\n%s", view)
	}
	for _, label := range []string{"Todas (8)", "Mass Effect (4)", "Zelda (1)", "Matrix (1)", "Ghost in the Shell (1)", "Avatar (1)"} {
		if !strings.Contains(view, label) {
			t.Fatalf("expected squad tab %q in top bar, got:\n%s", label, view)
		}
	}

	// Switch to next squad (Squad Mass Effect -> 4 members)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	m = u.(WorkspaceModel)
	if m.activeSquadName() != "Squad Mass Effect" || len(m.visibleMemberIndices()) != 4 {
		t.Fatalf("expected Squad Mass Effect with 4 members, got %q (%d)", m.activeSquadName(), len(m.visibleMemberIndices()))
	}

	// Switch to Squad Zelda -> Kvothe
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	m = u.(WorkspaceModel)
	if m.activeSquadName() != "Squad Zelda" || m.members[m.selectedMemberIndex()].Name != "Kvothe" {
		t.Fatalf("expected Squad Zelda -> Kvothe, got %q -> %q", m.activeSquadName(), m.members[m.selectedMemberIndex()].Name)
	}

	// Switch to Squad Matrix -> Paul Atreides, and add a backend dev with '+'
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	m = u.(WorkspaceModel)
	if m.activeSquadName() != "Squad Matrix" || m.members[m.selectedMemberIndex()].Name != "Paul Atreides" {
		t.Fatalf("expected Squad Matrix -> Paul Atreides, got %q -> %q", m.activeSquadName(), m.members[m.selectedMemberIndex()].Name)
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	m = u.(WorkspaceModel)
	if len(m.visibleMemberIndices()) != 2 {
		t.Fatalf("expected 2 members in Squad Matrix after '+', got %d", len(m.visibleMemberIndices()))
	}

	// Cycle project forward and backward via '>' and '<'
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'>'}})
	m = u.(WorkspaceModel)
	if m.project != "fulgur" {
		t.Fatalf("expected project 'fulgur' after '>', got %q", m.project)
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'<'}})
	m = u.(WorkspaceModel)
	if m.project != "hotel-gold-park" {
		t.Fatalf("expected project 'hotel-gold-park' after '<', got %q", m.project)
	}
}
