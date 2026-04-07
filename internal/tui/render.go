package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"test-todo/internal/todo"
)

func (m Model) View() string {
	theme := newViewTheme(m.width, m.height)
	sections := make([]string, 0, 4)
	for _, section := range []string{
		m.renderSummary(theme),
		m.renderList(theme),
		m.renderStatus(theme),
		m.renderHelp(theme),
	} {
		if strings.TrimSpace(section) != "" {
			sections = append(sections, section)
		}
	}

	base := theme.screen.Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
	if m.mode == inputMode || m.mode == filterMode {
		return overlayModal(base, m.renderComposer(theme), theme.width)
	}
	if m.deleteConfirm {
		return overlayModal(base, m.renderDeleteConfirm(theme), theme.width)
	}
	return base
}

func (m Model) renderHeader(theme viewTheme) string {
	title := "Go TUI Issue Tracker"
	subtitle := "목록 중심의 미니멀 이슈 트래커"
	if theme.cramped {
		subtitle = "미니멀 이슈 트래커"
	}

	return theme.headerBox.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		theme.headerTitle.Render(title),
		theme.headerSubtitle.Render(subtitle),
	))
}

func (m Model) renderSummary(theme viewTheme) string {
	total := len(m.tasks)
	visible := m.visibleTasks()
	visibleCount := len(visible)
	openCount := 0
	closedCount := 0
	for _, task := range visible {
		task = todo.NormalizeTask(task)
		if task.Status == todo.StatusClosed {
			closedCount++
		} else {
			openCount++
		}
	}

	summary := lipgloss.JoinHorizontal(
		lipgloss.Top,
		theme.summaryAccentBadge.Render(summaryBadgeLabel("전체", total, theme, "📋")),
		"  ",
		theme.summaryBadge.Render(summaryBadgeLabel("보임", visibleCount, theme, "👀")),
		"  ",
		theme.summaryBadge.Render(summaryBadgeLabel("열림", openCount, theme, "🌿")),
		"  ",
		theme.summaryDoneBadge.Render(summaryBadgeLabel("닫힘", closedCount, theme, "🌙")),
	)
	if theme.cramped {
		summary = fmt.Sprintf("%d개 · 열림 %d · 닫힘 %d", visibleCount, openCount, closedCount)
	}

	lines := []string{summary}
	if !m.filter.Empty() {
		lines = append(lines, theme.summaryMuted.Render(shortenMiddle(withEmoji("필터", theme, "🔎")+fmt.Sprintf(" %s · %d/%d", m.filter.Summary(), visibleCount, total), theme.contentWidth)))
	}
	if m.mode == inputMode {
		label := "입력 중"
		if m.composerParentID != "" {
			label = "하위 이슈 입력 중"
		}
		lines = append(lines, theme.summaryMuted.Render(modeSummaryLabel(label, theme, "✍️")))
	}
	if m.mode == filterMode {
		lines = append(lines, theme.summaryMuted.Render(modeSummaryLabel("필터 입력 중", theme, "🧪")))
	}
	if m.deleteConfirm {
		lines = append(lines, theme.summaryMuted.Render(modeSummaryLabel("삭제 확인 중", theme, "🗑️")))
	}

	return theme.summaryBox.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

func (m Model) renderComposer(theme viewTheme) string {
	title := withEmoji("새 이슈 추가", theme, "✨")
	help := "예: high 로그인 버그 수정 #auth #backend  ·  enter 저장 ✨  ·  esc 취소"
	context := ""
	if m.composerParentID != "" {
		title = withEmoji("하위 이슈 추가", theme, "↳")
		context = fmt.Sprintf("부모: %s", shortenMiddle(m.composerParentRef, theme.cardWidth-8))
	}
	if m.mode == filterMode {
		context = ""
		title = withEmoji("목록 필터", theme, "🔎")
		help = "예: status:open priority:high tag:auth  ·  enter 적용 🔎  ·  esc 취소"
	}
	if theme.compact {
		if m.mode == filterMode {
			help = "status:open tag:auth  ·  enter 적용  ·  esc 취소"
		} else {
			help = "high 로그인 버그 수정 #auth  ·  enter 저장  ·  esc 취소"
		}
	}
	if theme.cramped {
		if m.mode == filterMode {
			help = "status:open tag:auth  ·  enter"
		} else {
			help = "high 로그인 버그 수정 #auth  ·  enter"
		}
	}

	parts := []string{theme.composerTitle.Render(title)}
	if context != "" {
		parts = append(parts, theme.composerHelp.Render(context))
	}
	parts = append(parts, m.input.View(), theme.composerHelp.Render(help))

	return theme.composerBox.Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func (m Model) renderDeleteConfirm(theme viewTheme) string {
	title := withEmoji("삭제 확인", theme, "🗑️")
	body := "삭제할 이슈를 찾을 수 없습니다. esc로 돌아가세요."
	if task, ok := m.pendingDeleteTask(); ok {
		body = fmt.Sprintf("이 이슈를 삭제할까요?\n%s", shortenMiddle(task.Title, theme.cardWidth-6))
		if !todo.IsSubTask(task) {
			children := todo.ChildTasks(m.tasks, task.ID)
			if len(children) > 0 {
				body += fmt.Sprintf("\n연결된 하위 이슈 %d개도 함께 삭제됩니다.", len(children))
			}
		}
	}
	help := "enter 삭제  ·  esc 취소"
	if theme.compact {
		help = "enter 삭제  ·  esc 취소"
	}
	if theme.cramped {
		help = "enter 삭제"
	}

	return theme.composerBox.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		theme.composerTitle.Render(title),
		theme.statusMessage.Render(body),
		theme.composerHelp.Render(help),
	))
}

