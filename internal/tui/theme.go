package tui

import "github.com/charmbracelet/lipgloss"

type viewTheme struct {
	width          int
	height         int
	contentWidth   int
	cardWidth      int
	inputWidth     int
	compact        bool
	cramped        bool
	listViewport   int
	helpText       string
	scrollHintText string

	screen              lipgloss.Style
	headerBox           lipgloss.Style
	headerTitle         lipgloss.Style
	headerSubtitle      lipgloss.Style
	summaryBox          lipgloss.Style
	summaryMuted        lipgloss.Style
	summaryBadge        lipgloss.Style
	summaryAccentBadge  lipgloss.Style
	summaryDoneBadge    lipgloss.Style
	listBox             lipgloss.Style
	listHeading         lipgloss.Style
	emptyStateBox       lipgloss.Style
	emptyStateTitle     lipgloss.Style
	emptyStateBody      lipgloss.Style
	taskBox             lipgloss.Style
	selectedTaskBox     lipgloss.Style
	completedTaskBox    lipgloss.Style
	taskTitle           lipgloss.Style
	selectedTaskTitle   lipgloss.Style
	completedTaskTitle  lipgloss.Style
	taskMeta            lipgloss.Style
	taskHint            lipgloss.Style
	priorityBadgeHigh   lipgloss.Style
	priorityBadgeMedium lipgloss.Style
	priorityBadgeLow    lipgloss.Style
	selectedBadge       lipgloss.Style
	completedBadge      lipgloss.Style
	tagChip             lipgloss.Style
	selectedTagChip     lipgloss.Style
	completedTagChip    lipgloss.Style
	composerBox         lipgloss.Style
	composerTitle       lipgloss.Style
	composerHelp        lipgloss.Style
	statusBox           lipgloss.Style
	errorStatusBox      lipgloss.Style
	statusLabel         lipgloss.Style
	statusMessage       lipgloss.Style
	helpBox             lipgloss.Style
	helpTextStyle       lipgloss.Style
	scrollTextStyle     lipgloss.Style
}

