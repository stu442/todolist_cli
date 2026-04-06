package todo

import (
	"fmt"
	"strings"
)

func ParseQuickAdd(input string) (ParsedInput, error) {
	title, err := NormalizeTitle(input)
	if err != nil {
		return ParsedInput{}, err
	}

	priority := PriorityMedium
	patterns := []struct {
		prefix   string
		priority Priority
	}{
		{"[high]", PriorityHigh},
		{"[medium]", PriorityMedium},
		{"[low]", PriorityLow},
		{"우선순위 높음:", PriorityHigh},
		{"우선순위 보통:", PriorityMedium},
		{"우선순위 낮음:", PriorityLow},
		{"high ", PriorityHigh},
		{"medium ", PriorityMedium},
		{"low ", PriorityLow},
		{"p1 ", PriorityHigh},
		{"p2 ", PriorityMedium},
		{"p3 ", PriorityLow},
	}

	lowered := strings.ToLower(title)
	for _, pattern := range patterns {
		if strings.HasPrefix(lowered, pattern.prefix) {
			priority = pattern.priority
			title = strings.TrimSpace(title[len(pattern.prefix):])
			break
		}
	}

	var titleParts []string
	var tags []string
	for _, field := range strings.Fields(title) {
		if strings.HasPrefix(field, "#") {
			tags = append(tags, field)
			continue
		}
		titleParts = append(titleParts, field)
	}

	normalizedTitle, err := NormalizeTitle(strings.Join(titleParts, " "))
	if err != nil {
		return ParsedInput{}, err
	}

	return ParsedInput{
		Title:    normalizedTitle,
		Priority: priority,
		Tags:     NormalizeTags(tags),
	}, nil
}

func ParseFilterInput(input string) (Filter, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return Filter{}, nil
	}

	filter := Filter{}
	for _, field := range strings.Fields(trimmed) {
		parts := strings.SplitN(field, ":", 2)
		if len(parts) != 2 {
			return Filter{}, fmt.Errorf("%w: `key:value` 형식으로 입력하세요.", ErrInvalidFilter)
		}

		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])
		if value == "" {
			return Filter{}, fmt.Errorf("%w: `%s` 값을 입력하세요.", ErrInvalidFilter, key)
		}

		switch key {
		case "status":
			status, ok := parseFilterStatus(value)
			if !ok {
				return Filter{}, fmt.Errorf("%w: 지원되지 않는 상태 값입니다: %s", ErrInvalidFilter, value)
			}
			filter.Status = &status
		case "priority":
			priority, ok := parseFilterPriority(value)
			if !ok {
				return Filter{}, fmt.Errorf("%w: 지원되지 않는 우선순위 값입니다: %s", ErrInvalidFilter, value)
			}
			filter.Priority = &priority
		case "tag":
			tag := normalizeTag(value)
			if tag == "" {
				return Filter{}, fmt.Errorf("%w: 태그 값을 입력하세요.", ErrInvalidFilter)
			}
			filter.Tag = tag
		default:
			return Filter{}, fmt.Errorf("%w: 지원되지 않는 필터 키입니다: %s", ErrInvalidFilter, key)
		}
	}

	return NormalizeFilter(filter)
}
