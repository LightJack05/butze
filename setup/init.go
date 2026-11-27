package setup

import "fmt"

func EnsureSetup() error {
	if err := EnsureDirs(); err != nil {
		return fmt.Errorf("failed to setup machine: %w", err)
	}
	return nil
}