func newViewTheme(width int, height int) viewTheme {
	if width <= 0 {
		width = defaultViewWidth
	}
	if height <= 0 {
		height = defaultViewHeight
	}

	compact := width < 76
	cramped := width < 58
	padding := 2
	if compact {
		padding = 1
	}
	if width < 42 {
		padding = 0
	}

	contentWidth := width - (padding * 2)
	if contentWidth < 22 {
		contentWidth = 22
	}
	cardWidth := contentWidth - 4
	if cardWidth < 18 {
		cardWidth = 18
	}
	inputWidth := inputWidthFor(width)

	helpText := "j/k 이동  ·  a 추가  ·  f 필터  ·  c 해제  ·  p 우선순위  ·  x 상태  ·  d 삭제  ·  ? 가이드  ·  q 종료"
	if compact {
		helpText = "j/k 이동  ·  a 추가  ·  f 필터  ·  c 해제  ·  p 우선순위  ·  x 상태  ·  ? 가이드"
	}
	if cramped {
		helpText = "j/k 이동  a 추가  f 필터  c 해제  p 우선순위  ? 가이드"
	}

	listViewport := 9
	if compact {
		listViewport = 8
	}
	if cramped {
		listViewport = 7
	}
	if height > 0 {
		candidate := height - 10
		if compact {
			candidate = height - 9
		}
		if cramped {
			candidate = height - 8
		}
		if candidate < 3 {
			candidate = 3
		}
		if candidate > 14 {
			candidate = 14
		}
		listViewport = candidate
	}

	panelBorder := lipgloss.RoundedBorder()
	muted := lipgloss.Color("244")
	text := lipgloss.Color("252")
	accent := lipgloss.Color("111")
	accentSoft := lipgloss.Color("146")
	border := lipgloss.Color("238")
	borderStrong := lipgloss.Color("111")
	errorBorder := lipgloss.Color("203")

	return viewTheme{
		width:          width,
		height:         height,
		contentWidth:   contentWidth,
		cardWidth:      cardWidth,
		inputWidth:     inputWidth,
		compact:        compact,
		cramped:        cramped,
		listViewport:   listViewport,
		helpText:       helpText,
		scrollHintText: "스크롤 가능",
		screen: lipgloss.NewStyle().
			Padding(0, padding),
		headerBox: lipgloss.NewStyle().
			Width(contentWidth).
			Padding(0, 1).
			Border(panelBorder).
			BorderForeground(border),
		headerTitle:    lipgloss.NewStyle().Bold(true).Foreground(text),
		headerSubtitle: lipgloss.NewStyle().Foreground(muted),
		summaryBox: lipgloss.NewStyle().
			Width(contentWidth),
		summaryMuted:       lipgloss.NewStyle().Foreground(muted),
		summaryBadge:       lipgloss.NewStyle().Foreground(text),
		summaryAccentBadge: lipgloss.NewStyle().Bold(true).Foreground(accent),
		summaryDoneBadge:   lipgloss.NewStyle().Foreground(accentSoft),
		listBox: lipgloss.NewStyle().
			Width(contentWidth),
		listHeading: lipgloss.NewStyle().Bold(true).Foreground(text),
		emptyStateBox: lipgloss.NewStyle().
			Width(cardWidth).
			Padding(0, 1).
			MarginTop(1).
			Border(lipgloss.NormalBorder()).
			BorderForeground(border),
		emptyStateTitle: lipgloss.NewStyle().Bold(true).Foreground(text),
		emptyStateBody:  lipgloss.NewStyle().Foreground(muted),
		taskBox: lipgloss.NewStyle().
			Width(cardWidth).
			Padding(0, 1).
			Border(lipgloss.HiddenBorder()),
		selectedTaskBox: lipgloss.NewStyle().
			Width(cardWidth).
			Padding(0, 1).
			Border(lipgloss.NormalBorder()).
			BorderForeground(borderStrong),
		completedTaskBox: lipgloss.NewStyle().
			Width(cardWidth).
			Padding(0, 1).
			Border(lipgloss.HiddenBorder()),
		taskTitle:           lipgloss.NewStyle().Bold(true).Foreground(text),
		selectedTaskTitle:   lipgloss.NewStyle().Bold(true).Foreground(text),
		completedTaskTitle:  lipgloss.NewStyle().Foreground(muted).Strikethrough(true),
		taskMeta:            lipgloss.NewStyle().Foreground(muted),
		taskHint:            lipgloss.NewStyle().Foreground(accentSoft),
		priorityBadgeHigh:   lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("203")),
		priorityBadgeMedium: lipgloss.NewStyle().Bold(true).Foreground(accentSoft),
		priorityBadgeLow:    lipgloss.NewStyle().Bold(true).Foreground(muted),
		selectedBadge:       lipgloss.NewStyle().Bold(true).Foreground(accent),
		completedBadge:      lipgloss.NewStyle().Foreground(muted),
		tagChip:             lipgloss.NewStyle().Foreground(accentSoft),
		selectedTagChip:     lipgloss.NewStyle().Bold(true).Foreground(accent),
		completedTagChip:    lipgloss.NewStyle().Foreground(muted),
		composerBox: lipgloss.NewStyle().
			Width(minInt(contentWidth-6, 68)).
			Padding(0, 1).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(borderStrong),
		composerTitle: lipgloss.NewStyle().Bold(true).Foreground(text),
		composerHelp:  lipgloss.NewStyle().Foreground(muted),
		statusBox: lipgloss.NewStyle().
			Width(contentWidth),
		errorStatusBox: lipgloss.NewStyle().
			Width(contentWidth).
			Padding(0, 1).
			Border(panelBorder).
			BorderForeground(errorBorder),
		statusLabel:     lipgloss.NewStyle().Bold(true).Foreground(accentSoft),
		statusMessage:   lipgloss.NewStyle().Foreground(text),
		helpBox:         lipgloss.NewStyle().Width(contentWidth),
		helpTextStyle:   lipgloss.NewStyle().Foreground(muted),
		scrollTextStyle: lipgloss.NewStyle().Foreground(accentSoft),
	}
}

func inputWidthFor(width int) int {
	if width <= 0 {
		width = defaultViewWidth
	}
	inputWidth := width - 18
	if width < 58 {
		inputWidth = width - 12
	}
	if inputWidth < 12 {
		inputWidth = 12
	}
	return inputWidth
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
