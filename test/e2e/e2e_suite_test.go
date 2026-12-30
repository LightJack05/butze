//go:build e2e

// Package e2e_test tests the compiled binary against real nix and libvirt: it
// builds images and boots machines from them.
//
// It needs a host that is set up as described in docs/15-setup, and a few
// minutes. Everything happens in a temporary home directory with its own libvirt
// sessions, so your own images and machines are not touched.
//
// The build tag keeps it out of 'go test ./...'. Run it with 'make test-e2e'.
package e2e_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

func TestE2E(t *testing.T) {
	RegisterFailHandler(Fail)
	// Enough for booting or shutting down a machine on a slow CI runner.
	SetDefaultEventuallyTimeout(5 * time.Minute)
	SetDefaultEventuallyPollingInterval(time.Second)
	RunSpecs(t, "E2E Suite", Label("e2e"))
}

const configFile = `
ssh_user: dev
vm_defaults:
  image: first
  memory_mb: 1024
`

// imageFlake is the flake of a test image. It takes the path of this repository
// and the name of the image, which machines can read from /etc/image.
// The empty password lets the specs connect via SSH without any keys.
const imageFlake = `{
    inputs.butze.url = "git+file://%s?shallow=1";
    inputs.nixpkgs.follows = "butze/nixpkgs";

    outputs = { nixpkgs, butze, ... }: {
        nixosConfigurations.butze = nixpkgs.lib.nixosSystem {
            system = "x86_64-linux";
            modules = [
                butze.nixosModules.butze
                butze.nixosModules.butze-user
                {
                    environment.etc.image.text = "%s";
                    users.users.dev.initialPassword = nixpkgs.lib.mkForce "";
                    services.openssh.settings.PermitEmptyPasswords = true;
                    security.pam.services.sshd.allowNullPassword = true;
                    # Not needed here, and makes the image smaller.
                    documentation.enable = false;
                    nix.enable = false;
                }
            ];
        };
    };
}
`

var (
	// butzePath is the compiled binary, shared by all parallel processes.
	butzePath string
	// sharedHome is the temporary home directory the images are built in.
	sharedHome string
	// home is the temporary home directory of the current parallel process, and
	// contains the images from sharedHome. Every process has its own libvirt
	// session, so specs don't see the machines of other specs.
	home string
)

// The first process builds butze and the images "first" and "second", which all
// specs use.
var _ = SynchronizedBeforeSuite(func() []byte {
	path, err := gexec.Build("github.com/LightJack05/butze")
	Expect(err).NotTo(HaveOccurred())
	butzePath = path

	// Not in /tmp, which is often kept in memory: the images take a few GB.
	sharedHome, err = os.MkdirTemp("/var/tmp", "butze-e2e-")
	Expect(err).NotTo(HaveOccurred())
	useHome(sharedHome)

	repo, err := filepath.Abs("../..")
	Expect(err).NotTo(HaveOccurred())
	writeFile(filepath.Join(sharedHome, ".config/butze/config.yaml"), configFile)
	for _, image := range []string{"first", "second"} {
		writeFile(filepath.Join(sharedHome, ".config/butze/images", image, "flake.nix"), fmt.Sprintf(imageFlake, repo, image))
	}
	Eventually(start("image", "build", "first", "second"), "30m").Should(gexec.Exit(0))

	return []byte(butzePath + "\n" + sharedHome)
}, func(data []byte) {
	_, err := fmt.Sscan(string(data), &butzePath, &sharedHome)
	Expect(err).NotTo(HaveOccurred())

	home = filepath.Join(sharedHome, fmt.Sprintf("process-%d", GinkgoParallelProcess()))
	for _, shared := range []string{".config/butze", ".local/share/butze/imageGenerations"} {
		link := filepath.Join(home, shared)
		Expect(os.MkdirAll(filepath.Dir(link), 0o755)).To(Succeed())
		Expect(os.Symlink(filepath.Join(sharedHome, shared), link)).To(Succeed())
	}
	useHome(home)
})

var _ = SynchronizedAfterSuite(func() {}, func() {
	gexec.CleanupBuildArtifacts()
	if sharedHome != "" {
		Expect(os.RemoveAll(sharedHome)).To(Succeed())
	}
})

// nixCache is nix's normal cache. We keep using it, so nix doesn't download
// nixpkgs every time.
var nixCache = func() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	return filepath.Join(cache, "nix")
}()

// useHome points butze and the tools it uses to the given home directory.
func useHome(home string) {
	GinkgoHelper()
	// Libvirt keeps its sockets here, so this is what gives us our own session.
	runtimeDir := filepath.Join(home, "run")
	Expect(os.MkdirAll(runtimeDir, 0o700)).To(Succeed())

	for name, value := range map[string]string{
		"HOME":                home,
		"XDG_CONFIG_HOME":     "",
		"XDG_DATA_HOME":       "",
		"XDG_CACHE_HOME":      "",
		"XDG_RUNTIME_DIR":     runtimeDir,
		"LIBVIRT_DEFAULT_URI": "qemu:///session",
		"NIX_CACHE_HOME":      nixCache,
		"NIX_CONFIG":          "extra-experimental-features = nix-command flakes",
	} {
		Expect(os.Setenv(name, value)).To(Succeed())
	}
}

// start starts butze, without waiting for it to exit.
func start(args ...string) *gexec.Session {
	GinkgoHelper()
	session, err := gexec.Start(exec.Command(butzePath, args...), GinkgoWriter, GinkgoWriter)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { session.Kill().Wait() })
	return session
}

// run runs butze, which has to succeed, and returns its stdout.
func run(args ...string) string {
	GinkgoHelper()
	session := start(args...)
	Eventually(session).Should(gexec.Exit(0))
	return string(session.Out.Contents())
}

// runFailing runs butze, which has to fail, and returns its stderr.
func runFailing(args ...string) string {
	GinkgoHelper()
	session := start(args...)
	Eventually(session).Should(gexec.Exit())
	Expect(session.ExitCode()).NotTo(BeZero(), "butze %v should have failed", args)
	return string(session.Err.Contents())
}

// create creates a machine, which is deleted after the spec.
func create(name string, args ...string) {
	GinkgoHelper()
	DeferCleanup(func() {
		// Fails if the spec has already deleted the machine, which is fine.
		_ = exec.Command(butzePath, "delete", "--force", name).Run()
	})
	run(append([]string{"create", name}, args...)...)
}

// stop shuts a machine down, and waits until it is off.
func stop(name string) {
	GinkgoHelper()
	run("stop", name)
	Eventually(func() string { return run("list", "--power-state", "off", "--names-only") }).Should(ContainLine(name))
}

// ContainLine matches output that has a line with exactly this content.
func ContainLine(line string) OmegaMatcher {
	return MatchRegexp(`(?m)^` + line + `$`)
}

// virsh runs virsh directly, to check on butze.
func virsh(stdin string, args ...string) string {
	GinkgoHelper()
	cmd := exec.Command("virsh", args...)
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stderr = GinkgoWriter
	out, err := cmd.Output()
	Expect(err).NotTo(HaveOccurred())
	return string(out)
}

// writeFile creates a file and its parent directories.
func writeFile(path, content string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
}
