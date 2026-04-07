package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"test-todo/internal/todo"
)

type stubRepository struct {
	path  string
	saved [][]todo.Task
}

func (s *stubRepository) Save(tasks []todo.Task) error {
	copied := append([]todo.Task(nil), tasks...)
	s.saved = append(s.saved, copied)
	return nil
}

func (s *stubRepository) Path() string {
	return s.path
}

type stubGuideSettingsStore struct {
	saved []bool
	err   error
}

func (s *stubGuideSettingsStore) SaveShowGuide(showGuide bool) error {
	s.saved = append(s.saved, showGuide)
	return s.err
}

func TestViewRendersSectionedEmptyState(t *testing.T) {
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, nil, nil)
	model.width = 90
	model.height = 24

	view := ansi.Strip(model.View())

	for _, want := range []string{
		"📋 전체 0",
		"이슈",
		"🌱 아직 이슈가 없습니다.",
		"💡 `a`를 눌러 첫 이슈를 추가하세요. 예: high 로그인 버그 수정 #auth",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected view to contain %q, got:\n%s", want, view)
		}
	}
	for _, unwanted := range []string{"Go TUI Issue Tracker", "목록 중심의 미니멀 이슈 트래커", "/tmp/todos.json", "저장 위치:"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("expected view not to contain %q, got:\n%s", unwanted, view)
		}
	}
}

func TestViewShowsModalComposerInsteadOfInlinePanel(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{
		ID:        "1",
		Title:     "첫 작업",
		Priority:  todo.PriorityMedium,
		Status:    todo.StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}}, nil)
	model.width = 88
	model.height = 24

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	updated := next.(Model)
	view := ansi.Strip(updated.View())

	for _, want := range []string{
		"✨ 새 이슈 추가",
		"enter 저장 ✨",
		"✍️ 입력 중",
		"첫 작업",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected modal composer view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestViewCompactsHelpOnNarrowWidth(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{
		ID:        "1",
		Title:     "좁은 화면 테스트",
		Priority:  todo.PriorityMedium,
		Status:    todo.StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}}, nil)
	model.width = 48
	model.height = 20

	view := ansi.Strip(model.View())

	for _, want := range []string{"j/k 이동  a 추가", "f 필터", "c 해제", "p 우선순위", "? 가이드"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected compact help text to contain %q, got:\n%s", want, view)
		}
	}
}

func TestViewShowsSelectedClosedIssuesAndTags(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "선택된 이슈", Priority: todo.PriorityHigh, Status: todo.StatusOpen, Tags: []string{"auth", "backend"}, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "닫힌 이슈", Priority: todo.PriorityLow, Status: todo.StatusClosed, Completed: true, Tags: []string{"docs"}, CreatedAt: now, UpdatedAt: now},
	}, nil)
	model.width = 84
	model.height = 24
	model.selected = 0
	model.syncViewport()

	view := ansi.Strip(model.View())

	for _, want := range []string{"> H 선택된 이슈 · 2026-04-06", "L 닫힌 이슈 · 2026-04-06", "#auth", "#backend", "#docs"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestGuideToggleHidesInlineAndGlobalHelp(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{
		ID:        "1",
		Title:     "가이드 테스트",
		Priority:  todo.PriorityMedium,
		Status:    todo.StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}}, nil)
	model.width = 84
	model.height = 24
	model.selected = 0
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	updated := next.(Model)
	view := ansi.Strip(updated.View())

	for _, unwanted := range []string{"space/x 상태 · p 우선순위 · d 삭제", "? 가이드"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("expected toggled-off view not to contain %q, got:\n%s", unwanted, view)
		}
	}
	if !strings.Contains(view, "가이드 테스트") {
		t.Fatalf("expected toggled-off view to contain task title, got:\n%s", view)
	}
	if strings.Contains(view, "키 가이드를 숨겼습니다") {
		t.Fatalf("expected toggled-off view not to contain success status, got:\n%s", view)
	}
}

