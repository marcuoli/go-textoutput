package textoutput_test

import (
	"bytes"
	"fmt"

	"github.com/marcuoli/go-textoutput"
)

func ExampleWritePipeTable() {
	var output bytes.Buffer
	if err := textoutput.WritePipeTable(&output, []string{"File", "State"}, [][]string{{"café", "ready"}}); err != nil {
		panic(err)
	}
	fmt.Print(output.String())
	// Output:
	// File | State
	// -----+------
	// café | ready
}
