package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"test-todo/internal/todo"
)

const (
	defaultViewWidth  = 84
	defaultViewHeight = 24
)

type repository interface {
	Save([]todo.Task) error
	Path() string
}

type guideSettingsStore interface {
	SaveShowGuide(bool) error
}

type mode int

const (
	listMode mode = iota
	inputMode
	filterMode
)

type Model struct {
	repo              repository
	settingsStore     guideSettingsStore
	tasks             []todo.Task
	selected          int
	scrollOffset      int
	input             textinput.Model
	mode              mode
	filter            todo.Filter
	showGuide         bool
	status            string
	statusIsErr       bool
	deleteConfirm     bool
	deleteTargetID    string
	composerParentID  string
	composerParentRef string
	width             int
	height            int
}

func NewModel(repo repository, tasks []todo.Task, loadErr error) Model {
	return NewModelWithSettings(repo, nil, tasks, true, loadErr)
}

func NewModelWithSettings(repo repository, settingsStore guideSettingsStore, tasks []todo.Task, showGuide bool, loadErr error) Model {
	input := textinput.New()
	configureInput(&input)
	input.Width = inputWidthFor(defaultViewWidth)

	normalized := todo.SortTasks(tasks)
	model := Model{
		repo:          repo,
		settingsStore: settingsStore,
		tasks:         normalized,
		selected:      todo.ClampSelection(0, len(normalized)),
		input:         input,
		mode:          listMode,
		showGuide:     showGuide,
		status:        "",
		width:         defaultViewWidth,
		height:        defaultViewHeight,
	}

	if loadErr != nil {
		model.status = fmt.Sprintf("불러오기 실패: %v", loadErr)
		model.statusIsErr = true
	}

	model.syncViewport()
	return model
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = inputWidthFor(msg.Width)
		m.syncViewport()
		return m, nil
	case tea.KeyMsg:
		if m.mode == inputMode || m.mode == filterMode {
			return m.updateInput(msg)
		}
		if m.deleteConfirm {
			return m.updateDeleteConfirm(msg)
		}
		return m.updateList(msg)
	}

	if m.mode == inputMode || m.mode == filterMode {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		cancelMessage := "이슈 추가를 취소했습니다."
		if m.mode == filterMode {
			cancelMessage = "필터 입력을 취소했습니다."
		}
		m.mode = listMode
		m.input.Blur()
		m.input.SetValue("")
		m.composerParentID = ""
		m.composerParentRef = ""
		configureInputForMode(&m.input, listMode)
		m.setStatus(formatStatusMessage(m.width, m.height, false, cancelMessage), false)
		m.syncViewport()
		return m, nil
	case "enter":
		input := m.input.Value()
		if m.mode == filterMode {
			filter, err := todo.ParseFilterInput(input)
			if err != nil {
				m.setStatus(formatStatusMessage(m.width, m.height, true, err.Error()), true)
				return m, nil
			}
			m.filter = filter
			m.mode = listMode
			m.input.Blur()
			m.input.SetValue("")
			m.composerParentID = ""
			m.composerParentRef = ""
			configureInputForMode(&m.input, listMode)
			m.selected = todo.ClampSelection(0, len(m.visibleTasks()))
			m.syncViewport()
			m.clearStatus()
			return m, nil
		}

		var (
			nextTasks []todo.Task
			task      todo.Task
			err       error
		)
		if m.composerParentID != "" {
			nextTasks, task, err = todo.CreateSubTask(m.tasks, m.composerParentID, input, time.Now())
		} else {
			nextTasks, task, err = todo.Create(m.tasks, input, time.Now())
		}
		if err != nil {
			m.setStatus(formatStatusMessage(m.width, m.height, true, err.Error()), true)
			return m, nil
		}

		if err := m.repo.Save(nextTasks); err != nil {
			m.setStatus(formatStatusMessage(m.width, m.height, true, fmt.Sprintf("저장 실패: %v", err)), true)
			return m, nil
		}

		m.tasks = nextTasks
		m.mode = listMode
		m.input.Blur()
		m.input.SetValue("")
		m.composerParentID = ""
		m.composerParentRef = ""
		configureInputForMode(&m.input, listMode)
		m.selectVisibleByIDOrClamp(task.ID)
		m.syncViewport()
		m.setStatus(formatCreateStatus(task), false)
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	visible := m.visibleTasks()

	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		m.selected = todo.ClampSelection(m.selected-1, len(visible))
		m.syncViewport()
	case "down", "j":
		m.selected = todo.ClampSelection(m.selected+1, len(visible))
		m.syncViewport()
	case "a", "n":
		m.mode = inputMode
		m.input.SetValue("")
		m.composerParentID = ""
		m.composerParentRef = ""
		m.input.Width = inputWidthFor(m.width)
		configureInputForMode(&m.input, inputMode)
		m.input.Focus()
		m.setStatus(formatStatusMessage(m.width, m.height, false, "새 이슈를 입력하세요. 예: `high 로그인 버그 수정 #auth #backend`"), false)
	case "s":
		if len(visible) == 0 {
			m.setStatus(formatStatusMessage(m.width, m.height, true, "하위 이슈를 추가할 부모가 없습니다."), true)
			return m, nil
		}
		parent := todo.NormalizeTask(visible[m.selected])
		if todo.IsSubTask(parent) {
			m.setStatus(formatStatusMessage(m.width, m.height, true, "sub todo 아래에는 더 깊은 하위 이슈를 만들 수 없습니다."), true)
			return m, nil
		}
		m.mode = inputMode
		m.input.SetValue("")
		m.composerParentID = parent.ID
		m.composerParentRef = parent.Title
		m.input.Width = inputWidthFor(m.width)
		configureInputForMode(&m.input, inputMode)
		m.input.Focus()
		m.setStatus(formatStatusMessage(m.width, m.height, false, fmt.Sprintf("`%s` 아래에 하위 이슈를 입력하세요.", parent.Title)), false)
	case "f":
		m.mode = filterMode
		m.input.SetValue(m.filter.Summary())
		m.input.Width = inputWidthFor(m.width)
		configureInputForMode(&m.input, filterMode)
		m.input.Focus()
		m.setStatus(formatStatusMessage(m.width, m.height, false, "필터를 입력하세요. 예: `status:open priority:high tag:auth`"), false)
	case "c":
		if m.filter.Empty() {
			m.setStatus(formatStatusMessage(m.width, m.height, true, "해제할 필터가 없습니다."), true)
			return m, nil
		}
		m.filter = todo.Filter{}
		m.selected = todo.ClampSelection(0, len(m.visibleTasks()))
		m.syncViewport()
		m.clearStatus()
	case "?":
		m.showGuide = !m.showGuide
		if m.settingsStore != nil {
			if err := m.settingsStore.SaveShowGuide(m.showGuide); err != nil {
				m.setStatus(formatStatusMessage(m.width, m.height, true, fmt.Sprintf("가이드 설정 저장 실패: %v (현재 세션에는 적용됩니다)", err)), true)
				return m, nil
			}
		}
		m.clearStatus()
	case " ", "x":
		if len(visible) == 0 {
			m.setStatus(formatStatusMessage(m.width, m.height, true, "상태를 바꿀 이슈가 없습니다."), true)
			return m, nil
		}

		selectedTask := visible[m.selected]
		sourceIndex := todo.FindByID(m.tasks, selectedTask.ID)
		nextTasks, task, err := todo.Toggle(m.tasks, sourceIndex, time.Now())
		if err != nil {
			m.setStatus(formatStatusMessage(m.width, m.height, true, err.Error()), true)
			return m, nil
		}
		if err := m.repo.Save(nextTasks); err != nil {
			m.setStatus(formatStatusMessage(m.width, m.height, true, fmt.Sprintf("저장 실패: %v", err)), true)
			return m, nil
		}

		m.tasks = nextTasks
		m.selectVisibleByIDOrClamp(task.ID)
		m.syncViewport()
		m.clearStatus()
	case "p":
		if len(visible) == 0 {
			m.setStatus(formatStatusMessage(m.width, m.height, true, "우선순위를 바꿀 이슈가 없습니다."), true)
			return m, nil
		}

		selectedTask := visible[m.selected]
		sourceIndex := todo.FindByID(m.tasks, selectedTask.ID)
		nextTasks, task, err := todo.CyclePriority(m.tasks, sourceIndex, time.Now())
		if err != nil {
			m.setStatus(formatStatusMessage(m.width, m.height, true, err.Error()), true)
			return m, nil
		}
		if err := m.repo.Save(nextTasks); err != nil {
			m.setStatus(formatStatusMessage(m.width, m.height, true, fmt.Sprintf("저장 실패: %v", err)), true)
			return m, nil
		}

		m.tasks = nextTasks
		m.selectVisibleByIDOrClamp(task.ID)
		m.syncViewport()
		m.clearStatus()
	case "d":
		if len(visible) == 0 {
			m.setStatus(formatStatusMessage(m.width, m.height, true, "삭제할 이슈가 없습니다."), true)
			return m, nil
		}

		m.deleteConfirm = true
		m.deleteTargetID = visible[m.selected].ID
		m.clearStatus()
	}

	return m, nil
}

