// Package integration_test tests butze's packages working together on a real
// filesystem, mostly by running the compiled binary. External tools are replaced
// by the fakes in fakes_test.go, so it needs neither nix nor libvirt.
package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

func TestIntegration(t *testing.T) {
	RegisterFailHandler(Fail)
	SetDefaultEventuallyTimeout(10 * time.Second)
	RunSpecs(t, "Integration Suite", Label("integration"))
}

var (
	// butzePath is the compiled binary, shared by all parallel processes.
	butzePath string
	// home is the temporary home directory of the current spec.
	home string
	// domainsDir is where the fake virsh keeps its VMs.
	domainsDir string
)

var _ = SynchronizedBeforeSuite(func() []byte {
	path, err := gexec.Build("github.com/LightJack05/butze")
	Expect(err).NotTo(HaveOccurred())
	return []byte(path)
}, func(path []byte) {
	butzePath = string(path)
})

var _ = SynchronizedAfterSuite(func() {}, gexec.CleanupBuildArtifacts)

// Every spec gets its own home directory and its own set of fake tools.
var _ = BeforeEach(func() {
	t := GinkgoT()

	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	Expect(config.Setup()).NotTo(HaveOccurred())
	Expect(config.ImageGenerationsDir).To(HavePrefix(home))

	bin := t.TempDir()
	for name, script := range fakeTools {
		Expect(os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755)).To(Succeed())
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	domainsDir = t.TempDir()
	t.Setenv("FAKE_VIRSH_DIR", domainsDir)
	t.Setenv("FAKE_FAIL", "")
})

// start starts butze with the given stdin, without waiting for it to exit.
func start(stdin string, args ...string) *gexec.Session {
	GinkgoHelper()
	cmd := exec.Command(butzePath, args...)
	cmd.Stdin = strings.NewReader(stdin)
	session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { session.Kill().Wait() })
	return session
}

// run runs butze, which has to succeed, and returns its stdout.
func run(args ...string) string {
	GinkgoHelper()
	session := start("", args...)
	Eventually(session).Should(gexec.Exit(0))
	return string(session.Out.Contents())
}

// runFailing runs butze, which has to fail, and returns its stderr.
func runFailing(args ...string) string {
	GinkgoHelper()
	session := start("", args...)
	Eventually(session).Should(gexec.Exit())
	Expect(session.ExitCode()).NotTo(BeZero(), "butze %v should have failed", args)
	return string(session.Err.Contents())
}

// writeFile creates a file and its parent directories.
func writeFile(path, content string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(path), 0o750)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0o640)).To(Succeed())
}

// writeConfig sets the content of config.yaml.
func writeConfig(content string) {
	GinkgoHelper()
	writeFile(filepath.Join(config.ConfigDir, "config.yaml"), content)
}

// addImage adds an image configuration.
func addImage(name string) {
	GinkgoHelper()
	writeFile(filepath.Join(config.ImagesDir, name, "flake.nix"), "{}")
}

// addGeneration adds a generation, as an earlier build left it.
func addGeneration(image, name string) {
	GinkgoHelper()
	writeFile(generationDisk(image, name), "existing disk\n")
}

func generationDisk(image, name string) string {
	return filepath.Join(config.ImageGenerationsDir, image, name, "nixos.qcow2")
}
