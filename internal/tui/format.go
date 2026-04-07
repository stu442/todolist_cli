package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"test-todo/internal/todo"
)

func formatTaskDate(updatedAt time.Time) string {
	if updatedAt.IsZero() {
		return "-"
	}
	return updatedAt.Local().Format("2006-01-02")
}

func shortenMiddle(value string, limit int) string {
	if limit <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	if limit <= 3 {
		return string(runes[:limit])
	}
	head := (limit - 1) / 2
	tail := limit - head - 1
	return string(runes[:head]) + "…" + string(runes[len(runes)-tail:])
}

func formatCreateStatus(task todo.Task) string {
	label := "이슈를 추가했습니다"
	if todo.IsSubTask(task) {
		label = "하위 이슈를 추가했습니다"
	}
	message := fmt.Sprintf("✨ %s: %s (우선순위 %s)", label, task.Title, todo.PriorityLabel(task.Priority))
	if tags := todo.ShortenTags(task.Tags, len(task.Tags), 40); tags != "" {
		message += fmt.Sprintf(" %s", tags)
	}
	return message
}

func withEmoji(label string, theme viewTheme, emoji string) string {
	if theme.compact || theme.cramped || strings.TrimSpace(emoji) == "" {
		return label
	}
	return fmt.Sprintf("%s %s", emoji, label)
}

func summaryBadgeLabel(label string, count int, theme viewTheme, emoji string) string {
	return fmt.Sprintf("%s %d", withEmoji(label, theme, emoji), count)
}

func modeSummaryLabel(label string, theme viewTheme, emoji string) string {
	if theme.cramped {
		return label
	}
	return withEmoji(label, theme, emoji)
}

func emptyStateBody(theme viewTheme, filtered bool, body string) string {
	if theme.compact || theme.cramped {
		return body
	}
	if filtered {
		return "🔎 " + body
	}
	return "💡 " + body
}

func formatStatusMessage(width int, height int, isErr bool, message string) string {
	theme := newViewTheme(width, height)
	if theme.compact || theme.cramped {
		return message
	}
	if isErr {
		return "⚠️ " + message
	}
	return "✨ " + message
}

func renderTags(tags []string, selected bool, completed bool, theme viewTheme) string {
	formatted := todo.FormatTags(tags)
	if len(formatted) == 0 {
		return ""
	}

	maxDisplay := len(formatted)
	if theme.compact {
		maxDisplay = 3
	}
	if theme.cramped {
		maxDisplay = 2
	}
	if maxDisplay > len(formatted) {
		maxDisplay = len(formatted)
	}

	visible := append([]string(nil), formatted[:maxDisplay]...)
	remaining := len(formatted) - len(visible)
	if remaining > 0 {
		visible = append(visible, fmt.Sprintf("+%d", remaining))
	}

	style := theme.tagChip
	switch {
	case selected:
		style = theme.selectedTagChip
	case completed:
		style = theme.completedTagChip
	}

	rendered := make([]string, 0, len(visible))
	for _, tag := range visible {
		rendered = append(rendered, style.Render(tag))
	}
	joined := strings.Join(rendered, " ")
	maxWidth := theme.cardWidth - 6
	if maxWidth < 10 {
		maxWidth = 10
	}
	if lipgloss.Width(joined) <= maxWidth {
		return joined
	}
	for len(rendered) > 1 && lipgloss.Width(strings.Join(rendered, " ")) > maxWidth {
		rendered = rendered[:len(rendered)-1]
	}
	return strings.Join(rendered, " ")
}

func renderPriorityBadge(priority todo.Priority, selected bool, completed bool, theme viewTheme) string {
	label := strings.ToUpper(priorityAbbrev(priority))
	if theme.cramped {
		label = strings.ToUpper(priorityAbbrev(priority))
	}
	if selected {
		return theme.selectedBadge.Render(label)
	}
	if completed {
		return theme.completedBadge.Render(label)
	}
	switch todo.NormalizePriority(priority) {
	case todo.PriorityHigh:
		return theme.priorityBadgeHigh.Render(label)
	case todo.PriorityLow:
		return theme.priorityBadgeLow.Render(label)
	default:
		return theme.priorityBadgeMedium.Render(label)
	}
}

func priorityAbbrev(priority todo.Priority) string {
	switch todo.NormalizePriority(priority) {
	case todo.PriorityHigh:
		return "H"
	case todo.PriorityLow:
		return "L"
	default:
		return "M"
	}
}
