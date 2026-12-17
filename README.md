# go-textoutput

Unicode-aware plain-text tables, wrapping, section spacing, safe display labels and incremental layout planning for Go tools.

```sh
go get github.com/marcuoli/go-textoutput@v0.1.3
```

The published module requires Go 1.27.5 or later. To check source compatibility separately, we tested the same code on Windows with an isolated module file and Go 1.23.0. Tests, vet, and build passed. Go 1.22.12 could not load go-runewidth v0.0.33, which requires Go 1.23.

Functional packages: `table`, `display` and `stream`. Licensed under [UPL 1.0](LICENSE).

## Render a table

```go
err := table.WriteSpaceTable(os.Stdout,
    []table.TableColumn{{Header: "File", Width: 12}, {Header: "State"}},
    [][]string{{"report.txt", "ready"}, {"notes.txt", "pending"}}, true)
```

Use `WritePipeTable` for pipe-separated columns. Column alignment and positive fixed widths are explicit; a zero width expands with the content. Tables preserve supplied values and use Unicode display width for layout. `NewSections` ensures one blank separator between logical sections without accumulating extra blank lines.

## Labels, paths and capture

`TargetLabel` removes ANSI/control characters, trims surrounding whitespace and truncates to 80 Unicode code points. Its optional unnamed text is trusted caller-supplied wording; the default is `<unnamed>`. Use this for display, not a globally unique identity: distinct inputs can produce the same label.

`RelativePath` computes display text using the current working directory and can reduce a path to its basename when a relative path cannot be represented. Keep the original path for filesystem operations; the result is not a sandbox or confidentiality boundary.

Frame, FrameWriter, Snapshot and Delivery describe output/capture interchange. They do not install a capture backend, change global stdout/stderr or choose a terminal renderer.

## Incremental layout

`NewSpaceTablePlan` and `Append` construct immutable candidate layouts. `Size` reports rendered UTF-8 bytes without rendering old rows again. `WithLayoutWorkBudget` bounds repeated wrapping work; zero means no explicit budget. Rejected candidates preserve the previous plan. Use the constructor before calling plan methods; a nil plan is not supported.

Table cells are not automatically sanitized for terminal-control sequences. Writer errors propagate and may leave partial output. Sections serializes calls through its own instance; separate wrappers sharing a writer still need external coordination. Immutability of a plan does not make its destination writer concurrency-safe.

See the generic [consumer example](examples/table/main.go), [contribution/comment conventions](CONTRIBUTING.md) and [architecture](docs/architecture.md).

## Directory layout

Implementation and focused tests live in table, display, stream responsibility directories. Runnable consumers live in examples/<purpose>. Existing root imports remain available as thin compatibility aliases for the published v0.1.0 API. New code imports the functional packages.

Functional imports: github.com/marcuoli/go-textoutput/table, /display and /stream. Run go run ./examples/table.
