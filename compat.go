package textoutput

import (
	"github.com/marcuoli/go-textoutput/display"
	"github.com/marcuoli/go-textoutput/stream"
	"github.com/marcuoli/go-textoutput/table"
	"io"
)

// TableAlignment retains the published column alignment type.
type TableAlignment = table.TableAlignment

// TableColumn retains the published table-column type.
type TableColumn = table.TableColumn

// SpaceTablePlan retains the published immutable layout type.
type SpaceTablePlan = table.SpaceTablePlan

// LayoutWorkCapacityError retains typed layout-capacity errors.
type LayoutWorkCapacityError = table.LayoutWorkCapacityError

// Stream retains the published output-stream identity.
type Stream = stream.Stream

// Frame retains the published frame contract.
type Frame = stream.Frame

// FrameWriter retains the published frame-delivery interface.
type FrameWriter = stream.FrameWriter

// Snapshot retains the published replayable-output interface.
type Snapshot = stream.Snapshot

// Delivery retains the published delivered-byte counts.
type Delivery = stream.Delivery

// Sections retains the published section-spacing writer type.
type Sections = stream.Sections

const (
	// AlignLeft retains the published left alignment value.
	AlignLeft = table.AlignLeft
	// AlignRight retains the published right alignment value.
	AlignRight = table.AlignRight
	// Stdout retains the published normal-output stream.
	Stdout = stream.Stdout
	// Stderr retains the published diagnostic stream.
	Stderr = stream.Stderr
)

// WriteSpaceTable delegates rendering to the functional table package.
func WriteSpaceTable(output io.Writer, columns []TableColumn, rows [][]string, headings bool) error {
	return table.WriteSpaceTable(output, columns, rows, headings)
}

// WritePipeTable delegates rendering to the functional table package.
func WritePipeTable(output io.Writer, headers []string, rows [][]string) error {
	return table.WritePipeTable(output, headers, rows)
}

// NewSpaceTablePlan delegates immutable layout construction.
func NewSpaceTablePlan(columns []TableColumn, headings bool) (*SpaceTablePlan, error) {
	return table.NewSpaceTablePlan(columns, headings)
}

// TargetLabel delegates label preparation to the display package.
func TargetLabel(value string, unnamed ...string) string {
	return display.TargetLabel(value, unnamed...)
}

// RelativePath delegates working-directory-relative display formatting.
func RelativePath(path string) string { return display.RelativePath(path) }

// NewSections delegates serial section-spacing state construction.
func NewSections(writer io.Writer) *Sections { return stream.NewSections(writer) }
