package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

func loadOrCreateConfig() {
	data, err := os.ReadFile(configFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			createDefaultConfigFile()
			CurrentConfig = NewConfig()
			return
		}
	}
	config := &Config{}
	err = yaml.Unmarshal(data, config)
	if err != nil {
		panic(fmt.Errorf("Invalid config file: %w", err))
	}
	validateConfig(config)
	CurrentConfig = config
}

func createDefaultConfigFile() {
	data, err := yaml.Marshal(NewConfig())
	if err != nil {
		panic(err)
	}

	os.WriteFile(configFilePath, data, 0o640)
}

func validateConfig(config *Config) {
	switch config.BuilderMode {
	case BuilderModePodman, BuilderModeDocker, BuilderModeHost:
	default:
		panic(fmt.Errorf("invalid config value for 'buildermode': '%s': must be one of: 'podman', 'docker', 'host' (default)", config.BuilderMode))
	}
}
