package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewFeatureAndAPIModule(t *testing.T) {
	tmp := t.TempDir()

	featDir, err := NewFeature(FeatureOptions{
		TargetDir:     filepath.Join(tmp, "web"),
		Name:          "booking-history",
		WithComponent: true,
		WithData:      true,
		WithUtils:     true,
	})
	if err != nil {
		t.Fatalf("NewFeature failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(featDir, "views", "booking-history-view", "booking-history-view.view.tsx")); err != nil {
		t.Fatalf("missing view file: %v", err)
	}

	apiDir, err := NewAPIModule(APIOptions{
		TargetDir: filepath.Join(tmp, "api"),
		Name:      "booking",
		Mode:      "next",
	})
	if err != nil {
		t.Fatalf("NewAPIModule failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(apiDir, "route.ts")); err != nil {
		t.Fatalf("missing route.ts: %v", err)
	}
}

func TestNewSprintADRAndCaseStudy(t *testing.T) {
	proj := filepath.Join(t.TempDir(), "demo")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}

	sprintFile, retroFile, err := NewSprint(SprintOptions{ProjectDir: proj, Goal: "Ship MVP", Days: 7})
	if err != nil {
		t.Fatalf("NewSprint failed: %v", err)
	}
	if !strings.HasSuffix(sprintFile, "sprint-01.md") || !strings.HasSuffix(retroFile, "retro-01.md") {
		t.Fatalf("unexpected sprint files: %s, %s", sprintFile, retroFile)
	}

	adrFile, err := NewADR(ADROptions{ProjectDir: proj, Title: "Use PostgreSQL", Story: "US-01"})
	if err != nil {
		t.Fatalf("NewADR failed: %v", err)
	}
	if !strings.HasSuffix(adrFile, "adr-001-use-postgresql.md") {
		t.Fatalf("unexpected ADR file: %s", adrFile)
	}

	caseFile, err := NewCaseStudy(CaseStudyOptions{ProjectDir: proj})
	if err != nil {
		t.Fatalf("NewCaseStudy failed: %v", err)
	}
	if _, err := os.Stat(caseFile); err != nil {
		t.Fatalf("missing case study file: %v", err)
	}
}
