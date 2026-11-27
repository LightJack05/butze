package config

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	HomeDir             string
	ConfigDir           string
	DataDir             string
	ImagesDir           string
	ImageGenerationsDir string
	DisksDir            string
)

func Setup() {
	homeEnv := os.Getenv("HOME")
	if homeEnv == "" {
		panic("$HOME is empty!")
	}

	file, err := os.Stat(homeEnv)
	if err != nil {
		panic(fmt.Errorf("Cannot stat $HOME value '%s': %w", homeEnv, err))
	}
	if !file.IsDir() {
		panic(fmt.Errorf("$HOME value %s is not a directory.", homeEnv))
	}

	HomeDir = homeEnv
	DataDir = filepath.Join(HomeDir, butzeDataDir)
	ConfigDir = filepath.Join(HomeDir, butzeConfigDir)
	ImagesDir = filepath.Join(HomeDir, imagesSubDir)
	ImageGenerationsDir = filepath.Join(HomeDir, imageGenerationsSubDir)
	DisksDir = filepath.Join(HomeDir, disksSubDir)
}
