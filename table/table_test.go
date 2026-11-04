package table

import (
	"bytes"
	"errors"
	"github.com/marcuoli/go-textoutput/internal/testio"
	"strings"
	"testing"
)

func TestWritePipeTableAlignsColumnsByDisplayWidth(t *testing.T) {
	t.Parallel()

	headers := []string{"NAME", "VALUE", "INFO"}
	rows := [][]string{
		{"STATUS", "", "COMPLETED"},
		{"DSTART", "", "06-25-2026 15:41"},
		{"FLAGS", "1", ""},
		{"CPUSPEEDNW", "4253.81330079317", ""},
		{"REGION", "東京", "São Paulo"},
	}
	var output bytes.Buffer
	if err := WritePipeTable(&output, headers, rows); err != nil {
		t.Fatalf("WritePipeTable() error = %v", err)
	}

	want := strings.Join([]string{
		"NAME       | VALUE            | INFO",
		"-----------+------------------+-----------------",
		"STATUS     |                  | COMPLETED",
		"DSTART     |                  | 06-25-2026 15:41",
		"FLAGS      | 1                | ",
		"CPUSPEEDNW | 4253.81330079317 | ",
		"REGION     | 東京             | São Paulo",
		"",
	}, "\n")
	if got := output.String(); got != want {
		t.Fatalf("WritePipeTable() output:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteSpaceTableUsesSeparatorsAndAlignment(t *testing.T) {
	t.Parallel()

	columns := []TableColumn{
		{Header: "Server", Width: 12},
		{Header: "Id", Width: 4, Alignment: AlignRight},
		{Header: "Platform", Width: 16},
	}
	rows := [][]string{{"db-server", "13", "Linux x86 64-bit"}}
	var output bytes.Buffer
	if err := WriteSpaceTable(&output, columns, rows, true); err != nil {
		t.Fatalf("WriteSpaceTable() error = %v", err)
	}

	want := strings.Join([]string{
		"Server         Id Platform",
		"------------ ---- ----------------",
		"db-server      13 Linux x86 64-bit",
		"",
	}, "\n")
	if got := output.String(); got != want {
		t.Fatalf("WriteSpaceTable() output:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteSpaceTableWrapsAtConfiguredColumnWidths(t *testing.T) {
	t.Parallel()

	columns := []TableColumn{
		{Header: "NAME", Width: 6},
		{Header: "VALUE", Width: 5},
	}
	rows := [][]string{{"DBTIMEZONE", "12345678901"}}
	var output bytes.Buffer
	if err := WriteSpaceTable(&output, columns, rows, true); err != nil {
		t.Fatalf("WriteSpaceTable() error = %v", err)
	}

	want := strings.Join([]string{
		"NAME   VALUE",
		"------ -----",
		"DBTIME 12345",
		"ZONE   67890",
		"       1",
		"",
	}, "\n")
	if got := output.String(); got != want {
		t.Fatalf("WriteSpaceTable() output:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteSpaceTableWrapsHeadingsAtConfiguredColumnWidths(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	err := WriteSpaceTable(&output, []TableColumn{{Header: "LONGNAME", Width: 4}}, [][]string{{"value"}}, true)
	if err != nil {
		t.Fatalf("WriteSpaceTable() error = %v", err)
	}
	want := strings.Join([]string{
		"LONG",
		"NAME",
		"----",
		"valu",
		"e",
		"",
	}, "\n")
	if got := output.String(); got != want {
		t.Fatalf("WriteSpaceTable() output:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteSpaceTableWrapsByDisplayWidth(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	err := WriteSpaceTable(&output, []TableColumn{{Header: "NAME", Width: 4}}, [][]string{{"東京大阪"}}, false)
	if err != nil {
		t.Fatalf("WriteSpaceTable() error = %v", err)
	}
	if got, want := output.String(), "東京\n大阪\n"; got != want {
		t.Fatalf("WriteSpaceTable() output = %q, want %q", got, want)
	}
}

func TestWriteSpaceTableCanSuppressHeadings(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	err := WriteSpaceTable(&output, []TableColumn{{Header: "NAME", Width: 8}}, [][]string{{"SYS"}, {"SYSTEM"}}, false)
	if err != nil {
		t.Fatalf("WriteSpaceTable() error = %v", err)
	}
	if got, want := output.String(), "SYS\nSYSTEM\n"; got != want {
		t.Fatalf("WriteSpaceTable() output = %q, want %q", got, want)
	}
}

func TestWritePipeTableRejectsInvalidShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers []string
		rows    [][]string
		want    string
	}{
		{name: "missing headers", want: "table headers are required"},
		{name: "row width mismatch", headers: []string{"A", "B"}, rows: [][]string{{"value"}}, want: "table row 1 has 1 columns; want 2"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var output bytes.Buffer
			err := WritePipeTable(&output, test.headers, test.rows)
			if err == nil || err.Error() != test.want {
				t.Fatalf("WritePipeTable() error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestWritePipeTablePropagatesWriterFailure(t *testing.T) {
	t.Parallel()

	want := errors.New("write failed")
	if err := WritePipeTable(testio.ErrorWriter{Err: want}, []string{"A"}, nil); !errors.Is(err, want) {
		t.Fatalf("WritePipeTable() error = %v, want %v", err, want)
	}
}