func TestGuideTogglePersistsPreference(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	settings := &stubGuideSettingsStore{}
	model := NewModelWithSettings(repo, settings, []todo.Task{{
		ID:        "1",
		Title:     "가이드 테스트",
		Priority:  todo.PriorityMedium,
		Status:    todo.StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}}, true, nil)
	model.width = 84
	model.height = 24

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	updated := next.(Model)

	if updated.showGuide {
		t.Fatal("expected showGuide to be toggled off")
	}
	if len(settings.saved) != 1 || settings.saved[0] {
		t.Fatalf("expected guide preference false to be persisted, got %v", settings.saved)
	}
}

func TestGuideToggleSaveFailureKeepsSessionStateAndShowsError(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	settings := &stubGuideSettingsStore{err: errors.New("권한 없음")}
	model := NewModelWithSettings(repo, settings, []todo.Task{{
		ID:        "1",
		Title:     "가이드 테스트",
		Priority:  todo.PriorityMedium,
		Status:    todo.StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}}, true, nil)
	model.width = 84
	model.height = 24

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	updated := next.(Model)
	view := ansi.Strip(updated.View())

	if updated.showGuide {
		t.Fatal("expected toggled guide state to remain applied for the session")
	}
	if !updated.statusIsErr || !strings.Contains(updated.status, "가이드 설정 저장 실패") {
		t.Fatalf("expected settings save failure status, got %q", updated.status)
	}
	for _, unwanted := range []string{"space/x 상태 · p 우선순위 · d 삭제", "? 가이드"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("expected view not to contain %q after failed persistence, got:\n%s", unwanted, view)
		}
	}
}

func TestGuideToggleRestoresHelpAndKeepsSelection(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "첫 작업", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "둘째 작업", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}, nil)
	model.width = 84
	model.height = 24
	model.selected = 1
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	hidden := next.(Model)
	next, _ = hidden.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	restored := next.(Model)
	view := ansi.Strip(restored.View())

	if restored.selected != 1 {
		t.Fatalf("expected selection to remain on the same task, got %d", restored.selected)
	}
	for _, want := range []string{"둘째 작업", "? 가이드"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected restored view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestNewModelWithSettingsUsesInjectedGuideVisibility(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModelWithSettings(repo, nil, []todo.Task{{
		ID:        "1",
		Title:     "복원 테스트",
		Priority:  todo.PriorityMedium,
		Status:    todo.StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}}, false, nil)
	model.width = 84
	model.height = 24

	view := ansi.Strip(model.View())
	for _, unwanted := range []string{"space/x 상태 · p 우선순위 · d 삭제", "? 가이드"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("expected injected hidden-guide state not to contain %q, got:\n%s", unwanted, view)
		}
	}
}

func TestCreateStatusShowsPriorityAndTags(t *testing.T) {
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, nil, nil)
	model.width = 84
	model.height = 24
	model.mode = inputMode
	model.input.SetValue("high 로그인 버그 수정 #auth #backend")

	next, _ := model.updateInput(tea.KeyMsg{Type: tea.KeyEnter})
	updated := next.(Model)

	for _, want := range []string{"이슈를 추가했습니다", "우선순위 높음", "#auth #backend"} {
		if !strings.Contains(updated.status, want) {
			t.Fatalf("expected status to contain %q, got %q", want, updated.status)
		}
	}
	if len(repo.saved) != 1 || len(repo.saved[0]) != 1 {
		t.Fatalf("expected save to be called with created task, got %#v", repo.saved)
	}
	if strings.Join(repo.saved[0][0].Tags, ",") != "auth,backend" {
		t.Fatalf("expected saved task tags, got %v", repo.saved[0][0].Tags)
	}
}

