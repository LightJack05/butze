package generation_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGeneration(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Generation Unit Suite", Label("unit"))
}

const (
	testImage = "minimal"

	oldest = "0000000001700000000"
	middle = "0000000001750000000"
	newest = "0000000001798249005"
)

// Every spec gets its own empty generations directory, so no spec can touch the
// real one of the user running the tests.
var _ = BeforeEach(func() {
	original := config.ImageGenerationsDir
	DeferCleanup(func() { config.ImageGenerationsDir = original })
	config.ImageGenerationsDir = filepath.Join(GinkgoT().TempDir(), "imageGenerations")
	Expect(os.Mkdir(config.ImageGenerationsDir, 0o750)).To(Succeed())
})

// makeDir creates <generations dir>/<image>/<name> without a base disk.
func makeDir(image, name string) string {
	GinkgoHelper()
	path := filepath.Join(config.ImageGenerationsDir, image, name)
	Expect(os.MkdirAll(path, 0o750)).To(Succeed())
	return path
}

// makeGeneration creates a directory containing a base disk.
func makeGeneration(image, name string) string {
	GinkgoHelper()
	path := makeDir(image, name)
	Expect(os.WriteFile(filepath.Join(path, "nixos.qcow2"), []byte("disk"), 0o640)).To(Succeed())
	return path
}

// captureStderr returns everything f writes to stderr.
func captureStderr(f func()) string {
	GinkgoHelper()
	file, err := os.Create(filepath.Join(GinkgoT().TempDir(), "stderr"))
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()

	original := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = original }()
	f()

	_, err = file.Seek(0, io.SeekStart)
	Expect(err).NotTo(HaveOccurred())
	output, err := io.ReadAll(file)
	Expect(err).NotTo(HaveOccurred())
	return string(output)
}

// Names that would leave the generations directory, or that the documented
// naming rules forbid.
var (
	invalidImageNames      = []string{"", ".", "..", "../minimal", "a/b", "/etc", "-flag", "a:b", "a#b", "a b", "minimal\n"}
	invalidGenerationNames = []string{"", ".", "..", "../" + oldest, oldest + "/..", "/etc", "-1", "latest", "12a", "1 2", oldest + "\n"}
)
