package agents

import "testing"

func TestDefaultSquadsAndRoster(t *testing.T) {
	squads := DefaultSquads()
	if len(squads) != 5 {
		t.Fatalf("expected 5 named squads, got %d", len(squads))
	}

	expectedNames := map[string]string{
		"Squad Mass Effect":         "Elend Venture",
		"Squad Zelda":               "Kvothe",
		"Squad Matrix":              "Paul Atreides",
		"Squad Ghost in the Shell":  "Yennefer de Vengerberg",
		"Squad Avatar":              "Bilbo Bolseiro",
	}

	for _, sq := range squads {
		lead, ok := expectedNames[sq.Name]
		if !ok {
			t.Fatalf("unexpected squad name: %q", sq.Name)
		}
		if sq.LeadAgent != lead {
			t.Fatalf("squad %q lead mismatch: got %q, want %q", sq.Name, sq.LeadAgent, lead)
		}
	}

	for _, role := range DefaultRoster() {
		if role.Squad == "" || role.LeadAgent == "" {
			t.Fatalf("role %q is missing Squad or LeadAgent", role.ID)
		}
	}
}
