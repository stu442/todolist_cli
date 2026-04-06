package todo

import "sort"

func SortTasks(tasks []Task) []Task {
	next := append([]Task(nil), tasks...)
	for i := range next {
		next[i] = NormalizeTask(next[i])
	}

	sort.SliceStable(next, func(i, j int) bool {
		left := next[i]
		right := next[j]

		if left.Status != right.Status {
			return left.Status == StatusOpen
		}
		if priorityRank(left.Priority) != priorityRank(right.Priority) {
			return priorityRank(left.Priority) < priorityRank(right.Priority)
		}
		if !left.UpdatedAt.Equal(right.UpdatedAt) {
			return left.UpdatedAt.After(right.UpdatedAt)
		}
		if !left.CreatedAt.Equal(right.CreatedAt) {
			return left.CreatedAt.After(right.CreatedAt)
		}
		return left.ID < right.ID
	})

	return next
}

func FindByID(tasks []Task, id string) int {
	for i, task := range tasks {
		if task.ID == id {
			return i
		}
	}
	return -1
}

func ClampSelection(index, length int) int {
	switch {
	case length <= 0:
		return 0
	case index < 0:
		return 0
	case index >= length:
		return length - 1
	default:
		return index
	}
}

func priorityRank(priority Priority) int {
	switch NormalizePriority(priority) {
	case PriorityHigh:
		return 0
	case PriorityMedium:
		return 1
	default:
		return 2
	}
}

func nextPriority(priority Priority) Priority {
	switch NormalizePriority(priority) {
	case PriorityHigh:
		return PriorityMedium
	case PriorityMedium:
		return PriorityLow
	default:
		return PriorityHigh
	}
}

func PriorityLabel(priority Priority) string {
	switch NormalizePriority(priority) {
	case PriorityHigh:
		return "높음"
	case PriorityLow:
		return "낮음"
	default:
		return "보통"
	}
}

func StatusLabel(status Status) string {
	if NormalizeStatus(status, false) == StatusClosed {
		return "닫힘"
	}
	return "열림"
}
