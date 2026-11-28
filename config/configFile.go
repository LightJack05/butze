package config

type BuilderMode string

const (
	// Build images in podman
	BuilderModePodman = "podman"
	// Build images in docker
	BuilderModeDocker = "docker"
	// Build images on the host Nix
	BuilderModeHost = "host"
)

type Config struct {
	// Defines what tool to build images in.
	BuilderMode BuilderMode
}

func NewConfig() *Config {
	return &Config{
		BuilderMode: BuilderModeHost,
	}
}
