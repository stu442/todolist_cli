package todo

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

func NewTask(input string, now time.Time) (Task, error) {
	return NewSubTask("", input, now)
}

func NewSubTask(parentID string, input string, now time.Time) (Task, error) {
	parsed, err := ParseQuickAdd(input)
	if err != nil {
		return Task{}, err
	}

	return Task{
		ID:        newID(now),
		ParentID:  parentID,
		Title:     parsed.Title,
		Priority:  parsed.Priority,
		Status:    StatusOpen,
		Tags:      parsed.Tags,
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func Create(tasks []Task, input string, now time.Time) ([]Task, Task, error) {
	task, err := NewTask(input, now)
	if err != nil {
		return nil, Task{}, err
	}

	next := append(append([]Task(nil), NormalizeCollection(tasks)...), task)
	next = SortTasks(next)
	return next, task, nil
}

func CreateSubTask(tasks []Task, parentID string, input string, now time.Time) ([]Task, Task, error) {
	normalized := NormalizeCollection(tasks)
	parentIndex := FindByID(normalized, parentID)
	if parentIndex < 0 || IsSubTask(normalized[parentIndex]) {
		return nil, Task{}, ErrInvalidSelection
	}

	task, err := NewSubTask(parentID, input, now)
	if err != nil {
		return nil, Task{}, err
	}

	next := append(append([]Task(nil), normalized...), task)
	next = SortTasks(next)
	return next, task, nil
}

func Toggle(tasks []Task, index int, now time.Time) ([]Task, Task, error) {
	normalized := NormalizeCollection(tasks)
	if index < 0 || index >= len(normalized) {
		return nil, Task{}, ErrInvalidSelection
	}

	next := append([]Task(nil), normalized...)
	next[index] = NormalizeTask(next[index])
	updatedID := next[index].ID
	if next[index].Status == StatusClosed {
		next[index].Status = StatusOpen
	} else {
		next[index].Status = StatusClosed
	}
	next[index].Completed = next[index].Status == StatusClosed
	next[index].UpdatedAt = now

	next = SortTasks(next)
	updatedIndex := FindByID(next, updatedID)
	if updatedIndex < 0 {
		return nil, Task{}, ErrInvalidSelection
	}

	return next, next[updatedIndex], nil
}

func CyclePriority(tasks []Task, index int, now time.Time) ([]Task, Task, error) {
	normalized := NormalizeCollection(tasks)
	if index < 0 || index >= len(normalized) {
		return nil, Task{}, ErrInvalidSelection
	}

	next := append([]Task(nil), normalized...)
	next[index] = NormalizeTask(next[index])
	updatedID := next[index].ID
	next[index].Priority = nextPriority(next[index].Priority)
	next[index].UpdatedAt = now

	next = SortTasks(next)
	updatedIndex := FindByID(next, updatedID)
	if updatedIndex < 0 {
		return nil, Task{}, ErrInvalidSelection
	}

	return next, next[updatedIndex], nil
}

func Delete(tasks []Task, index int) ([]Task, int, Task, error) {
	normalized := NormalizeCollection(tasks)
	if index < 0 || index >= len(normalized) {
		return nil, 0, Task{}, ErrInvalidSelection
	}

	deleted := normalized[index]
	deleteIDs := map[string]struct{}{deleted.ID: {}}
	if !IsSubTask(deleted) {
		for _, task := range normalized {
			if task.ParentID == deleted.ID {
				deleteIDs[task.ID] = struct{}{}
			}
		}
	}

	next := make([]Task, 0, len(normalized))
	for _, task := range normalized {
		if _, remove := deleteIDs[task.ID]; remove {
			continue
		}
		next = append(next, task)
	}

	selectionIndex := index
	for _, task := range normalized[:index] {
		if _, remove := deleteIDs[task.ID]; remove {
			selectionIndex--
		}
	}
	if selectionIndex < 0 {
		selectionIndex = 0
	}

	next = SortTasks(next)
	return next, ClampSelection(selectionIndex, len(next)), deleted, nil
}

func newID(now time.Time) string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err == nil {
		return hex.EncodeToString(raw[:])
	}

	return fmt.Sprintf("%d", now.UnixNano())
}
