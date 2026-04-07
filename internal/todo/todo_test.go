package todo

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestCreateNormalizesTitleAndAppliesDefaultPriority(t *testing.T) {
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)

	tasks, task, err := Create(nil, "  장보기  ", now)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	if task.Title != "장보기" {
		t.Fatalf("expected normalized title, got %q", task.Title)
	}

	if task.Priority != PriorityMedium {
		t.Fatalf("expected default priority medium, got %q", task.Priority)
	}

	if task.Status != StatusOpen {
		t.Fatalf("expected new task to be open, got %q", task.Status)
	}

	if len(task.Tags) != 0 {
		t.Fatalf("expected no tags by default, got %v", task.Tags)
	}
}

func TestCreateParsesQuickAddPriorityAndTags(t *testing.T) {
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)

	_, task, err := Create(nil, "p1 로그인 버그 수정 #Auth #backend", now)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if task.Title != "로그인 버그 수정" {
		t.Fatalf("expected parsed title, got %q", task.Title)
	}
	if task.Priority != PriorityHigh {
		t.Fatalf("expected high priority, got %q", task.Priority)
	}
	if !reflect.DeepEqual(task.Tags, []string{"auth", "backend"}) {
		t.Fatalf("expected normalized tags, got %v", task.Tags)
	}
}

func TestParseQuickAddPreservesUnknownPrefix(t *testing.T) {
	parsed, err := ParseQuickAdd("urgent 로그인 버그 수정")
	if err != nil {
		t.Fatalf("ParseQuickAdd returned error: %v", err)
	}

	if parsed.Title != "urgent 로그인 버그 수정" {
		t.Fatalf("expected unknown prefix to remain in title, got %q", parsed.Title)
	}
	if parsed.Priority != PriorityMedium {
		t.Fatalf("expected default priority medium, got %q", parsed.Priority)
	}
}

func TestParseQuickAddNormalizesTagsAndPreservesOrder(t *testing.T) {
	parsed, err := ParseQuickAdd("high 알림 수정 #Bug #bug #UI #ui #백엔드")
	if err != nil {
		t.Fatalf("ParseQuickAdd returned error: %v", err)
	}

	if parsed.Title != "알림 수정" {
		t.Fatalf("expected stripped title, got %q", parsed.Title)
	}

	want := []string{"bug", "ui", "백엔드"}
	if !reflect.DeepEqual(parsed.Tags, want) {
		t.Fatalf("expected tags %v, got %v", want, parsed.Tags)
	}
}

func TestNormalizeTagsDropsInvalidAndFormatsConsistently(t *testing.T) {
	got := NormalizeTags([]string{"#Auth", " auth ", "", "#", "#backend!", "#백엔드", "#Auth"})
	want := []string{"auth", "backend", "백엔드"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected normalized tags %v, got %v", want, got)
	}
}

func TestCreateRejectsTagOnlyInput(t *testing.T) {
	_, _, err := Create(nil, "#auth #backend", time.Now())
	if err != ErrEmptyTitle {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	_, _, err := Create(nil, "   ", time.Now())
	if err != ErrEmptyTitle {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}
}

func TestToggleUpdatesStatusAndSorts(t *testing.T) {
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "1", Title: "보통", Priority: PriorityMedium, Status: StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "높음", Priority: PriorityHigh, Status: StatusOpen, CreatedAt: now, UpdatedAt: now},
	}

	next, task, err := Toggle(tasks, 1, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Toggle returned error: %v", err)
	}

	if task.Status != StatusClosed || !task.Completed {
		t.Fatalf("expected task to become closed, got %#v", task)
	}

	if next[0].ID != "1" {
		t.Fatalf("expected remaining open task to sort first, got first ID %q", next[0].ID)
	}
}

func TestSortTasksPrioritizesOpenHighThenRecent(t *testing.T) {
	now := time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "1", Title: "닫힘 높음", Priority: PriorityHigh, Status: StatusClosed, CreatedAt: now, UpdatedAt: now.Add(3 * time.Minute)},
		{ID: "2", Title: "열림 보통", Priority: PriorityMedium, Status: StatusOpen, CreatedAt: now, UpdatedAt: now.Add(2 * time.Minute)},
		{ID: "3", Title: "열림 높음", Priority: PriorityHigh, Status: StatusOpen, CreatedAt: now, UpdatedAt: now.Add(1 * time.Minute)},
	}

	sorted := SortTasks(tasks)
	got := []string{sorted[0].ID, sorted[1].ID, sorted[2].ID}
	want := []string{"3", "2", "1"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected order %v, got %v", want, got)
		}
	}
}

