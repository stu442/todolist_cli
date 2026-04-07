package todo

import (
	"errors"
	"time"
)

const (
	AppDirName       = "go-tui-todo"
	DataFileName     = "todos.json"
	SettingsFileName = "settings.json"
)

type Priority string

type Status string

const (
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"

	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

var (
	ErrEmptyTitle       = errors.New("이슈 제목을 입력하세요.")
	ErrInvalidSelection = errors.New("선택한 이슈를 찾을 수 없습니다.")
	ErrInvalidFilter    = errors.New("유효한 필터를 입력하세요.")
)

type Task struct {
	ID        string    `json:"id"`
	ParentID  string    `json:"parentId,omitempty"`
	Title     string    `json:"title"`
	Priority  Priority  `json:"priority,omitempty"`
	Status    Status    `json:"status,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	Completed bool      `json:"completed,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ParsedInput struct {
	Title    string
	Priority Priority
	Tags     []string
}

type Filter struct {
	Status   *Status
	Priority *Priority
	Tag      string
}
