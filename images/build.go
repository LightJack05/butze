package images

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/util"
)

const (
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

func Build(imageName string) (generation string, err error) {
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
	// The parent may already exist; the generation dir itself must not, so a
	// build only ever writes into (and on failure deletes) a dir it created.
	if err := util.EnsureDir(filepath.Dir(imageDestination)); err != nil {
		return "", fmt.Errorf("failed to build image: %w", err)
	}
	if err := os.Mkdir(imageDestination, 0o750); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("failed to build image: generation %s of %s already exists (another build started in the same second?): %w", timestamp, imageName, err)
		}
		return "", fmt.Errorf("failed to build image: %w", err)
	}
	// Cancelled on Ctrl+C/SIGTERM so the build (and its container) is torn down.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Remove the generation directory unless the build produced a usable disk,
	// so failed or interrupted builds don't linger as invalid generations.
	// Deferred after stop() so it runs while signals are still trapped.
	// Also removes the build's scratch space (e.g. the host-mode temp dir,
	// whose result symlink would otherwise pin the image as a nix GC root).
	var tmp string
	defer func() {
		if err == nil {
			if _, statErr := os.Stat(filepath.Join(imageDestination, config.DiskBaseFileName)); statErr != nil {
				err = fmt.Errorf("unable to build image %s: build did not produce %s: %w", imageName, config.DiskBaseFileName, statErr)
			}
		}
		cleanupErr := removeBuildTempDir(tmp)
		if err == nil {
			// The image itself is fine, so don't fail the build over leftover scratch space.
			if cleanupErr != nil {
				fmt.Fprintf(os.Stderr, "WARNING: %v\n", cleanupErr)
			}
			// Print the generation so another program can use it.
			fmt.Printf("%s\n", timestamp)
			return
		}
		if cleanupErr != nil {
			err = fmt.Errorf("%w (additionally, %w)", err, cleanupErr)
		}
		generation = ""
		if rmErr := os.RemoveAll(imageDestination); rmErr != nil {
			err = fmt.Errorf("%w (additionally, failed to clean up incomplete image generation %s: %w)", err, imageDestination, rmErr)
		}
	}()
	if config.CurrentConfig.BuilderMode == config.BuilderModeHost {
		tmp, err = os.MkdirTemp(os.TempDir(), "butze-build")
		if err != nil {
			return "", fmt.Errorf("failed to create temporary directory for build: %w", err)
		}
	}
	command := constructBuildCommand(ctx, imageSource, imageDestination, tmp)

	if err := runBuildCommand(command); err != nil {
		return "", fmt.Errorf("unable to build image %s: %w", imageName, err)
	}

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

// removeBuildTempDir removes the host-mode temp build directory, if one was created.
func removeBuildTempDir(tmp string) error {
	if tmp == "" {
		return nil
	}
	if err := os.RemoveAll(tmp); err != nil {
		return fmt.Errorf("failed to remove temporary build directory %s: %w", tmp, err)
	}
	return nil
}

// constructBuildCommand returns the build command. tmp is the temp build
// directory and is only used in host mode.
func constructBuildCommand(ctx context.Context, imagePath, destinationPath, tmp string) *exec.Cmd {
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
	{
		// The container runs detached from our process tree, so signals to the
		// client never reach the build. Name it so it can be killed on cancel.
		containerName := fmt.Sprintf("butze-build-%d", os.Getpid())
		cmd := exec.CommandContext(ctx, containerTool, "run", "--rm",
			"--name", containerName,
			"--device", "/dev/kvm",
			"-e", containerNixConfig,
			"-v", imagePath+":/src",
			"-v", destinationPath+":/out",
			config.CurrentConfig.BuilderImage,
			"sh", "-c", containerBuildScript,
		)
		cmd.Cancel = func() error {
			return exec.Command(containerTool, "kill", containerName).Run()
		}
		return cmd
	}
plain:
	cmd := exec.CommandContext(ctx, "sh", "-c", plainBuildScript, "butze-build", imagePath, destinationPath)
	cmd.Env = append(os.Environ(), "tmp="+tmp)
	return cmd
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
