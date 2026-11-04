package textoutput

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/mattn/go-runewidth"
)

// SpaceTablePlan is an immutable, incrementally measured space-table layout.
// Append shares prior row storage; neither admission nor Size renders prior rows.
// A rejected candidate leaves the previous plan, widths and rows unchanged.
type SpaceTablePlan struct {
	columns                []TableColumn
	headings               bool
	widths                 []int
	tail                   *spacePlanRow
	rows, height, rawBytes int
	occupied               []int
	exceptional            *spaceException
	workLimit, workBytes   int64
	layoutCells            int
}

// LayoutWorkCapacityError reports UTF-8 input bytes repeatedly examined while
// wider auto columns rewrap exceptional grapheme rows. First admission is free.
type LayoutWorkCapacityError struct{ ExaminedBytes, RequiredBytes, LimitBytes int64 }

// Error describes the attempted work and configured byte allowance.
func (e LayoutWorkCapacityError) Error() string {
	return fmt.Sprintf("table repeated layout work requires %d input bytes; examined %d; limit %d", e.RequiredBytes, e.ExaminedBytes, e.LimitBytes)
}

// WithLayoutWorkBudget returns a copy with a caller-owned cumulative allowance.
// This lets tentative summary layouts count toward the same command budget.
func (p *SpaceTablePlan) WithLayoutWorkBudget(limit, examined int64) (*SpaceTablePlan, error) {
	if limit < 0 || examined < 0 || (limit > 0 && examined > limit) {
		return nil, errors.New("invalid table layout work budget")
	}
	n := *p
	n.workLimit = limit
	n.workBytes = examined
	return &n, nil
}

// LayoutWorkBytes reports cumulative repeated wrapping work in UTF-8 input bytes.
func (p *SpaceTablePlan) LayoutWorkBytes() int64 { return p.workBytes }

type spaceException struct {
	row   *spacePlanRow
	facts spaceRowFacts
	next  *spaceException
}
type spacePlanRow struct {
	previous *spacePlanRow
	cells    []string
}
type spaceRowFacts struct {
	height      int
	rawBytes    int
	occupied    []int
	exceptional bool
}

// NewSpaceTablePlan creates an empty immutable plan from at least one column.
// Column definitions are copied; headings controls whether headers are rendered.
func NewSpaceTablePlan(columns []TableColumn, headings bool) (*SpaceTablePlan, error) {
	if len(columns) == 0 {
		return nil, errors.New("table columns are required")
	}
	p := &SpaceTablePlan{columns: slices.Clone(columns), headings: headings, widths: make([]int, len(columns)), occupied: make([]int, len(columns))}
	for i, c := range columns {
		p.widths[i] = c.Width
		if c.Width <= 0 {
			p.widths[i] = max(1, runewidth.StringWidth(c.Header))
		}
	}
	return p, nil
}

