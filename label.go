package textoutput

import (
	"strings"
	"unicode"

	"github.com/acarl005/stripansi"
)

const maxTargetLabelRunes = 80

// TargetLabel removes ANSI escapes and control characters from value, trims it,
// and limits nonempty results to 80 runes. Empty results use "<unnamed>" unless
// unnamed is supplied; its first value is only trimmed and must be trusted text.
// Different inputs can produce the same display label.
func TargetLabel(value string, unnamed ...string) string {
	value = stripansi.Strip(value)
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\x1b' {
			return -1
		}
		return r
	}, value)
	value = strings.TrimSpace(value)
	if value == "" {
		if len(unnamed) == 0 {
			return "<unnamed>"
		}
		return strings.TrimSpace(unnamed[0])
	}
	runes := []rune(value)
	if len(runes) > maxTargetLabelRunes {
		return string(runes[:maxTargetLabelRunes])
	}
	return value
}