func TestDeleteClampsSelection(t *testing.T) {
	tasks := []Task{
		{ID: "1", Title: "하나"},
		{ID: "2", Title: "둘"},
	}

	next, selected, deleted, err := Delete(tasks, 1)
	if err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	if len(next) != 1 {
		t.Fatalf("expected 1 task after delete, got %d", len(next))
	}

	if selected != 0 {
		t.Fatalf("expected selection to clamp to 0, got %d", selected)
	}

	if deleted.ID != "2" {
		t.Fatalf("expected deleted task to be task 2, got %q", deleted.ID)
	}
}

func TestCreateSubTaskAssignsParentAndGroupsBelowParent(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	root := Task{ID: "root", Title: "부모", Priority: PriorityHigh, Status: StatusOpen, CreatedAt: now, UpdatedAt: now}
	other := Task{ID: "other", Title: "다른 루트", Priority: PriorityLow, Status: StatusOpen, CreatedAt: now, UpdatedAt: now}

	next, task, err := CreateSubTask([]Task{other, root}, "root", "하위 작업 #Auth", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("CreateSubTask returned error: %v", err)
	}
	if task.ParentID != "root" {
		t.Fatalf("expected parent id root, got %q", task.ParentID)
	}
	if len(next) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(next))
	}
	got := []string{next[0].ID, next[1].ID, next[2].ID}
	want := []string{"root", task.ID, "other"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected grouped order %v, got %v", want, got)
	}
}

func TestCreateSubTaskRejectsSubTaskParent(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "root", Title: "부모", CreatedAt: now, UpdatedAt: now},
		{ID: "child", ParentID: "root", Title: "자식", CreatedAt: now, UpdatedAt: now},
	}

	if _, _, err := CreateSubTask(tasks, "child", "손자", now); err != ErrInvalidSelection {
		t.Fatalf("expected ErrInvalidSelection, got %v", err)
	}
}

func TestDeleteParentCascadesToChildren(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "parent", Title: "부모", CreatedAt: now, UpdatedAt: now},
		{ID: "child-1", ParentID: "parent", Title: "자식1", CreatedAt: now, UpdatedAt: now},
		{ID: "child-2", ParentID: "parent", Title: "자식2", CreatedAt: now, UpdatedAt: now},
		{ID: "other", Title: "다른 항목", CreatedAt: now, UpdatedAt: now},
	}

	next, _, deleted, err := Delete(tasks, 0)
	if err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if deleted.ID != "parent" {
		t.Fatalf("expected parent to be deleted, got %q", deleted.ID)
	}
	if len(next) != 1 || next[0].ID != "other" {
		t.Fatalf("expected cascade delete to leave only other task, got %#v", next)
	}
}

func TestToggleSubTaskUpdatesOnlySelectedItem(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "parent", Title: "부모", Status: StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "child", ParentID: "parent", Title: "자식", Status: StatusOpen, CreatedAt: now, UpdatedAt: now},
	}

	next, updated, err := Toggle(tasks, 1, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Toggle returned error: %v", err)
	}
	if updated.ID != "child" || updated.Status != StatusClosed {
		t.Fatalf("expected child to be closed, got %#v", updated)
	}
	parentIndex := FindByID(next, "parent")
	if parentIndex < 0 || next[parentIndex].Status != StatusOpen {
		t.Fatalf("expected parent to remain open, got %#v", next)
	}
}

func TestNormalizeCollectionPromotesOrphanSubTaskToRoot(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	normalized := NormalizeCollection([]Task{{ID: "child", ParentID: "missing", Title: "고아", CreatedAt: now, UpdatedAt: now}})
	if len(normalized) != 1 {
		t.Fatalf("expected 1 task, got %d", len(normalized))
	}
	if normalized[0].ParentID != "" {
		t.Fatalf("expected orphan task to become root, got parent %q", normalized[0].ParentID)
	}
}

func TestCyclePriorityCyclesAndResorts(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "1", Title: "보통", Priority: PriorityMedium, Status: StatusOpen, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "낮음", Priority: PriorityLow, Status: StatusOpen, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
	}

	next, updated, err := CyclePriority(tasks, 1, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("CyclePriority returned error: %v", err)
	}

	if updated.Priority != PriorityHigh {
		t.Fatalf("expected low to cycle to high, got %q", updated.Priority)
	}
	if !updated.UpdatedAt.Equal(now.Add(2 * time.Minute)) {
		t.Fatalf("expected UpdatedAt to change, got %v", updated.UpdatedAt)
	}
	if next[0].ID != "2" {
		t.Fatalf("expected reprioritized task to sort first, got %q", next[0].ID)
	}
}

func TestCyclePriorityRejectsInvalidSelection(t *testing.T) {
	_, _, err := CyclePriority(nil, 0, time.Now())
	if err != ErrInvalidSelection {
		t.Fatalf("expected ErrInvalidSelection, got %v", err)
	}
}