func (m Model) updateDeleteConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc", "c":
		m.cancelDeleteConfirm()
		return m, nil
	case "enter", "d", "y":
		if err := m.confirmDelete(); err != nil {
			m.cancelDeleteConfirm()
			m.setStatus(formatStatusMessage(m.width, m.height, true, err.Error()), true)
			return m, nil
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) setStatus(message string, isErr bool) {
	m.status = message
	m.statusIsErr = isErr
}

func (m *Model) clearStatus() {
	m.status = ""
	m.statusIsErr = false
}

func (m *Model) cancelDeleteConfirm() {
	m.deleteConfirm = false
	m.deleteTargetID = ""
	m.syncViewport()
}

func (m *Model) confirmDelete() error {
	target, ok := m.pendingDeleteTask()
	if !ok {
		return todo.ErrInvalidSelection
	}

	nextTasks, _, _, err := todo.DeleteTaskByID(m.tasks, target.ID)
	if err != nil {
		return err
	}
	if err := m.repo.Save(nextTasks); err != nil {
		return fmt.Errorf("저장 실패: %v", err)
	}

	m.tasks = nextTasks
	m.selected = todo.ClampSelection(m.selected, len(m.visibleTasks()))
	m.cancelDeleteConfirm()
	m.clearStatus()
	return nil
}