func (m Model) renderList(theme viewTheme) string {
	visible := m.visibleTasks()
	headerText := "이슈"
	if !m.filter.Empty() {
		headerText = fmt.Sprintf("이슈 · 필터 결과 %d/%d", len(visible), len(m.tasks))
	}
	header := theme.listHeading.Render(headerText)

	if len(m.tasks) == 0 {
		empty := theme.emptyStateBox.Render(lipgloss.JoinVertical(
			lipgloss.Left,
			theme.emptyStateTitle.Render(withEmoji("아직 이슈가 없습니다.", theme, "🌱")),
			theme.emptyStateBody.Render(emptyStateBody(theme, false, "`a`를 눌러 첫 이슈를 추가하세요. 예: high 로그인 버그 수정 #auth")),
		))
		return theme.listBox.Render(lipgloss.JoinVertical(lipgloss.Left, header, empty))
	}

	if len(visible) == 0 {
		empty := theme.emptyStateBox.Render(lipgloss.JoinVertical(
			lipgloss.Left,
			theme.emptyStateTitle.Render(withEmoji("필터 결과가 없습니다.", theme, "🫥")),
			theme.emptyStateBody.Render(emptyStateBody(theme, true, fmt.Sprintf("현재 필터: %s  ·  `c`로 해제하거나 `f`로 수정하세요.", m.filter.Summary()))),
		))
		return theme.listBox.Render(lipgloss.JoinVertical(lipgloss.Left, header, empty))
	}

	start, end := m.viewportRange(theme, len(visible))
	items := make([]string, 0, end-start+3)
	items = append(items, header)
	if start > 0 {
		items = append(items, theme.scrollTextStyle.Render(fmt.Sprintf("↑ 이전 %d개", start)))
	}
	for i := start; i < end; i++ {
		items = append(items, m.renderTask(theme, visible[i], i == m.selected))
	}
	if end < len(visible) {
		items = append(items, theme.scrollTextStyle.Render(fmt.Sprintf("↓ 다음 %d개", len(visible)-end)))
	}
	if len(visible) > theme.listViewport {
		items = append(items, theme.scrollTextStyle.Render(fmt.Sprintf("%s · %d-%d/%d", theme.scrollHintText, start+1, end, len(visible))))
	}

	return theme.listBox.Render(lipgloss.JoinVertical(lipgloss.Left, items...))
}

func (m Model) renderTask(theme viewTheme, task todo.Task, selected bool) string {
	task = todo.NormalizeTask(task)
	cardStyle := theme.taskBox
	titleStyle := theme.taskTitle
	badgeSelected := selected && m.mode == listMode
	completed := task.Status == todo.StatusClosed

	switch {
	case badgeSelected:
		cardStyle = theme.selectedTaskBox
		titleStyle = theme.selectedTaskTitle
	case completed:
		cardStyle = theme.completedTaskBox
		titleStyle = theme.completedTaskTitle
	}

	isSubTask := todo.IsSubTask(task)
	indent := ""
	prefix := "•"
	if isSubTask {
		indent = " "
		prefix = "↳"
	}
	if completed {
		prefix = "x"
		if isSubTask {
			prefix = "↳"
		}
	}
	if badgeSelected && !isSubTask {
		prefix = ">"
	}

	priorityBadge := renderPriorityBadge(task.Priority, badgeSelected, completed, theme)
	metaText := formatTaskDate(task.UpdatedAt)
	titleLine := lipgloss.JoinHorizontal(
		lipgloss.Left,
		indent,
		theme.taskMeta.Render(prefix),
		" ",
		priorityBadge,
		" ",
		titleStyle.Render(task.Title),
		" ",
		theme.taskMeta.Render("· "+metaText),
	)

	body := []string{titleLine}
	if tags := renderTags(task.Tags, badgeSelected, completed, theme); tags != "" {
		body = append(body, tags)
	}

	return cardStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body...))
}

func (m Model) renderStatus(theme viewTheme) string {
	if strings.TrimSpace(m.status) == "" && !m.statusIsErr {
		return ""
	}
	if m.statusIsErr {
		return theme.errorStatusBox.Render(lipgloss.JoinVertical(
			lipgloss.Left,
			theme.statusLabel.Render(withEmoji("오류", theme, "⚠️")),
			theme.statusMessage.Render(m.status),
		))
	}
	return theme.statusMessage.Render(m.status)
}

func (m Model) renderHelp(theme viewTheme) string {
	if !m.showGuide {
		return ""
	}
	return theme.helpTextStyle.Render(theme.helpText)
}

func overlayModal(base string, modal string, width int) string {
	baseLines := strings.Split(base, "\n")
	modalBlock := lipgloss.PlaceHorizontal(width, lipgloss.Center, modal)
	modalLines := strings.Split(modalBlock, "\n")
	if len(baseLines) < len(modalLines)+4 {
		return base + "\n\n" + modalBlock
	}
	start := 10
	if len(baseLines) < start+len(modalLines)+4 {
		start = len(baseLines)/2 - len(modalLines)/2
	}
	if start < 6 {
		start = 6
	}
	if start+len(modalLines) > len(baseLines) {
		start = len(baseLines) - len(modalLines)
	}
	for i, line := range modalLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		baseLines[start+i] = line
	}
	return strings.Join(baseLines, "\n")
}
