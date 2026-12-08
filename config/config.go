package config

import (
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
)

const (
	AppName = "butze"
)

const (
	imagesSubDir           = "images/"
	imageGenerationsSubDir = "imageGenerations/"
	disksSubDir            = "disks/"
)

var (
	HomeDir             string
	ConfigDir           string
	DataDir             string
	ImagesDir           string
	ImageGenerationsDir string
	DisksDir            string
)

//go:embed libvirt-linux.xml.gotmpl
var MachineTemplate string

// Base filename of the config file, e.g. "config.yaml"
const configFileName = "config.yaml"

// Absolute path to the config file
var configFilePath string

var CurrentConfig *Config

const (
	DiskOverlayName  = "overlay.qcow2"
	DiskDataName     = "data.qcow2"
	DiskBaseFileName = "nixos.qcow2"
)

func Setup() {
	setupDirs()
	loadOrCreateConfig()
}

func setupDirs() {
	var err error
	HomeDir, err = os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}
	ConfigDir = filepath.Join(configDir, AppName)

	dataDir, err := userDataDir(HomeDir)
	if err != nil {
		panic(err)
	}
	DataDir = filepath.Join(dataDir, AppName)

	ImagesDir = filepath.Join(ConfigDir, imagesSubDir)
	ImageGenerationsDir = filepath.Join(DataDir, imageGenerationsSubDir)
	DisksDir = filepath.Join(DataDir, disksSubDir)
	configFilePath = filepath.Join(ConfigDir, configFileName)
}

func userDataDir(home string) (string, error) {
	if runtime.GOOS == "darwin" {
		return os.UserConfigDir()
	}
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return dir, nil
	}
	// We're on Linux, and no other variable is set. Default to ~/.local/share/
	return filepath.Join(home, ".local", "share"), nil
}
