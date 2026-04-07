package todo

import "sort"

func NormalizeCollection(tasks []Task) []Task {
	normalized := append([]Task(nil), tasks...)
	for i := range normalized {
		normalized[i] = NormalizeTask(normalized[i])
	}

	byID := make(map[string]Task, len(normalized))
	for _, task := range normalized {
		byID[task.ID] = task
	}

	for i := range normalized {
		parentID := normalized[i].ParentID
		if parentID == "" {
			continue
		}
		parent, ok := byID[parentID]
		if !ok || parent.ParentID != "" || parent.ID == normalized[i].ID {
			normalized[i].ParentID = ""
		}
	}

	return normalized
}

func IsSubTask(task Task) bool {
	return NormalizeTask(task).ParentID != ""
}

func VisibleTasks(tasks []Task) []Task {
	normalized := NormalizeCollection(tasks)
	if len(normalized) == 0 {
		return nil
	}

	childrenByParent := make(map[string][]Task)
	roots := make([]Task, 0, len(normalized))
	for _, task := range normalized {
		if task.ParentID == "" {
			roots = append(roots, task)
			continue
		}
		childrenByParent[task.ParentID] = append(childrenByParent[task.ParentID], task)
	}

	sortTasksFlat(roots)
	visible := make([]Task, 0, len(normalized))
	for _, root := range roots {
		visible = append(visible, root)
		children := childrenByParent[root.ID]
		sortTasksFlat(children)
		visible = append(visible, children...)
	}

	return visible
}

func ChildTasks(tasks []Task, parentID string) []Task {
	normalized := NormalizeCollection(tasks)
	children := make([]Task, 0)
	for _, task := range normalized {
		if task.ParentID == parentID {
			children = append(children, task)
		}
	}
	sortTasksFlat(children)
	return children
}

func DeleteTaskByID(tasks []Task, id string) ([]Task, int, Task, error) {
	normalized := NormalizeCollection(tasks)
	index := FindByID(normalized, id)
	if index < 0 {
		return nil, 0, Task{}, ErrInvalidSelection
	}
	return Delete(normalized, index)
}

func sortTasksFlat(tasks []Task) {
	sort.SliceStable(tasks, func(i, j int) bool {
		left := tasks[i]
		right := tasks[j]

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
}
