package inspector

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectProjectAndScrumHelpers(t *testing.T) {
	proj := filepath.Join(t.TempDir(), "biotratos")
	webPkg := filepath.Join(proj, "web", "package.json")
	if err := os.MkdirAll(filepath.Dir(webPkg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(webPkg, []byte(`{"dependencies":{"next":"16.0.0","@opalacorp/ametista":"^0.1.1"},"devDependencies":{"vitest":"^2.0.0"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	d := InspectProject(proj)
	if !d.HasWeb || d.AmetistaVersion != "^0.1.1" {
		t.Fatalf("unexpected dossier: %+v", d)
	}

	// Backlog append + parse
	id, err := AppendBacklogStory(proj, "Customer WhatsApp booking", "P1")
	if err != nil || id != "US-01" {
		t.Fatalf("AppendBacklogStory failed: id=%s err=%v", id, err)
	}
	stories := LoadBacklogStories(proj)
	if len(stories) != 1 || stories[0].ID != "US-01" {
		t.Fatalf("unexpected stories: %+v", stories)
	}

	// Sprint checkbox toggle
	sprintDir := filepath.Join(proj, "spec", "scrum", "sprints")
	if err := os.MkdirAll(sprintDir, 0o755); err != nil {
		t.Fatal(err)
	}
	spFile := filepath.Join(sprintDir, "sprint-01.md")
	if err := os.WriteFile(spFile, []byte("## Tasks\n- [ ] Wire booking route\n- [x] Setup repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	gotFile, tasks, err := LoadLatestSprintTasks(proj)
	if err != nil || gotFile != spFile || len(tasks) != 2 {
		t.Fatalf("LoadLatestSprintTasks unexpected: file=%s tasks=%+v err=%v", gotFile, tasks, err)
	}
	if tasks[0].Done {
		t.Fatal("expected task 0 to be unchecked initially")
	}

	if err := ToggleSprintTask(spFile, tasks[0].LineIndex); err != nil {
		t.Fatalf("ToggleSprintTask failed: %v", err)
	}
	_, tasksAfter, _ := LoadLatestSprintTasks(proj)
	if !tasksAfter[0].Done {
		t.Fatal("expected task 0 to be checked after toggle")
	}
}
