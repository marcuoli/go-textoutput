// Package testio supplies deterministic writer failures to package contract tests.
package testio

// ErrorWriter returns its configured non-nil failure without accepting bytes.
type ErrorWriter struct{ Err error }

// Write reports the configured failure.
func (w ErrorWriter) Write([]byte) (int, error) { return 0, w.Err }
