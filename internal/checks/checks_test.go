package checks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckAmetistaPassesCleanWebDir(t *testing.T) {
	webDir := t.TempDir()
	mustWrite(t, filepath.Join(webDir, "package.json"), `{"dependencies":{"@opalacorp/ametista":"^0.1.1"}}`)
	mustWrite(t, filepath.Join(webDir, "src", "app", "page.tsx"), `import { Box, Text } from "@opalacorp/ametista";
export default function Page() { return <Box><Text>Ok</Text></Box>; }`)

	rep, err := CheckAmetista(webDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Failures != 0 || rep.Warnings != 0 {
		t.Fatalf("expected 0 failures and 0 warnings, got failures=%d warnings=%d", rep.Failures, rep.Warnings)
	}
}

func TestCheckAmetistaDetectsCompetingUIAndRawDiv(t *testing.T) {
	webDir := t.TempDir()
	mustWrite(t, filepath.Join(webDir, "package.json"), `{"dependencies":{"@mui/material":"^5.0.0"}}`)
	mustWrite(t, filepath.Join(webDir, "src", "app", "page.tsx"), `import { Button } from "@mui/material";
export default function Page() { return <div><Button>Hi</Button></div>; }`)

	rep, err := CheckAmetista(webDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Failures < 2 {
		t.Fatalf("expected >= 2 failures (dep + import), got %d", rep.Failures)
	}
	if rep.Warnings < 2 {
		t.Fatalf("expected >= 2 warnings (missing ametista + raw div), got %d", rep.Warnings)
	}
}

func TestCheckSecretsDetectsTokenAndEnv(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, ".env.local"), "SECRET=123\n")
	mustWrite(t, filepath.Join(dir, "config.ts"), `const key = "ghp_123456789012345678901234567890123456";`)

	rep, err := CheckSecrets(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Failures != 1 || rep.Warnings != 1 {
		t.Fatalf("expected 1 failure and 1 warning, got failures=%d warnings=%d", rep.Failures, rep.Warnings)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
