package integration_test

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/LightJack05/butze/generation"
	"github.com/LightJack05/butze/images"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Generations of a built image", func() {
	const (
		image = "minimal"
		older = "0000000001700000000"
	)

	// addOlderGeneration adds a generation as an earlier build left it.
	addOlderGeneration := func() {
		GinkgoHelper()
		addGeneration(image, older)
	}

	build := func(name string) string {
		GinkgoHelper()
		built, err := images.Build(name)
		Expect(err).NotTo(HaveOccurred())
		return built
	}

	BeforeEach(func() {
		addImage(image)
		addImage("golang")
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
		Expect(os.ReadFile(disk)).To(BeEquivalentTo("disk built by nix\n"))
	})

	It("points machines at the disk of the latest generation", func() {
		addOlderGeneration()
		build(image)

		latest, err := generation.Latest(image)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile(images.GetMachineBackingPath(image, latest))).To(BeEquivalentTo("disk built by nix\n"))
	})

	It("makes a new build the latest and keeps the existing generation", func() {
		addOlderGeneration()
		built := build(image)

		Expect(generation.Latest(image)).To(Equal(built))
		Expect(generation.List(image)).To(ConsistOf(older, built))
	})

	It("does not offer the generation of a failed build", func() {
		addOlderGeneration()
		GinkgoT().Setenv("FAKE_FAIL", "nix")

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
