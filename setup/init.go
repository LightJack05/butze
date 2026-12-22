// Package setup prepares the host for butze, e.g. its directories.
package setup

import "fmt"

// EnsureSetup prepares everything butze needs before running a command.
func EnsureSetup() error {
	if err := EnsureDirs(); err != nil {
		return fmt.Errorf("failed to setup machine: %w", err)
	}
	return nil
}
