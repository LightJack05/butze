package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/images"
	"github.com/LightJack05/butze/util"
)

const (
	nixosImage = "nixos/nix:latest"
	// Runs inside the container. It only references the fixed mount points
	// /src and /out, never host paths, so no untrusted data reaches the shell.
	containerBuildScript = `cd /tmp && nix build '/src#nixosConfigurations.butze.config.system.build.images.qemu-efi' && cp -rL --no-preserve=mode result/*.qcow2 /out/nixos.qcow2`
	containerNixConfig   = "NIX_CONFIG=experimental-features = nix-command flakes\nextra-system-features = kvm"

	// Constant script for host builds. The image source and destination are
	// passed as positional parameters ($1, $2) and only ever expanded inside
	// double quotes, so the shell never parses them as code. The out-link goes
	// into a private temp dir instead of the shared /tmp/result.
	plainBuildScript = `tmp="$(mktemp -d)" || exit 1
trap 'rm -rf "$tmp"' EXIT
nix build "$1#nixosConfigurations.butze.config.system.build.images.qemu-efi" --out-link "$tmp/result" &&
cp -rL --no-preserve=mode "$tmp"/result/*.qcow2 "$2/nixos.qcow2"`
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
	timestamp := getImageTimestamp()
	imageSource := getImagePath(c.Image)
	imageDestination := getImageDestination(c.Image, timestamp)
	if err := util.EnsureDir(imageDestination); err != nil {
		return fmt.Errorf("failed to build image: %w", err)
	}
	command := constructBuildCommand(imageSource, imageDestination)

	util.PrintIfNotQuiet(c.Quiet, os.Stderr, "Deriving image %s into generation timestamp %s...\n", c.Image, timestamp)

	if err := runBuildCommand(command); err != nil {
		return fmt.Errorf("unable to build image %s: %w", c.Image, err)
	}
	util.PrintIfNotQuiet(c.Quiet, os.Stderr, "Derived image %s into generation timestamp %s.\n", c.Image, timestamp)
	// Print the generation so another program can use it.
	fmt.Printf("%s\n", timestamp)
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

func getImageTimestamp() string {
	return fmt.Sprintf("%019d", time.Now().Unix())
}

func getImageDestination(imageName, timestamp string) string {
	// write into $IMAGEDIR/$IMAGE/timestamp/
	return filepath.Join(config.ImageGenerationsDir, imageName, timestamp)
}

func constructBuildCommand(imagePath, destinationPath string) *exec.Cmd {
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
	return exec.Command(containerTool, "run", "--rm",
		"--device", "/dev/kvm",
		"-e", containerNixConfig,
		"-v", imagePath+":/src",
		"-v", destinationPath+":/out",
		nixosImage,
		"sh", "-c", containerBuildScript,
	)
plain:
	// The argument after the script becomes $0; the paths become $1 and $2.
	return exec.Command("sh", "-c", plainBuildScript, "butze-build", imagePath, destinationPath)
}

func runBuildCommand(cmd *exec.Cmd) error {
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("image derivation build process failed: %w", err)
	}
	if cmd.ProcessState.ExitCode() != 0 {
		return fmt.Errorf("build process exited with non-zero exit code (see output above for details).")
	}
	return nil
}
