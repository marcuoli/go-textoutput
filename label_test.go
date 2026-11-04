package textoutput

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTargetLabelReturnsSafeBoundedDisplayText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "ordinary", value: "database", want: "database"},
		{name: "surrounding Unicode whitespace", value: "\u2003 database \u00a0", want: "database"},
		{name: "controls", value: "db\n\r\t\x00\x7f\u0085", want: "db"},
		{name: "ANSI color", value: "\x1b[31mdb\x1b[0m", want: "db"},
		{name: "ANSI cursor CSI", value: "db\x1b[2K", want: "db"},
		{name: "empty after normalization", value: " \t\x1b[31m\x1b[0m\u2003", want: "<unnamed>"},
		{name: "exactly 80 runes", value: strings.Repeat("á", 80), want: strings.Repeat("á", 80)},
		{name: "more than 80 ASCII runes", value: strings.Repeat("x", 81), want: strings.Repeat("x", 80)},
		{name: "more than 80 multibyte runes", value: strings.Repeat("á", 81), want: strings.Repeat("á", 80)},
		{name: "malformed UTF-8", value: string([]byte{'d', 'b', 0xff, 'x'}), want: "db\ufffdx"},
		{name: "internal spaces", value: "db  one", want: "db  one"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got := TargetLabel(test.value, "<unnamed>")
			if got != test.want {
				t.Fatalf("TargetLabel(%q) = %q, want %q", test.value, got, test.want)
			}
			if !utf8.ValidString(got) {
				t.Fatalf("TargetLabel(%q) returned invalid UTF-8 %q", test.value, got)
			}
		})
	}
}

func TestTargetLabelUsesCallerProvidedLocalizedUnnamedSentinel(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, unnamed string
	}{
		{name: "Spanish", unnamed: "<sin nombre>"},
		{name: "Brazilian Portuguese", unnamed: "<sem nome>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := TargetLabel(" \x1b[31m\x1b[0m ", test.unnamed); got != test.unnamed {
				t.Fatalf("TargetLabel() = %q, want %q", got, test.unnamed)
			}
		})
	}
}

func TestTargetLabelPreservesEnglishDefaultUnnamedSentinel(t *testing.T) {
	t.Parallel()
	if got := TargetLabel(" \t\x1b[31m\x1b[0m "); got != "<unnamed>" {
		t.Fatalf("TargetLabel() = %q, want %q", got, "<unnamed>")
	}
}
