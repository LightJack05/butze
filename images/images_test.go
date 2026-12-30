package images_test

import (
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/images"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Image names", func() {
	It("may contain letters, digits, '.', '_' and '-'", func() {
		for _, name := range []string{"minimal", "Go_1.27-dev", "9front", "a"} {
			Expect(images.ValidateImageName(name)).To(Succeed(), "name %q", name)
		}
	})

	It("must not contain anything else, or start with a symbol", func() {
		for _, name := range []string{"", ".", "..", ".hidden", "-flag", "_a", "a/b", "../a", "a:b", "a#b", "a?b", "a b", "a\n", "ä"} {
			Expect(images.ValidateImageName(name)).NotTo(Succeed(), "name %q", name)
		}
	})
})

var _ = Describe("Generation names", func() {
	It("are timestamps", func() {
		Expect(images.ValidateGenerationName("0000000001798249005")).To(Succeed())
	})

	It("must not contain anything but digits", func() {
		for _, name := range []string{"", "latest", "-1", "1.5", "..", "1/2", "1 ", "1\n"} {
			Expect(images.ValidateGenerationName(name)).NotTo(Succeed(), "name %q", name)
		}
	})
})

var _ = Describe("Images", func() {
	// makeImage creates a directory in the images dir containing the given files.
	makeImage := func(name string, files ...string) {
		GinkgoHelper()
		dir := filepath.Join(config.ImagesDir, name)
		Expect(os.Mkdir(dir, 0o750)).To(Succeed())
		for _, file := range files {
			Expect(os.WriteFile(filepath.Join(dir, file), nil, 0o640)).To(Succeed())
		}
	}

	BeforeEach(func() {
		original := config.ImagesDir
		DeferCleanup(func() { config.ImagesDir = original })
		config.ImagesDir = GinkgoT().TempDir()
	})

	It("lists every directory with a flake.nix", func() {
		makeImage("minimal", "flake.nix", "packages.nix")
		makeImage("golang", "flake.nix")

		Expect(images.List()).To(ConsistOf("minimal", "golang"))
	})

	It("lists nothing if there are no images", func() {
		Expect(images.List()).To(BeEmpty())
	})

	It("ignores everything that is not an image", func() {
		makeImage("minimal", "flake.nix")
		makeImage("no-flake", "packages.nix")
		makeImage(".hidden", "flake.nix")
		Expect(os.WriteFile(filepath.Join(config.ImagesDir, "file"), nil, 0o640)).To(Succeed())
		Expect(os.Symlink(filepath.Join(config.ImagesDir, "minimal"), filepath.Join(config.ImagesDir, "link"))).To(Succeed())

		Expect(images.List()).To(ConsistOf("minimal"))
	})

	It("finds an image whose flake.nix is a symlink", func() {
		makeImage("minimal", "real.nix")
		Expect(os.Symlink("real.nix", filepath.Join(config.ImagesDir, "minimal", "flake.nix"))).To(Succeed())

		Expect(images.List()).To(ConsistOf("minimal"))
	})

	It("fails if the images directory cannot be read", func() {
		config.ImagesDir = filepath.Join(config.ImagesDir, "missing")

		_, err := images.List()
		Expect(err).To(HaveOccurred())
		_, err = images.Exists("minimal")
		Expect(err).To(HaveOccurred())
	})

	It("reports whether an image exists", func() {
		makeImage("minimal", "flake.nix")
		makeImage("no-flake")

		Expect(images.Exists("minimal")).To(BeTrue())
		Expect(images.Exists("no-flake")).To(BeFalse())
		Expect(images.Exists("golang")).To(BeFalse())
		Expect(images.Exists("")).To(BeFalse())
		Expect(images.Exists("../minimal")).To(BeFalse())
	})
})