func TestParseFilterInputParsesAndNormalizesValues(t *testing.T) {
	filter, err := ParseFilterInput("status:open priority:high tag:#Auth")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}

	if filter.Status == nil || *filter.Status != StatusOpen {
		t.Fatalf("expected open status, got %#v", filter.Status)
	}
	if filter.Priority == nil || *filter.Priority != PriorityHigh {
		t.Fatalf("expected high priority, got %#v", filter.Priority)
	}
	if filter.Tag != "auth" {
		t.Fatalf("expected normalized tag auth, got %q", filter.Tag)
	}
}

func TestParseFilterInputKeepsLastDuplicateField(t *testing.T) {
	filter, err := ParseFilterInput("status:closed status:open priority:low priority:high")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}

	if filter.Status == nil || *filter.Status != StatusOpen {
		t.Fatalf("expected last status to win, got %#v", filter.Status)
	}
	if filter.Priority == nil || *filter.Priority != PriorityHigh {
		t.Fatalf("expected last priority to win, got %#v", filter.Priority)
	}
}

func TestParseFilterInputRejectsUnknownKey(t *testing.T) {
	_, err := ParseFilterInput("owner:minsu")
	if err == nil {
		t.Fatal("expected error for unknown key")
	}
	if !errors.Is(err, ErrInvalidFilter) {
		t.Fatalf("expected ErrInvalidFilter, got %v", err)
	}
}

func TestParseFilterInputRejectsInvalidValue(t *testing.T) {
	_, err := ParseFilterInput("priority:urgent")
	if err == nil {
		t.Fatal("expected error for invalid priority")
	}
	if !errors.Is(err, ErrInvalidFilter) {
		t.Fatalf("expected ErrInvalidFilter, got %v", err)
	}
}

func TestApplyFilterUsesAndMatchingAcrossFields(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	filter, err := ParseFilterInput("status:open priority:high tag:#Auth")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}

	tasks := []Task{
		{ID: "1", Title: "인증 버그", Priority: PriorityHigh, Status: StatusOpen, Tags: []string{"auth", "backend"}, CreatedAt: now, UpdatedAt: now},
		{ID: "2", Title: "문서", Priority: PriorityHigh, Status: StatusOpen, Tags: []string{"docs"}, CreatedAt: now, UpdatedAt: now.Add(time.Minute)},
		{ID: "3", Title: "닫힌 인증", Priority: PriorityHigh, Status: StatusClosed, Tags: []string{"auth"}, CreatedAt: now, UpdatedAt: now.Add(2 * time.Minute)},
	}

	filtered := ApplyFilter(tasks, filter)
	if len(filtered) != 1 {
		t.Fatalf("expected 1 filtered task, got %d", len(filtered))
	}
	if filtered[0].ID != "1" {
		t.Fatalf("expected task 1 to match, got %q", filtered[0].ID)
	}
}

func TestApplyFilterReturnsEmptyWhenNoMatch(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	filter, err := ParseFilterInput("tag:mobile")
	if err != nil {
		t.Fatalf("ParseFilterInput returned error: %v", err)
	}

	filtered := ApplyFilter([]Task{{ID: "1", Title: "인증", Tags: []string{"auth"}, Priority: PriorityHigh, Status: StatusOpen, CreatedAt: now, UpdatedAt: now}}, filter)
	if len(filtered) != 0 {
		t.Fatalf("expected no filtered tasks, got %d", len(filtered))
	}
}

func TestFilterSummaryNormalizesDisplayedValues(t *testing.T) {
	filter := Filter{
		Status:   ptrStatus(Status(" open ")),
		Priority: ptrPriority(Priority(" HIGH ")),
		Tag:      "#Auth",
	}

	if got := filter.Summary(); got != "status:open priority:high tag:auth" {
		t.Fatalf("expected normalized summary, got %q", got)
	}
}

func TestPriorityAndStatusLabelNormalizeValues(t *testing.T) {
	if got := PriorityLabel(Priority("HIGH")); got != "높음" {
		t.Fatalf("expected normalized high label, got %q", got)
	}
	if got := StatusLabel(Status("closed")); got != "닫힘" {
		t.Fatalf("expected normalized closed label, got %q", got)
	}
}

func TestCyclePriorityFollowsHighMediumLowSequence(t *testing.T) {
	now := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	tasks := []Task{{ID: "1", Title: "작업", Priority: PriorityHigh, Status: StatusOpen, CreatedAt: now, UpdatedAt: now}}

	var err error
	var updated Task
	for _, want := range []Priority{PriorityMedium, PriorityLow, PriorityHigh} {
		tasks, updated, err = CyclePriority(tasks, 0, now)
		if err != nil {
			t.Fatalf("CyclePriority returned error: %v", err)
		}
		if updated.Priority != want {
			t.Fatalf("expected priority %q, got %q", want, updated.Priority)
		}
	}
}

func ptrStatus(value Status) *Status {
	return &value
}

func ptrPriority(value Priority) *Priority {
	return &value
}
