// Package textoutput provides layout-aware writers for human-readable output.
package textoutput

import (
	"io"
	"sync"
)

// Sections tracks trailing line breaks and can terminate a human-readable
// output section with the missing line breaks for one blank line.
type Sections struct {
	writer             io.Writer
	mu                 sync.Mutex
	trailingLineBreaks int
}

// NewSections wraps a non-nil writer with independent section-spacing state.
func NewSections(writer io.Writer) *Sections {
	return &Sections{writer: writer}
}

// Write forwards bytes and records the successfully written suffix for spacing.
// Calls through the same Sections instance are serialized.
func (sections *Sections) Write(value []byte) (int, error) {
	sections.mu.Lock()
	defer sections.mu.Unlock()

	written, err := sections.writer.Write(value)
	sections.observe(value[:written])
	return written, err
}

// EndSection ensures the output ends with at least one blank line. Calling it
// again does not add more whitespace.
func (sections *Sections) EndSection() error {
	sections.mu.Lock()
	defer sections.mu.Unlock()

	missing := 2 - sections.trailingLineBreaks
	if missing <= 0 {
		return nil
	}
	lineBreaks := []byte{'\n', '\n'}[:missing]
	written, err := sections.writer.Write(lineBreaks)
	sections.observe(lineBreaks[:written])
	if err == nil && written != len(lineBreaks) {
		return io.ErrShortWrite
	}
	return err
}

func (sections *Sections) observe(value []byte) {
	for _, character := range value {
		switch character {
		case '\n':
			sections.trailingLineBreaks++
		case '\r':
			// A carriage return is part of a CRLF line break or a terminal
			// redraw and does not make an existing line break non-trailing.
		default:
			sections.trailingLineBreaks = 0
		}
	}
}
