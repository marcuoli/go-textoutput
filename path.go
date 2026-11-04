package textoutput

import (
	"os"
	"path/filepath"
)

// RelativePath returns a cleaned path suitable for human and JSON summaries.
// Absolute paths are made relative to the current directory when possible and
// are reduced to their basename when the platform cannot express that
// relationship, such as paths on different Windows volumes.
func RelativePath(path string) string {
	clean := filepath.Clean(path)
	if !filepath.IsAbs(clean) {
		return clean
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return filepath.Base(clean)
	}
	relative, err := filepath.Rel(workingDirectory, clean)
	if err != nil || filepath.IsAbs(relative) {
		return filepath.Base(clean)
	}
	return relative
}
