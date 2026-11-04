package textoutput_test

import (
	"bytes"
	"errors"
	legacy "github.com/marcuoli/go-textoutput"
	"github.com/marcuoli/go-textoutput/stream"
	"github.com/marcuoli/go-textoutput/table"
	"testing"
)

func TestPublishedAliasesAndFunctionalFormatting(t *testing.T) {
	var oldOutput, newOutput bytes.Buffer
	headers := []string{"File", "State"}
	rows := [][]string{{"café", "ready"}}
	if err := legacy.WritePipeTable(&oldOutput, headers, rows); err != nil {
		t.Fatal(err)
	}
	if err := table.WritePipeTable(&newOutput, headers, rows); err != nil {
		t.Fatal(err)
	}
	if oldOutput.String() != newOutput.String() {
		t.Fatal("root and functional output differ")
	}
	var capacity *legacy.LayoutWorkCapacityError
	if !errors.As(&table.LayoutWorkCapacityError{LimitBytes: 1}, &capacity) {
		t.Fatal("typed error alias changed")
	}
	var frame legacy.Frame = stream.Frame{ActiveRows: 1}
	if frame.ActiveRows != 1 || legacy.Stdout != stream.Stdout {
		t.Fatal("frame contract identity changed")
	}
}
