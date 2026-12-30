package integration_test

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/images"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeNix stands in for `nix build`: it puts a disk image into the directory
// given by --out-link, or fails if FAKE_NIX_FAIL is set.
const fakeNix = `#!/bin/sh
if [ -n "$FAKE_NIX_FAIL" ]; then
	echo "fake nix: build failed" >&2
	exit 1
fi
while [ $# -gt 0 ]; do
	if [ "$1" = "--out-link" ]; then
		mkdir "$2" && echo "built disk" > "$2/nixos-image.qcow2"
		exit
	fi
	shift
done
echo "fake nix: no --out-link given" >&2
exit 1
`

var _ = Describe("Generations of a built image", func() {
	const (
		image = "minimal"
		older = "0000000001700000000"
	)
	var home string

	// addOlderGeneration adds a generation as an earlier build left it.
	addOlderGeneration := func() {
		GinkgoHelper()
		dir := filepath.Join(config.ImageGenerationsDir, image, older)
		Expect(os.MkdirAll(dir, 0o750)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "nixos.qcow2"), []byte("older disk"), 0o640)).To(Succeed())
	}

	build := func(name string) string {
		GinkgoHelper()
		built, err := images.Build(name)
		Expect(err).NotTo(HaveOccurred())
		return built
	}

	BeforeEach(func() {
		t := GinkgoT()

		// Resolve all paths below a temporary home, the way main does.
		home = t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("XDG_DATA_HOME", "")
		config.Setup()
		Expect(config.ImageGenerationsDir).To(HavePrefix(home))

		bin := t.TempDir()
		Expect(os.WriteFile(filepath.Join(bin, "nix"), []byte(fakeNix), 0o755)).To(Succeed())
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		t.Setenv("FAKE_NIX_FAIL", "")

		for _, name := range []string{image, "golang"} {
			source := filepath.Join(config.ImagesDir, name)
			Expect(os.MkdirAll(source, 0o750)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(source, "flake.nix"), []byte("{}"), 0o640)).To(Succeed())
		}
	})

	It("finds a generation that was just built", func() {
		built := build(image)

		Expect(generation.Exists(image, built)).To(BeTrue())
		Expect(generation.List(image)).To(ConsistOf(built))
		Expect(generation.Latest(image)).To(Equal(built))
	})

	It("stores the disk at the documented location", func() {
		if runtime.GOOS != "linux" {
			Skip("documented path is for Linux")
		}
		built := build(image)

		disk := filepath.Join(home, ".local/share/butze/imageGenerations", image, built, "nixos.qcow2")
		Expect(os.ReadFile(disk)).To(BeEquivalentTo("built disk\n"))
	})

	It("points machines at the disk of the latest generation", func() {
		addOlderGeneration()
		build(image)

		latest, err := generation.Latest(image)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile(images.GetMachineBackingPath(image, latest))).To(BeEquivalentTo("built disk\n"))
	})

	It("makes a new build the latest and keeps the existing generation", func() {
		addOlderGeneration()
		built := build(image)

		Expect(generation.Latest(image)).To(Equal(built))
		Expect(generation.List(image)).To(ConsistOf(older, built))
	})

	It("does not offer the generation of a failed build", func() {
		addOlderGeneration()
		GinkgoT().Setenv("FAKE_NIX_FAIL", "1")

		_, err := images.Build(image)
		Expect(err).To(HaveOccurred())

		Expect(generation.List(image)).To(ConsistOf(older))
		Expect(generation.Latest(image)).To(Equal(older))
	})

	It("falls back to the previous generation once the latest is deleted", func() {
		addOlderGeneration()
		built := build(image)

		Expect(generation.Delete(image, built)).To(Succeed())

		Expect(generation.Exists(image, built)).To(BeFalse())
		Expect(generation.Latest(image)).To(Equal(older))
	})

	It("can build the image again after all its generations are deleted", func() {
		addOlderGeneration()
		build(image)
		other := build("golang")

		Expect(generation.DeleteAll(image)).To(Succeed())
		Expect(generation.List(image)).To(BeEmpty())
		Expect(generation.List("golang")).To(ConsistOf(other))

		rebuilt := build(image)
		Expect(generation.Latest(image)).To(Equal(rebuilt))
	})
})
