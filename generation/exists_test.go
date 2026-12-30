package generation_test

import (
	"os"

	"github.com/LightJack05/butze/generation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Exists", func() {
	It("is true for a generation with a base disk", func() {
		makeGeneration(testImage, oldest)

		Expect(generation.Exists(testImage, oldest)).To(BeTrue())
	})

	It("is false for a generation without a base disk", func() {
		makeDir(testImage, oldest)

		Expect(generation.Exists(testImage, oldest)).To(BeFalse())
	})

	It("is false for a generation that was never built", func() {
		makeGeneration(testImage, oldest)

		Expect(generation.Exists(testImage, newest)).To(BeFalse())
	})

	It("is false if the image was never built", func() {
		Expect(generation.Exists(testImage, oldest)).To(BeFalse())
	})

	It("is false for a generation that only another image has", func() {
		makeGeneration("golang", oldest)

		Expect(generation.Exists(testImage, oldest)).To(BeFalse())
	})

	It("requires the full generation name, including the zeros", func() {
		makeGeneration(testImage, "0000000001700000000")

		Expect(generation.Exists(testImage, "1700000000")).To(BeFalse())
	})

	It("fails, rather than reporting false, if the generation cannot be read", func() {
		if os.Geteuid() == 0 {
			Skip("root can read everything")
		}
		path := makeGeneration(testImage, oldest)
		Expect(os.Chmod(path, 0)).To(Succeed())
		DeferCleanup(os.Chmod, path, os.FileMode(0o750))

		_, err := generation.Exists(testImage, oldest)
		Expect(err).To(MatchError(os.ErrPermission))
	})

	It("rejects invalid image names", func() {
		for _, name := range invalidImageNames {
			_, err := generation.Exists(name, oldest)
			Expect(err).To(MatchError(ContainSubstring("invalid image name")), "image name %q", name)
		}
	})

	It("rejects invalid generation names", func() {
		makeGeneration(testImage, oldest)
		for _, name := range invalidGenerationNames {
			_, err := generation.Exists(testImage, name)
			Expect(err).To(MatchError(ContainSubstring("invalid generation name")), "generation name %q", name)
		}
	})
})
