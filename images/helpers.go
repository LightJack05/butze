package images

import (
	"path"

	"github.com/LightJack05/butze/config"
)

func GetMachineBackingPath(image, generation string) string {
	return path.Join(config.ImageGenerationsDir, image, generation, config.DiskBaseFileName)
}