// Append returns a new plan containing a copied row; the receiver is unchanged.
// Invalid row shape or exceeded repeated-work budget returns an error.
func (p *SpaceTablePlan) Append(row []string) (*SpaceTablePlan, error) {
	if len(row) != len(p.columns) {
		return nil, fmt.Errorf("table row %d has %d columns; want %d", p.rows+1, len(row), len(p.columns))
	}
	next := *p
	next.widths = slices.Clone(p.widths)
	next.occupied = slices.Clone(p.occupied)
	widened := false
	for i, cell := range row {
		if p.columns[i].Width <= 0 {
			w := runewidth.StringWidth(cell)
			if w > next.widths[i] {
				next.widths[i] = w
				widened = true
			}
		}
	}
	// Ordinary auto-width cells cannot wrap as widths grow. Fixed columns
	// never change. The persistent exception list adds new exceptional rows in
	// O(1), including repeated ZWJ rows, without copying an ever-growing map.
	if widened && p.exceptional != nil {
		next.exceptional = nil
		for item := p.exceptional; item != nil; item = item.next {
			work := int64(0)
			for _, cell := range item.row.cells {
				work += int64(len(cell))
			}
			if next.workLimit > 0 && work > next.workLimit-next.workBytes {
				return nil, LayoutWorkCapacityError{ExaminedBytes: next.workBytes, RequiredBytes: next.workBytes + work, LimitBytes: next.workLimit}
			}
			next.workBytes += work
			facts := measureSpaceRow(item.row.cells, next.columns, next.widths)
			next.layoutCells += len(row)
			next.height += facts.height - item.facts.height
			for i := range next.occupied {
				next.occupied[i] += facts.occupied[i] - item.facts.occupied[i]
			}
			if facts.exceptional {
				next.exceptional = &spaceException{row: item.row, facts: facts, next: next.exceptional}
			}
		}
	}
	facts := measureSpaceRow(row, next.columns, next.widths)
	next.layoutCells += len(row)
	node := &spacePlanRow{previous: p.tail, cells: slices.Clone(row)}
	next.tail = node
	next.rows++
	next.height += facts.height
	next.rawBytes += facts.rawBytes
	for i := range next.occupied {
		next.occupied[i] += facts.occupied[i]
	}
	if facts.exceptional {
		next.exceptional = &spaceException{row: node, facts: facts, next: next.exceptional}
	}

	return &next, nil
}
func measureSpaceRow(row []string, columns []TableColumn, widths []int) spaceRowFacts {
	f := spaceRowFacts{height: 1, occupied: make([]int, len(row))}
	for i, cell := range row {
		parts := wrapSpaceTableCell(cell, widths[i])
		f.height = max(f.height, len(parts))
		for _, part := range parts {
			f.rawBytes += len(part)
			f.occupied[i] += min(widths[i], runewidth.StringWidth(part))
		}
		if columns[i].Width <= 0 && len(parts) > 1 {
			f.exceptional = true
		}
	}
	return f
}
func spaceFactsSize(f spaceRowFacts, columns []TableColumn, widths []int) int {
	size := f.rawBytes + f.height*len(columns)
	for i, c := range columns {
		if i < len(columns)-1 || c.Alignment == AlignRight {
			size += widths[i]*f.height - f.occupied[i]
		}
	}
	return size
}

// WithAlignments returns a layout sharing its evidence rows with updated alignment.
func (p *SpaceTablePlan) WithAlignments(alignments []TableAlignment) (*SpaceTablePlan, error) {
	if len(alignments) != len(p.columns) {
		return nil, errors.New("table alignment count mismatch")
	}
	n := *p
	n.columns = slices.Clone(p.columns)
	for i, a := range alignments {
		if a != AlignLeft && a != AlignRight {
			return nil, errors.New("invalid table alignment")
		}
		n.columns[i].Alignment = a
	}
	return &n, nil
}

// Size is the exact number of UTF-8 bytes Render emits.
func (p *SpaceTablePlan) Size() int {
	size := spaceFactsSize(spaceRowFacts{height: p.height, rawBytes: p.rawBytes, occupied: p.occupied}, p.columns, p.widths)
	if p.headings {
		size += spaceFactsSize(measureSpaceRow(tableHeaders(p.columns), p.columns, p.widths), p.columns, p.widths)
		size += len(p.columns)
		for _, w := range p.widths {
			size += w
		}
	}
	return size
}

// Render writes the planned table and propagates destination errors.
// The writer can contain a prefix if rendering fails.
func (p *SpaceTablePlan) Render(out io.Writer) error {
	if p.headings {
		if err := writeWrappedSpaceTableRow(out, tableHeaders(p.columns), p.columns, p.widths); err != nil {
			return err
		}
		dividers := make([]string, len(p.widths))
		for i, w := range p.widths {
			dividers[i] = strings.Repeat("-", w)
		}
		if err := writeLine(out, strings.Join(dividers, " ")); err != nil {
			return err
		}
	}
	ordered := make([]*spacePlanRow, p.rows)
	node := p.tail
	for i := len(ordered) - 1; i >= 0; i-- {
		ordered[i] = node
		node = node.previous
	}
	for _, row := range ordered {
		if err := writeWrappedSpaceTableRow(out, row.cells, p.columns, p.widths); err != nil {
			return err
		}
	}
	return nil
}