func TestViewShowsFilterSummaryAndEmptyResult(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "인증", Priority: todo.PriorityHigh, Status: todo.StatusOpen, Tags: []string{"auth"}, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "문서", Priority: todo.PriorityLow, Status: todo.StatusOpen, Tags: []string{"docs"}, CreatedAt: now, UpdatedAt: now},
	}, nil)
	model.width = 90
	model.height = 24
	filter, err := todo.ParseFilterInput("tag:mobile")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}
	model.filter = filter
	model.syncViewport()

	view := ansi.Strip(model.View())
	for _, want := range []string{"🔎 필터 tag:mobile · 0/2", "🫥 필터 결과가 없습니다.", "🔎 현재 필터: tag:mobile  ·  `c`로 해제하거나 `f`로 수정하세요."} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected filter-empty view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestFilterWorkflowApplyCancelAndClear(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "인증", Priority: todo.PriorityHigh, Status: todo.StatusOpen, Tags: []string{"auth"}, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "문서", Priority: todo.PriorityLow, Status: todo.StatusClosed, Tags: []string{"docs"}, Completed: true, CreatedAt: now, UpdatedAt: now},
	}, nil)
	model.width = 84
	model.height = 24

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	filtering := next.(Model)
	if filtering.mode != filterMode {
		t.Fatalf("expected filterMode, got %v", filtering.mode)
	}
	filtering.input.SetValue("status:open tag:auth")

	next, _ = filtering.updateInput(tea.KeyMsg{Type: tea.KeyEnter})
	updated := next.(Model)
	if updated.filter.Empty() {
		t.Fatal("expected active filter after apply")
	}
	if got := len(updated.visibleTasks()); got != 1 {
		t.Fatalf("expected 1 visible task after filter, got %d", got)
	}
	if updated.status != "" || updated.statusIsErr {
		t.Fatalf("expected filter apply success status to be cleared, got %q (err=%v)", updated.status, updated.statusIsErr)
	}

	next, _ = updated.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	filtering = next.(Model)
	next, _ = filtering.updateInput(tea.KeyMsg{Type: tea.KeyEsc})
	cancelled := next.(Model)
	if cancelled.filter.Empty() {
		t.Fatal("expected filter to remain after cancel")
	}

	next, _ = cancelled.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	cleared := next.(Model)
	if !cleared.filter.Empty() {
		t.Fatal("expected filter to clear")
	}
	if cleared.status != "" || cleared.statusIsErr {
		t.Fatalf("expected clear success status to be empty, got %q (err=%v)", cleared.status, cleared.statusIsErr)
	}
}

func TestInvalidFilterInputPreservesExistingFilter(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{ID: "1", Title: "인증", Priority: todo.PriorityHigh, Status: todo.StatusOpen, Tags: []string{"auth"}, CreatedAt: now, UpdatedAt: now}}, nil)
	filter, err := todo.ParseFilterInput("tag:auth")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}
	model.filter = filter
	model.mode = filterMode
	configureInputForMode(&model.input, filterMode)
	model.input.SetValue("priority:urgent")

	next, _ := model.updateInput(tea.KeyMsg{Type: tea.KeyEnter})
	updated := next.(Model)
	if updated.filter.Tag != "auth" {
		t.Fatalf("expected existing filter to remain, got %#v", updated.filter)
	}
	if !updated.statusIsErr {
		t.Fatal("expected invalid filter to set error status")
	}
}

func TestToggleWithStatusFilterClampsVisibleSelection(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "첫 이슈", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "둘째 이슈", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}, nil)
	filter, err := todo.ParseFilterInput("status:open")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}
	model.filter = filter
	model.selected = 0
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	updated := next.(Model)
	if got := len(updated.visibleTasks()); got != 1 {
		t.Fatalf("expected 1 visible open task after toggle, got %d", got)
	}
	if updated.selected != 0 {
		t.Fatalf("expected selection to clamp to 0, got %d", updated.selected)
	}
}

