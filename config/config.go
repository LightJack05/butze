package config

import (
	"fmt"
	"os"
)

var (
	HomeDir string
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
}
