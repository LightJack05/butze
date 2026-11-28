package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/images"
)

const (
	containerToolBuildCommand = `
%s run --rm -it \
    --device /dev/kvm \
    -e NIX_CONFIG="experimental-features = nix-command flakes 
extra-system-features = kvm" \
    -v '%s':/src \
    -v '%s':/out \
    nixos/nix:latest \
    sh -c \"cd /tmp && nix build '/src#nixosConfigurations.devbox.config.system.build.images.qemu-efi' && cp -rL --no-preserve=mode result/*.qcow2 /out/nixos.qcow2\"
	`
	plainBuildCommand = `
    cd /tmp && nix build '%s#nixosConfigurations.devbox.config.system.build.images.qemu-efi' && cp -rL --no-preserve=mode result/*.qcow2 %s/nixos.qcow2
	`
)

const (
	podmanCommand = "podman"
	dockerCommand = "docker"
)

func (c *UpdateImageCmd) Run() error {
	exists, err := isImageExists(c.Image)
	if err != nil {
		return fmt.Errorf("failed to build image: %w", err)
	}
	if !exists {
		return fmt.Errorf("failed to build image: %s not found in images.", c.Image)
	}
	command := constructBuildCommand(getImagePath(c.Image), getImageDestination(c.Image))
	if err := runBuildCommand(command); err != nil {
		return fmt.Errorf("unable to build image %s: %w", c.Image, err)
	}
	return nil
}

func isImageExists(imageName string) (bool, error) {
	images, err := images.List()
	if err != nil {
		return false, fmt.Errorf("failed to check if image exists: %w", err)
	}
	return slices.Contains(images, imageName), nil
}

func getImagePath(imageName string) string {
	return filepath.Join(config.ImagesDir, imageName)
}

func getImageDestination(imageName string) string {
	now := time.Now()
	timestampString := fmt.Sprintf("%019d", now.Unix())
	// write into $IMAGEDIR/$IMAGE/timestamp/
	return filepath.Join(config.ImageGenerationsDir, imageName, timestampString)
}

func constructBuildCommand(imagePath, destinationPath string) string {
	var containerTool string
	switch config.CurrentConfig.BuilderMode {
	case config.BuilderModeDocker:
		containerTool = dockerCommand
		goto container
	case config.BuilderModePodman:
		containerTool = podmanCommand
		goto container
	case config.BuilderModeHost:
		goto plain
	default:
		panic("unable to construct build command: unknown mode?!")
	}
container:
	return fmt.Sprintf(containerToolBuildCommand, containerTool, imagePath, destinationPath)
plain:
	return fmt.Sprintf(plainBuildCommand, imagePath, destinationPath)
}

func runBuildCommand(command string) error {
	fmt.Println("Running:")
	fmt.Println(command)
	return nil
}