func TestDeleteStartsConfirmationAndIgnoresListNavigation(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "첫 이슈", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "둘째 이슈", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}, nil)
	model.width = 84
	model.height = 24
	model.selected = 1
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	confirming := next.(Model)
	if !confirming.deleteConfirm || confirming.deleteTargetID != "2" {
		t.Fatalf("expected delete confirmation for selected visible task, got confirm=%v target=%q", confirming.deleteConfirm, confirming.deleteTargetID)
	}
	if len(repo.saved) != 0 {
		t.Fatalf("expected no save before confirmation, got %d", len(repo.saved))
	}

	next, _ = confirming.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	ignored := next.(Model)
	if ignored.selected != confirming.selected {
		t.Fatalf("expected selection to stay unchanged during delete confirm, got %d", ignored.selected)
	}

	view := ansi.Strip(ignored.View())
	for _, want := range []string{"삭제 확인", "둘째 이슈", "enter 삭제", "삭제 확인 중"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected delete confirm view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestDeleteConfirmationRemovesTaskOnlyAfterConfirm(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "첫 이슈", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "둘째 이슈", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}, nil)
	model.selected = 1
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	confirming := next.(Model)
	nextModel, _ := confirming.Update(tea.KeyMsg{Type: tea.KeyEnter})
	updated := nextModel.(Model)

	if updated.deleteConfirm {
		t.Fatal("expected delete confirmation to be cleared after confirm")
	}
	if len(repo.saved) != 1 {
		t.Fatalf("expected one save after confirm, got %d", len(repo.saved))
	}
	if len(updated.tasks) != 1 || updated.tasks[0].ID != "1" {
		t.Fatalf("expected confirmed task to be removed, got %#v", updated.tasks)
	}
	if updated.selected != 0 {
		t.Fatalf("expected selection to clamp after confirmed delete, got %d", updated.selected)
	}
}

func TestDeleteConfirmationCancelKeepsTasksAndSelection(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "첫 이슈", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "둘째 이슈", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}, nil)
	model.selected = 1
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	confirming := next.(Model)
	nextModel, _ := confirming.Update(tea.KeyMsg{Type: tea.KeyEsc})
	updated := nextModel.(Model)

	if updated.deleteConfirm {
		t.Fatal("expected delete confirmation to be cleared after cancel")
	}
	if len(repo.saved) != 0 {
		t.Fatalf("expected no save on cancel, got %d", len(repo.saved))
	}
	if len(updated.tasks) != 2 {
		t.Fatalf("expected tasks to remain unchanged after cancel, got %d", len(updated.tasks))
	}
	if updated.selected != 1 {
		t.Fatalf("expected selection to remain after cancel, got %d", updated.selected)
	}
}

func TestDeleteWithoutVisibleTaskShowsErrorAndDoesNotConfirm(t *testing.T) {
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, nil, nil)
	model.width = 84
	model.height = 24

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	updated := next.(Model)

	if updated.deleteConfirm {
		t.Fatal("expected delete confirmation not to open when no task is visible")
	}
	if !updated.statusIsErr || !strings.Contains(updated.status, "삭제할 이슈가 없습니다") {
		t.Fatalf("expected delete-empty error status, got %q", updated.status)
	}
}

func TestDeleteLastFilteredItemShowsFilteredEmptyStatus(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "인증", Priority: todo.PriorityHigh, Status: todo.StatusOpen, Tags: []string{"auth"}, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "문서", Priority: todo.PriorityMedium, Status: todo.StatusOpen, Tags: []string{"docs"}, CreatedAt: now, UpdatedAt: now},
	}, nil)
	filter, err := todo.ParseFilterInput("tag:auth")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}
	model.filter = filter
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	confirming := next.(Model)
	nextModel, _ := confirming.Update(tea.KeyMsg{Type: tea.KeyEnter})
	updated := nextModel.(Model)
	if got := len(updated.visibleTasks()); got != 0 {
		t.Fatalf("expected 0 visible tasks after confirmed delete, got %d", got)
	}
	if len(updated.tasks) != 1 {
		t.Fatalf("expected source tasks to keep one item, got %d", len(updated.tasks))
	}
	if updated.status != "" || updated.statusIsErr {
		t.Fatalf("expected delete success status to be empty, got %q (err=%v)", updated.status, updated.statusIsErr)
	}
}

func TestPriorityKeyCyclesPriorityPersistsAndKeepsSelection(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "첫 이슈", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "둘째 이슈", Priority: todo.PriorityLow, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}, nil)
	model.selected = 1
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	updated := next.(Model)

	if len(repo.saved) != 1 {
		t.Fatalf("expected save after priority update, got %d", len(repo.saved))
	}
	if updated.visibleTasks()[0].ID != "2" {
		t.Fatalf("expected reprioritized task to move to front, got %q", updated.visibleTasks()[0].ID)
	}
	if updated.selected != 0 {
		t.Fatalf("expected selection to follow updated task, got %d", updated.selected)
	}
	if updated.status != "" || updated.statusIsErr {
		t.Fatalf("expected priority success status to be empty, got %q (err=%v)", updated.status, updated.statusIsErr)
	}
}

