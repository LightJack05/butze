// Package config holds butze's paths and its user configuration, loaded from config.yaml.
package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	// AppName names butze's config and data directories.
	AppName = "butze"
)

// Subdirectories of ConfigDir (images) and DataDir (generations, disks).
const (
	imagesSubDir           = "images/"
	imageGenerationsSubDir = "imageGenerations/"
	disksSubDir            = "disks/"
)

// Paths resolved by Setup. ConfigDir holds config.yaml and the images, DataDir
// the image generations and machine disks.
var (
	HomeDir             string
	ConfigDir           string
	DataDir             string
	ImagesDir           string
	ImageGenerationsDir string
	DisksDir            string
)

// MachineTemplate is the libvirt domain XML template machines are defined from.
//
//go:embed libvirt-linux.xml.gotmpl
var MachineTemplate string

// configFileName is the base name of the config file.
const configFileName = "config.yaml"

// configFilePath is the absolute path to the config file, set by setupDirs.
var configFilePath string

// CurrentConfig is the loaded configuration, set by Setup.
var CurrentConfig *Config

// File names of a machine's disks and of an image generation's base disk.
const (
	DiskOverlayName  = "overlay.qcow2"
	DiskDataName     = "data.qcow2"
	DiskBaseFileName = "nixos.qcow2"
)

// Setup resolves the paths and loads the config file. It must run before
// anything else uses this package.
func Setup() error {
	if err := setupDirs(); err != nil {
		return fmt.Errorf("unable to create required directories: %w", err)
	}
	if err := loadConfig(); err != nil {
		return fmt.Errorf("unable to load configuration: %w", err)
	}
	return nil
}

// setupDirs resolves the config and data directories of the current user.
func setupDirs() error {
	var err error
	HomeDir, err = os.UserHomeDir()
	if err != nil {
		return err
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	ConfigDir = filepath.Join(configDir, AppName)

	dataDir, err := userDataDir(HomeDir)
	if err != nil {
		return err
	}
	DataDir = filepath.Join(dataDir, AppName)

	ImagesDir = filepath.Join(ConfigDir, imagesSubDir)
	ImageGenerationsDir = filepath.Join(DataDir, imageGenerationsSubDir)
	DisksDir = filepath.Join(DataDir, disksSubDir)
	configFilePath = filepath.Join(ConfigDir, configFileName)
	return nil
}

// userDataDir returns the base data directory: XDG_DATA_HOME or ~/.local/share
// on Linux, the user config directory on macOS.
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
