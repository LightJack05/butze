package generation

import (
	"path/filepath"

	"github.com/LightJack05/butze/config"
)

func GetGenerationPath(image, generation string) string {
	return filepath.Join(config.ImageGenerationsDir, image, generation)
}
