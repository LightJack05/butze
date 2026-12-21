package machine

import (
	"path"

	"github.com/LightJack05/butze/config"
)

func GetMachineOverlayPath(machineName string) string {
	return path.Join(config.DisksDir, machineName, config.DiskOverlayName)
}

func GetMachineDataDiskPath(machineName string) string {
	return path.Join(config.DisksDir, machineName, config.DiskDataName)
}
