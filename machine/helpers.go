package machine

import (
	"path"

	"github.com/LightJack05/butze/config"
)

// GetMachineOverlayPath returns the path of the machine's overlay (root) disk.
func GetMachineOverlayPath(machineName string) string {
	return path.Join(config.DisksDir, machineName, config.DiskOverlayName)
}

// GetMachineDataDiskPath returns the path of the machine's persistent data disk.
func GetMachineDataDiskPath(machineName string) string {
	return path.Join(config.DisksDir, machineName, config.DiskDataName)
}
