package images

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/util"
)

const (
	nixosImage = "nixos/nix:latest"
	// Runs inside the container. It only references the fixed mount points
	// /src and /out, never host paths, so no untrusted data reaches the shell.
	containerBuildScript = `cd /tmp && nix build --no-write-lock-file '/src#nixosConfigurations.butze.config.system.build.images.qemu-efi' && cp -rL --no-preserve=mode result/*.qcow2 /out/nixos.qcow2`
	containerNixConfig   = "NIX_CONFIG=experimental-features = nix-command flakes\nextra-system-features = kvm"

	plainBuildScript = `nix build --no-write-lock-file "$1#nixosConfigurations.butze.config.system.build.images.qemu-efi" --out-link "$tmp/result" && cp -rL --no-preserve=mode "$tmp"/result/*.qcow2 "$2/nixos.qcow2"`
)

const (
	podmanCommand = "podman"
	dockerCommand = "docker"
)

func Build(imageName string) (string, error) {
	exists, err := isImageExists(imageName)
	if err != nil {
		return "", fmt.Errorf("failed to build image: %w", err)
	}
	if !exists {
		return "", fmt.Errorf("failed to build image: %s not found in images.", imageName)
	}
	timestamp := getImageTimestamp()
	imageSource := getImagePath(imageName)
	imageDestination := getImageDestination(imageName, timestamp)
	if err := util.EnsureDir(imageDestination); err != nil {
		return "", fmt.Errorf("failed to build image: %w", err)
	}
	command, err := constructBuildCommand(imageSource, imageDestination)
	if err != nil {
		return "", fmt.Errorf("failed to build image: %w", err)
	}

	if err := runBuildCommand(command); err != nil {
		return "", fmt.Errorf("unable to build image %s: %w", imageName, err)
	}

	// Print the generation so another program can use it.
	fmt.Printf("%s\n", timestamp)
	return timestamp, nil
}

func isImageExists(imageName string) (bool, error) {
	images, err := List()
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

func constructBuildCommand(imagePath, destinationPath string) (*exec.Cmd, error) {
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
	), nil
plain:
	// temp dir to build in
	tmp, err := os.MkdirTemp(os.TempDir(), "butze-build")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary directory for build: %w", err)
	}
	cmd := exec.Command("sh", "-c", plainBuildScript, "butze-build", imagePath, destinationPath)
	cmd.Env = append(os.Environ(), "tmp="+tmp)
	return cmd, nil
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
