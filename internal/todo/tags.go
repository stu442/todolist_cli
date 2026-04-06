package todo

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func normalizeTag(tag string) string {
	tag = strings.TrimSpace(tag)
	tag = strings.TrimPrefix(tag, "#")
	tag = strings.ToLower(tag)
	tag = strings.TrimFunc(tag, func(r rune) bool {
		return !isAllowedTagRune(r)
	})
	if tag == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(tag))
	for _, r := range tag {
		if isAllowedTagRune(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func hasTag(tags []string, want string) bool {
	want = normalizeTag(want)
	if want == "" {
		return false
	}
	for _, tag := range NormalizeTags(tags) {
		if tag == want {
			return true
		}
	}
	return false
}

func isAllowedTagRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.In(r, unicode.Hangul) || r == '-' || r == '_'
}

func FormatTag(tag string) string {
	tag = normalizeTag(tag)
	if tag == "" {
		return ""
	}
	return "#" + tag
}

func FormatTags(tags []string) []string {
	normalized := NormalizeTags(tags)
	formatted := make([]string, 0, len(normalized))
	for _, tag := range normalized {
		formatted = append(formatted, "#"+tag)
	}
	return formatted
}

func ShortenTags(tags []string, maxDisplay int, maxWidth int) string {
	formatted := FormatTags(tags)
	if len(formatted) == 0 {
		return ""
	}
	if maxDisplay <= 0 || maxDisplay > len(formatted) {
		maxDisplay = len(formatted)
	}

	visible := append([]string(nil), formatted[:maxDisplay]...)
	remaining := len(formatted) - len(visible)
	if remaining > 0 {
		visible = append(visible, fmt.Sprintf("+%d", remaining))
	}

	joined := strings.Join(visible, " ")
	if maxWidth <= 0 || runeLen(joined) <= maxWidth {
		return joined
	}

	for len(visible) > 1 && runeLen(strings.Join(visible, " ")) > maxWidth {
		visible = visible[:len(visible)-2]
		remaining = len(formatted) - len(visible)
		visible = append(visible, fmt.Sprintf("+%d", remaining))
	}

	joined = strings.Join(visible, " ")
	if runeLen(joined) <= maxWidth {
		return joined
	}

	return shortenRunes(joined, maxWidth)
}

func runeLen(value string) int {
	return utf8.RuneCountInString(value)
}

func shortenRunes(value string, limit int) string {
	if limit <= 0 || runeLen(value) <= limit {
		return value
	}
	if limit == 1 {
		return "…"
	}
	return string([]rune(value)[:limit-1]) + "…"
}
