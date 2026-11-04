package textoutput

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mattn/go-runewidth"
)

// TableAlignment controls the horizontal alignment of one plain-text column.
type TableAlignment uint8

// TableAlignment values select the horizontal placement of cell text.
const (
	AlignLeft TableAlignment = iota
	AlignRight
)

// TableColumn describes one fixed-width output column. A positive Width is
// fixed and longer headings or values wrap onto continuation lines. A zero
// Width expands to the widest heading or value.
type TableColumn struct {
	Header    string
	Width     int
	Alignment TableAlignment
}

// WriteSpaceTable writes a fixed-width table with one space between
// columns, hyphen-only dividers, and optional right alignment per column.
// The final column is never padded with trailing spaces.
func WriteSpaceTable(output io.Writer, columns []TableColumn, rows [][]string, headings bool) error {
	if len(columns) == 0 {
		return errors.New("table columns are required")
	}

	for rowIndex, row := range rows {
		if len(row) != len(columns) {
			return fmt.Errorf("table row %d has %d columns; want %d", rowIndex+1, len(row), len(columns))
		}
	}
	widths := make([]int, len(columns))
	for columnIndex, column := range columns {
		if column.Width > 0 {
			widths[columnIndex] = column.Width
			continue
		}
		widths[columnIndex] = max(1, runewidth.StringWidth(column.Header))
		for _, row := range rows {
			widths[columnIndex] = max(widths[columnIndex], runewidth.StringWidth(row[columnIndex]))
		}
	}

	if headings {
		if err := writeWrappedSpaceTableRow(output, tableHeaders(columns), columns, widths); err != nil {
			return err
		}
		dividers := make([]string, len(widths))
		for index, width := range widths {
			dividers[index] = strings.Repeat("-", width)
		}
		if err := writeLine(output, strings.Join(dividers, " ")); err != nil {
			return err
		}
	}
	for _, row := range rows {
		if err := writeWrappedSpaceTableRow(output, row, columns, widths); err != nil {
			return err
		}
	}
	return nil
}

func tableHeaders(columns []TableColumn) []string {
	headers := make([]string, len(columns))
	for index, column := range columns {
		headers[index] = column.Header
	}
	return headers
}

func writeWrappedSpaceTableRow(output io.Writer, row []string, columns []TableColumn, widths []int) error {
	wrapped := make([][]string, len(row))
	height := 1
	for index, cell := range row {
		wrapped[index] = wrapSpaceTableCell(cell, widths[index])
		height = max(height, len(wrapped[index]))
	}
	physicalRow := make([]string, len(row))
	for lineIndex := 0; lineIndex < height; lineIndex++ {
		for columnIndex := range physicalRow {
			physicalRow[columnIndex] = ""
			if lineIndex < len(wrapped[columnIndex]) {
				physicalRow[columnIndex] = wrapped[columnIndex][lineIndex]
			}
		}
		if err := writeSpaceTableRow(output, physicalRow, columns, widths); err != nil {
			return err
		}
	}
	return nil
}

func wrapSpaceTableCell(cell string, width int) []string {
	if cell == "" {
		return []string{""}
	}
	var (
		lines        []string
		line         strings.Builder
		displayWidth int
	)
	for _, character := range cell {
		characterWidth := max(0, runewidth.RuneWidth(character))
		if line.Len() > 0 && displayWidth+characterWidth > width {
			lines = append(lines, line.String())
			line.Reset()
			displayWidth = 0
		}
		line.WriteRune(character)
		displayWidth += characterWidth
	}
	if line.Len() > 0 || len(lines) == 0 {
		lines = append(lines, line.String())
	}
	return lines
}

func writeSpaceTableRow(output io.Writer, row []string, columns []TableColumn, widths []int) error {
	var line strings.Builder
	for index, cell := range row {
		if index > 0 {
			line.WriteByte(' ')
		}
		padding := max(0, widths[index]-runewidth.StringWidth(cell))
		if columns[index].Alignment == AlignRight {
			line.WriteString(strings.Repeat(" ", padding))
			line.WriteString(cell)
			continue
		}
		line.WriteString(cell)
		if index < len(row)-1 {
			line.WriteString(strings.Repeat(" ", padding))
		}
	}
	return writeLine(output, line.String())
}

// WritePipeTable writes a plain-text table whose columns are aligned by
// terminal display width. The final column is not padded with trailing spaces.
func WritePipeTable(output io.Writer, headers []string, rows [][]string) error {
	if len(headers) == 0 {
		return errors.New("table headers are required")
	}

	widths := make([]int, len(headers))
	for index, header := range headers {
		widths[index] = max(1, runewidth.StringWidth(header))
	}
	for rowIndex, row := range rows {
		if len(row) != len(headers) {
			return fmt.Errorf("table row %d has %d columns; want %d", rowIndex+1, len(row), len(headers))
		}
		for columnIndex, cell := range row {
			widths[columnIndex] = max(widths[columnIndex], runewidth.StringWidth(cell))
		}
	}

	if err := writePipeTableRow(output, headers, widths); err != nil {
		return err
	}
	dividers := make([]string, len(widths))
	for index, width := range widths {
		dividers[index] = strings.Repeat("-", width)
	}
	if err := writeLine(output, strings.Join(dividers, "-+-")); err != nil {
		return err
	}
	for _, row := range rows {
		if err := writePipeTableRow(output, row, widths); err != nil {
			return err
		}
	}
	return nil
}

func writePipeTableRow(output io.Writer, row []string, widths []int) error {
	var line strings.Builder
	for index, cell := range row {
		if index > 0 {
			line.WriteString(" | ")
		}
		line.WriteString(cell)
		if index < len(row)-1 {
			line.WriteString(strings.Repeat(" ", widths[index]-runewidth.StringWidth(cell)))
		}
	}
	return writeLine(output, line.String())
}

func writeLine(output io.Writer, line string) error {
	written, err := io.WriteString(output, line+"\n")
	if err == nil && written != len(line)+1 {
		return io.ErrShortWrite
	}
	return err
}
