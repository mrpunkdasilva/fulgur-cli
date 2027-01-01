package agents

import "testing"

func TestDefaultSquadsAndRoster(t *testing.T) {
	squads := DefaultSquads()
	if len(squads) != 9 {
		t.Fatalf("expected 9 named territories, got %d", len(squads))
	}

	expectedNames := map[string]string{
		"Thoryn":  "Elend Venture",
		"Velyr":   "Kaladin Stormblessed",
		"Sylmar":  "Kvothe",
		"Noryn":   "Paul Atreides",
		"Vyrgard": "Hari Seldon",
		"Eldyr":   "Vin Venture",
		"Myrhold": "Yennefer de Vengerberg",
		"Lyrven":  "Bilbo Bolseiro",
		"Kyran":   "Aragorn",
	}

	for _, sq := range squads {
		lead, ok := expectedNames[sq.Name]
		if !ok {
			t.Fatalf("unexpected territory name: %q", sq.Name)
		}
		if sq.LeadAgent != lead {
			t.Fatalf("territory %q lead mismatch: got %q, want %q", sq.Name, sq.LeadAgent, lead)
		}
	}

	for _, role := range DefaultRoster() {
		if role.Squad == "" || role.LeadAgent == "" {
			t.Fatalf("role %q is missing Squad or LeadAgent", role.ID)
		}
	}
}
