// Package textoutput renders Unicode-aware plain-text tables and output sections.
//
// Writers accept io.Writer, so output can target terminals, buffers or files.
// Table functions format supplied text; callers must sanitize untrusted cell
// contents when terminal-control safety is required. TargetLabel provides a
// bounded display-label sanitizer, not a complete arbitrary-output sanitizer.
//
// SpaceTablePlan supports immutable candidate layouts with an explicit repeated
// layout-work budget. The budget measures input bytes revisited during wrapping;
// it is not a total-memory or wall-clock limit. Capture interfaces describe frames
// and snapshots without selecting a terminal, capture backend or application UI.
package textoutput
