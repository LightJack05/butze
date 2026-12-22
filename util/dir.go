package util

import (
	"errors"
	"fmt"
	"os"
)

// EnsureDir creates path and its parents if it doesn't exist, and fails if it
// exists but isn't a directory.
func EnsureDir(path string) error {
	file, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := os.MkdirAll(path, 0o750); err != nil {
				return fmt.Errorf("failed to create requried directory '%s': %w", path, err)
			}
			return nil
		} else {
			return fmt.Errorf("cannot stat %s: %w", path, err)
		}
	}
	if !file.IsDir() {
		return fmt.Errorf("cannot create directory at %s: exists, but is not of type directory.", path)
	}
	return nil
}
