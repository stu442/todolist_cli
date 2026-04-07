package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"test-todo/internal/todo"
)

func TestLoadInitializesMissingFile(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))

	tasks, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(tasks) != 0 {
		t.Fatalf("expected empty task collection, got %d", len(tasks))
	}

	if _, err := os.Stat(repo.Path()); err != nil {
		t.Fatalf("expected data file to be created, got %v", err)
	}
}

func TestLoadReadsExistingIssueDataWithTags(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)
	expected := []todo.Task{{
		ID:        "1",
		Title:     "기존 항목",
		Priority:  todo.PriorityHigh,
		Status:    todo.StatusClosed,
		Tags:      []string{"auth", "backend"},
		Completed: true,
		CreatedAt: now,
		UpdatedAt: now,
	}}

	if err := repo.Save(expected); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	tasks, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	if tasks[0].Title != expected[0].Title || tasks[0].Priority != todo.PriorityHigh || tasks[0].Status != todo.StatusClosed {
		t.Fatalf("loaded task does not match saved data: %#v", tasks[0])
	}
	if strings.Join(tasks[0].Tags, ",") != "auth,backend" {
		t.Fatalf("expected tags to round-trip, got %v", tasks[0].Tags)
	}
}

func TestLoadDefaultsMissingTagsToEmptyCollection(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)
	data := `[
  {
    "id": "1",
    "title": "태그 없는 항목",
    "priority": "high",
    "status": "open",
    "createdAt": "` + now.Format(time.RFC3339) + `",
    "updatedAt": "` + now.Format(time.RFC3339) + `"
  }
]`

	if err := os.WriteFile(repo.Path(), []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	tasks, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if len(tasks[0].Tags) != 0 {
		t.Fatalf("expected missing tags to normalize to empty collection, got %v", tasks[0].Tags)
	}
}

func TestLoadMigratesLegacyTodoData(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)
	legacy := `[
  {
    "id": "1",
    "title": "레거시 항목",
    "completed": true,
    "createdAt": "` + now.Format(time.RFC3339) + `",
    "updatedAt": "` + now.Format(time.RFC3339) + `"
  }
]`

	if err := os.WriteFile(repo.Path(), []byte(legacy), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	tasks, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Priority != todo.PriorityMedium {
		t.Fatalf("expected migrated priority medium, got %q", tasks[0].Priority)
	}
	if tasks[0].Status != todo.StatusClosed {
		t.Fatalf("expected migrated status closed, got %q", tasks[0].Status)
	}
	if len(tasks[0].Tags) != 0 {
		t.Fatalf("expected legacy item to have empty tags, got %v", tasks[0].Tags)
	}
}

func TestLoadRejectsInvalidJSON(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	if err := os.WriteFile(repo.Path(), []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	if _, err := repo.Load(); err == nil {
		t.Fatalf("expected Load to fail for invalid JSON")
	}
}

func TestSaveWritesExpandedFields(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	if err := repo.Save([]todo.Task{{ID: "1", Title: "문서 정리", Priority: todo.PriorityLow, Status: todo.StatusOpen, Tags: []string{"docs", "writer"}}}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	data, err := os.ReadFile(repo.Path())
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}

	content := string(data)
	for _, want := range []string{"\"priority\": \"low\"", "\"status\": \"open\"", "\"tags\": [", "\"docs\"", "\"writer\""} {
		if !strings.Contains(content, want) {
			t.Fatalf("expected saved content to contain %q, got:\n%s", want, content)
		}
	}
}

func TestSaveAndLoadRoundTripParentID(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	now := time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC)
	tasks := []todo.Task{
		{ID: "parent", Title: "부모", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "child", ParentID: "parent", Title: "자식", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
	}

	if err := repo.Save(tasks); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(loaded) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(loaded))
	}
	if loaded[1].ParentID != "parent" {
		t.Fatalf("expected child ParentID to round-trip, got %q", loaded[1].ParentID)
	}
}

func TestLoadNormalizesMissingParentToRootTask(t *testing.T) {
	repo := NewRepository(filepath.Join(t.TempDir(), todo.DataFileName))
	now := time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC)
	data := `[
  {
    "id": "child",
    "parentId": "missing-parent",
    "title": "고아 하위 항목",
    "priority": "medium",
    "status": "open",
    "createdAt": "` + now.Format(time.RFC3339) + `",
    "updatedAt": "` + now.Format(time.RFC3339) + `"
  }
]`

	if err := os.WriteFile(repo.Path(), []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	loaded, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(loaded) != 1 {
		t.Fatalf("expected 1 task, got %d", len(loaded))
	}
	if loaded[0].ParentID != "" {
		t.Fatalf("expected orphan task to be normalized to root, got parent %q", loaded[0].ParentID)
	}
}

func TestSaveFailsWhenTargetIsDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), todo.DataFileName)
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("Mkdir returned error: %v", err)
	}

	repo := NewRepository(path)
	err := repo.Save([]todo.Task{{ID: "1", Title: "실패"}})
	if err == nil {
		t.Fatalf("expected Save to fail when target path is a directory")
	}
}
