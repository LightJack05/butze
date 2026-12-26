package images

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/util"
)

const (
	// Runs inside the container. It only references the fixed mount points
	// /src and /out, never host paths, so no untrusted data reaches the shell.
	containerBuildScript = `cd /tmp && nix build --no-write-lock-file '/src#nixosConfigurations.butze.config.system.build.images.qemu-efi' && cp -rL --no-preserve=mode result/*.qcow2 /out/nixos.qcow2`
	// Nix settings for the build container: flakes, and kvm for building the
	// image in a VM.
	containerNixConfig = "NIX_CONFIG=experimental-features = nix-command flakes\nextra-system-features = kvm"

	// Copies the image source $1 to $2 with symlinks resolved, as neither nix nor
	// a build container can follow links out of it (e.g. made by home-manager).
	// Files from the nix store are read-only, so make the copy removable.
	copySourceScript = `cp -rL "$1" "$2"; ret=$?; chmod -R u+w "$2"; exit $ret`

	// Runs on the host: $1 is the image source, $2 the generation directory and
	// $tmp a temporary directory for the result link.
	plainBuildScript = `nix build --no-write-lock-file "$1#nixosConfigurations.butze.config.system.build.images.qemu-efi" --out-link "$tmp/result" && cp -rL --no-preserve=mode "$tmp"/result/*.qcow2 "$2/nixos.qcow2"`
)

// Container tools for the podman and docker builder modes.
const (
	podmanCommand = "podman"
	dockerCommand = "docker"
)

// Build builds the image into a new generation, prints its name to stdout and
// returns it. On failure, the incomplete generation is removed.
func Build(imageName string) (generation string, err error) {
	exists, err := Exists(imageName)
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
	// Also removes the build's scratch space (the copied image source and, in
	// host mode, the result symlink, which would otherwise pin the image as a
	// nix GC root).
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
	tmp, err = os.MkdirTemp(os.TempDir(), "butze-build")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary directory for build: %w", err)
	}
	resolvedSource := filepath.Join(tmp, "src")
	if err := util.RunCmd(exec.CommandContext(ctx, "sh", "-c", copySourceScript, "butze-copy", imageSource, resolvedSource), false, true); err != nil {
		return "", fmt.Errorf("failed to copy source of image %s: %w", imageName, err)
	}
	command := constructBuildCommand(ctx, resolvedSource, imageDestination, tmp)

	if err := runBuildCommand(command); err != nil {
		return "", fmt.Errorf("unable to build image %s: %w", imageName, err)
	}

	return timestamp, nil
}

// getImagePath returns the image's source directory.
func getImagePath(imageName string) string {
	return filepath.Join(config.ImagesDir, imageName)
}

// getImageTimestamp returns a new generation name: the current Unix time,
// zero-padded so names sort chronologically.
func getImageTimestamp() string {
	return fmt.Sprintf("%019d", time.Now().Unix())
}

// getImageDestination returns the directory of the given generation.
func getImageDestination(imageName, timestamp string) string {
	// write into $IMAGEDIR/$IMAGE/timestamp/
	return filepath.Join(config.ImageGenerationsDir, imageName, timestamp)
}

// removeBuildTempDir removes the temp build directory, if one was created.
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
// directory, where host mode puts its result link.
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
		// Add a random string in order to prevent name collisions
		containerName := fmt.Sprintf("butze-build-%d-%s", os.Getpid(), rand.Text())
		cmd := exec.CommandContext(ctx, containerTool, "run", "--rm",
			"--name", containerName,
			"--device", "/dev/kvm",
			"-e", containerNixConfig,
			"-v", imagePath+":/src:ro",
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

// runBuildCommand runs the build, forwarding only its stderr.
func runBuildCommand(cmd *exec.Cmd) error {
	// Run returns an *exec.ExitError on a non-zero exit, so no separate exit code check is needed.
	// Only stderr is forwarded (nix and podman/docker report progress there),
	// so our stdout only carries the generation.
	if err := util.RunCmd(cmd, false, true); err != nil {
		return fmt.Errorf("image derivation build process failed (see output above for details): %w", err)
	}
	return nil
}
