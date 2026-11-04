package textoutput

import "io"

// Stream identifies the original destination of a prepared output block.
type Stream uint8

// Stream destinations distinguish normal output from diagnostics.
const (
	Stdout Stream = iota
	Stderr
)

// Frame describes application-owned presentation rows before raw delivery.
// ReplacedRows identifies the prior active rows; ActiveRows excludes scrollback.
// Raw delivery may append on noninteractive outputs.
type Frame struct {
	// LogicalRows compacts a noninteractive presentation independently of raw
	// append delivery. OrdinaryPrefixBytes identifies queued ordinary output
	// before rendered rows; capture isolates an unfinished prefix with a newline.
	LogicalRows         bool
	OrdinaryPrefixBytes int
	// ReplaceCurrentRow starts text at column zero and replaces its suffix,
	// even when ReplacedRows is zero. Append-only renderers leave it false.
	ReplaceCurrentRow bool
	ReplacedRows      int
	ActiveRows        int
	Width             int
	Text              []byte
}

// FrameWriter serializes a rendered frame and its raw console delivery. The
// callback must use the supplied destination, never the capturing wrapper.
type FrameWriter interface {
	io.Writer
	WriteFrame(Frame, func(io.Writer) error) error
	WriteControl(func(io.Writer) error) error
}

// Snapshot is an immutable, replayable streaming presentation.
type Snapshot interface{ Open() (io.ReadCloser, error) }

// Delivery records byte counts delivered to each original output stream.
type Delivery struct {
	StdoutBytes int64
	StderrBytes int64
}
