package config

// Will be exposed as absolute paths
const butzeDataDir = ".local/share/butze/"
const butzeConfigDir = ".config/butze/"
const (
	imagesSubDir           = butzeConfigDir + "images/"
	imageGenerationsSubDir = butzeDataDir + "imageGenerations/"
	disksSubDir            = butzeDataDir + "disks/"
)

const (
	DiskOverlayName = "overlay.qcow2"
	DiskDataName    = "data.qcow2"
)