func TestViewShowsPriorityBadgeOnNarrowAndClosedItem(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{
		ID: "1", Title: "닫힌 이슈", Priority: todo.PriorityLow, Status: todo.StatusClosed, Completed: true, Tags: []string{"docs", "ops", "backend"}, CreatedAt: now, UpdatedAt: now,
	}}, nil)
	model.width = 48
	model.height = 20

	view := ansi.Strip(model.View())
	for _, want := range []string{"L 닫힌 이슈 · 2026-04-06", "#docs", "#ops"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected narrow view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestViewShowsErrorStatus(t *testing.T) {
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, nil, nil)
	model.width = 84
	model.height = 24
	model.setStatus("저장 실패: 디스크 오류", true)

	view := ansi.Strip(model.View())

	if !strings.Contains(view, "⚠️ 오류") || !strings.Contains(view, "저장 실패: 디스크 오류") {
		t.Fatalf("expected error status to be visible, got:\n%s", view)
	}
}

func TestScrollKeepsSelectedItemVisible(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	var tasks []todo.Task
	for i := 0; i < 12; i++ {
		tasks = append(tasks, todo.Task{ID: fmt.Sprintf("%d", i+1), Title: fmt.Sprintf("이슈 %02d", i+1), Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Duration(i) * time.Minute)})
	}
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, tasks, nil)
	model.width = 84
	model.height = 20
	model.syncViewport()

	for i := 0; i < 10; i++ {
		next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model = next.(Model)
	}

	view := ansi.Strip(model.View())
	if model.scrollOffset == 0 {
		t.Fatalf("expected scroll offset to advance, got %d", model.scrollOffset)
	}
	if !strings.Contains(view, "스크롤 가능") {
		t.Fatalf("expected scroll hint in view, got:\n%s", view)
	}
	if !strings.Contains(view, "> M") {
		t.Fatalf("expected selected item to remain visible, got:\n%s", view)
	}
}

func TestFilterModalPreservesBackgroundContextOnNarrowWidth(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{ID: "1", Title: "인증", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now}}, nil)
	model.width = 52
	model.height = 18

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	updated := next.(Model)
	view := ansi.Strip(updated.View())

	for _, want := range []string{"목록 필터", "필터 입력 중", "이슈"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected narrow modal view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestSubTaskShortcutOpensComposerWithParentContext(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{{ID: "1", Title: "부모 작업", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now}}, nil)
	model.width = 84
	model.height = 24

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	updated := next.(Model)
	view := ansi.Strip(updated.View())

	if updated.composerParentID != "1" {
		t.Fatalf("expected parent context to be set, got %q", updated.composerParentID)
	}
	for _, want := range []string{"하위 이슈 추가", "부모: 부모 작업", "하위 이슈 입력 중"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected sub task composer view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestSubTaskShortcutRejectsNestedParent(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "부모", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", ParentID: "1", Title: "하위", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
	}, nil)
	model.width = 84
	model.height = 24
	model.selected = 1
	model.syncViewport()

	next, _ := model.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	updated := next.(Model)

	if updated.mode != listMode {
		t.Fatalf("expected to stay in list mode, got %v", updated.mode)
	}
	if !updated.statusIsErr || !strings.Contains(updated.status, "더 깊은 하위 이슈") {
		t.Fatalf("expected nested sub task error, got %q", updated.status)
	}
}

func TestViewRendersSubTaskHierarchyCompactIndent(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	repo := &stubRepository{path: "/tmp/todos.json"}
	model := NewModel(repo, []todo.Task{
		{ID: "1", Title: "부모", Priority: todo.PriorityHigh, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", ParentID: "1", Title: "하위 작업", Priority: todo.PriorityMedium, Status: todo.StatusOpen, CreatedAt: now, UpdatedAt: now},
	}, nil)
	model.width = 84
	model.height = 24
	view := ansi.Strip(model.View())

	for _, want := range []string{"> H 부모 · 2026-04-06", " ↳ M 하위 작업 · 2026-04-06"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected hierarchy view to contain %q, got:\n%s", want, view)
		}
	}
}
