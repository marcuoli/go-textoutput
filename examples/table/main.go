package main

import (
	"github.com/marcuoli/go-textoutput/table"
	"os"
)

func main() {
	if err := table.WritePipeTable(os.Stdout, []string{"File", "State"}, [][]string{{"café.txt", "ready"}}); err != nil {
		panic(err)
	}
}
