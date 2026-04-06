package todo

import "strings"

func (f Filter) Empty() bool {
	return f.Status == nil && f.Priority == nil && f.Tag == ""
}

func (f Filter) Summary() string {
	normalized, err := NormalizeFilter(f)
	if err != nil {
		return ""
	}

	parts := make([]string, 0, 3)
	if normalized.Status != nil {
		parts = append(parts, "status:"+string(*normalized.Status))
	}
	if normalized.Priority != nil {
		parts = append(parts, "priority:"+string(*normalized.Priority))
	}
	if normalized.Tag != "" {
		parts = append(parts, "tag:"+normalized.Tag)
	}
	return strings.Join(parts, " ")
}

func MatchesFilter(task Task, filter Filter) bool {
	normalizedFilter, err := NormalizeFilter(filter)
	if err != nil {
		return false
	}
	if normalizedFilter.Empty() {
		return true
	}

	task = NormalizeTask(task)
	if normalizedFilter.Status != nil && task.Status != *normalizedFilter.Status {
		return false
	}
	if normalizedFilter.Priority != nil && task.Priority != *normalizedFilter.Priority {
		return false
	}
	if normalizedFilter.Tag != "" && !hasTag(task.Tags, normalizedFilter.Tag) {
		return false
	}
	return true
}

func ApplyFilter(tasks []Task, filter Filter) []Task {
	sorted := SortTasks(tasks)
	normalizedFilter, err := NormalizeFilter(filter)
	if err != nil || normalizedFilter.Empty() {
		return sorted
	}

	filtered := make([]Task, 0, len(sorted))
	for _, task := range sorted {
		if MatchesFilter(task, normalizedFilter) {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

func parseFilterStatus(value string) (Status, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(StatusOpen):
		return StatusOpen, true
	case string(StatusClosed):
		return StatusClosed, true
	default:
		return "", false
	}
}

func parseFilterPriority(value string) (Priority, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(PriorityHigh):
		return PriorityHigh, true
	case string(PriorityMedium):
		return PriorityMedium, true
	case string(PriorityLow):
		return PriorityLow, true
	default:
		return "", false
	}
}
