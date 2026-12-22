package generation

import (
	"path/filepath"

	"github.com/LightJack05/butze/config"
)

// GetGenerationPath returns the directory of a generation.
func GetGenerationPath(image, generation string) string {
	return filepath.Join(config.ImageGenerationsDir, image, generation)
}