func (m Model) pendingDeleteTask() (todo.Task, bool) {
	if !m.deleteConfirm || m.deleteTargetID == "" {
		return todo.Task{}, false
	}

	visible := m.visibleTasks()
	index := todo.FindByID(visible, m.deleteTargetID)
	if index >= 0 {
		return visible[index], true
	}

	index = todo.FindByID(m.tasks, m.deleteTargetID)
	if index >= 0 {
		return m.tasks[index], true
	}

	return todo.Task{}, false
}

func (m Model) visibleTasks() []todo.Task {
	return todo.ApplyFilter(m.tasks, m.filter)
}

func (m *Model) selectVisibleByIDOrClamp(id string) {
	visible := m.visibleTasks()
	if index := todo.FindByID(visible, id); index >= 0 {
		m.selected = index
		return
	}
	m.selected = todo.ClampSelection(m.selected, len(visible))
}

func (m *Model) syncViewport() {
	theme := newViewTheme(m.width, m.height)
	visibleLen := len(m.visibleTasks())
	m.selected = todo.ClampSelection(m.selected, visibleLen)
	viewport := theme.listViewport
	if visibleLen <= viewport {
		m.scrollOffset = 0
		return
	}

	maxOffset := visibleLen - viewport
	if m.scrollOffset > maxOffset {
		m.scrollOffset = maxOffset
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
	if m.selected < m.scrollOffset {
		m.scrollOffset = m.selected
	}
	if m.selected >= m.scrollOffset+viewport {
		m.scrollOffset = m.selected - viewport + 1
	}
	if m.scrollOffset > maxOffset {
		m.scrollOffset = maxOffset
	}
}

func (m Model) viewportRange(theme viewTheme, total int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	viewport := theme.listViewport
	if viewport <= 0 || viewport > total {
		viewport = total
	}
	start := m.scrollOffset
	if start > total-viewport {
		start = total - viewport
	}
	if start < 0 {
		start = 0
	}
	end := start + viewport
	if end > total {
		end = total
	}
	return start, end
}

func configureInput(input *textinput.Model) {
	input.CharLimit = 120
	input.PromptStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("111"))
	input.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	configureInputForMode(input, inputMode)
}

func configureInputForMode(input *textinput.Model, mode mode) {
	input.Prompt = "> "
	if mode == filterMode {
		input.Placeholder = "예: status:open priority:high tag:auth"
		input.Prompt = "filter> "
		return
	}
	input.Placeholder = "예: high 로그인 버그 수정 #auth #backend"
}
