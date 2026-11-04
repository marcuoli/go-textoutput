package textoutput

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestEndSectionAddsOnlyMissingLineBreaks(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "unterminated line", input: "result", want: "result\n\n"},
		{name: "terminated line", input: "result\n", want: "result\n\n"},
		{name: "existing blank line", input: "result\n\n", want: "result\n\n"},
		{name: "CRLF terminated line", input: "result\r\n", want: "result\r\n\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var output bytes.Buffer
			sections := NewSections(&output)
			if _, err := io.WriteString(sections, test.input); err != nil {
				t.Fatal(err)
			}
			if err := sections.EndSection(); err != nil {
				t.Fatal(err)
			}
			if err := sections.EndSection(); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("output = %q, want %q", got, test.want)
			}
		})
	}
}

func TestEndSectionPropagatesWriterFailure(t *testing.T) {
	t.Parallel()

	want := errors.New("write failed")
	sections := NewSections(failingWriter{err: want})
	if err := sections.EndSection(); !errors.Is(err, want) {
		t.Fatalf("EndSection() error = %v, want %v", err, want)
	}
}

type failingWriter struct{ err error }

func (writer failingWriter) Write([]byte) (int, error) { return 0, writer.err }
