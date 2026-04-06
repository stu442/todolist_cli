package todo

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

func NewTask(input string, now time.Time) (Task, error) {
	parsed, err := ParseQuickAdd(input)
	if err != nil {
		return Task{}, err
	}

	return Task{
		ID:        newID(now),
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

	next := append(append([]Task(nil), tasks...), task)
	next = SortTasks(next)
	return next, task, nil
}

func Toggle(tasks []Task, index int, now time.Time) ([]Task, Task, error) {
	if index < 0 || index >= len(tasks) {
		return nil, Task{}, ErrInvalidSelection
	}

	next := append([]Task(nil), tasks...)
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
	if index < 0 || index >= len(tasks) {
		return nil, Task{}, ErrInvalidSelection
	}

	next := append([]Task(nil), tasks...)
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
	if index < 0 || index >= len(tasks) {
		return nil, 0, Task{}, ErrInvalidSelection
	}

	deleted := tasks[index]
	next := append([]Task(nil), tasks[:index]...)
	next = append(next, tasks[index+1:]...)
	next = SortTasks(next)

	return next, ClampSelection(index, len(next)), deleted, nil
}

func newID(now time.Time) string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err == nil {
		return hex.EncodeToString(raw[:])
	}

	return fmt.Sprintf("%d", now.UnixNano())
}
