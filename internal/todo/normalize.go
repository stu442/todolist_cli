package todo

import (
	"fmt"
	"strings"
)

func NormalizeTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "", ErrEmptyTitle
	}

	return trimmed, nil
}

func NormalizePriority(priority Priority) Priority {
	switch strings.ToLower(strings.TrimSpace(string(priority))) {
	case string(PriorityHigh):
		return PriorityHigh
	case string(PriorityLow):
		return PriorityLow
	default:
		return PriorityMedium
	}
}

func NormalizeStatus(status Status, completed bool) Status {
	switch strings.ToLower(strings.TrimSpace(string(status))) {
	case string(StatusClosed):
		return StatusClosed
	case string(StatusOpen):
		return StatusOpen
	default:
		if completed {
			return StatusClosed
		}
		return StatusOpen
	}
}

func NormalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}

	normalized := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = normalizeTag(tag)
		if tag == "" {
			continue
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		normalized = append(normalized, tag)
	}

	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

func NormalizeTask(task Task) Task {
	task.ParentID = strings.TrimSpace(task.ParentID)
	task.Priority = NormalizePriority(task.Priority)
	task.Status = NormalizeStatus(task.Status, task.Completed)
	task.Tags = NormalizeTags(task.Tags)
	task.Completed = task.Status == StatusClosed
	return task
}

func NormalizeFilter(filter Filter) (Filter, error) {
	normalized := Filter{}
	if filter.Status != nil {
		status, ok := parseFilterStatus(string(*filter.Status))
		if !ok {
			return Filter{}, fmt.Errorf("%w: 지원되지 않는 상태 값입니다: %s", ErrInvalidFilter, strings.TrimSpace(string(*filter.Status)))
		}
		normalized.Status = &status
	}
	if filter.Priority != nil {
		priority, ok := parseFilterPriority(string(*filter.Priority))
		if !ok {
			return Filter{}, fmt.Errorf("%w: 지원되지 않는 우선순위 값입니다: %s", ErrInvalidFilter, strings.TrimSpace(string(*filter.Priority)))
		}
		normalized.Priority = &priority
	}
	if filter.Tag != "" {
		tag := normalizeTag(filter.Tag)
		if tag == "" {
			return Filter{}, fmt.Errorf("%w: 태그 값을 입력하세요.", ErrInvalidFilter)
		}
		normalized.Tag = tag
	}
	return normalized, nil
}
