package textoutput

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRelativePathCleansRelativePath(t *testing.T) {
	t.Parallel()

	want := filepath.Join("output", "report.out")
	if got := RelativePath(filepath.Join(".", "output", "report.out")); got != want {
		t.Fatalf("RelativePath() = %q, want %q", got, want)
	}
}

func TestRelativePathDoesNotExposeAbsoluteWorkingDirectory(t *testing.T) {
	t.Parallel()

	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}
	want := filepath.Join("output", "report.out")
	if got := RelativePath(filepath.Join(workingDirectory, want)); got != want {
		t.Fatalf("RelativePath() = %q, want %q", got, want)
	}
}
