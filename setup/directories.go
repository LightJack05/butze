package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
)

func EnsureDirs() error {
	for _, dir := range []string{config.ImagesSubDir, config.ImageGenerationsSubDir, config.DisksSubDir} {
		if err := ensureDirInHome(dir); err != nil {
			return fmt.Errorf("creating required directories failed: %w", err)
		}
	}
	return nil
}

func ensureDirInHome(path string) error {
	path = filepath.Join(config.HomeDir, path)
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
