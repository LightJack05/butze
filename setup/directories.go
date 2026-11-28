package setup

import (
	"fmt"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/util"
)

func EnsureDirs() error {
	for _, dir := range []string{config.ImagesDir, config.ImageGenerationsDir, config.DisksDir} {
		if err := util.EnsureDir(dir); err != nil {
			return fmt.Errorf("creating required directories failed: %w", err)
		}
	}
	return nil
}
