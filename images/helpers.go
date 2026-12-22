package images

import (
	"path"

	"github.com/LightJack05/butze/config"
)

// GetMachineBackingPath returns the base disk of a generation, which machine
// overlays use as their backing file.
func GetMachineBackingPath(image, generation string) string {
	return path.Join(config.ImageGenerationsDir, image, generation, config.DiskBaseFileName)
}
