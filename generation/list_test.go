package generation_test

import (
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("List", func() {
	It("returns every valid generation of the image", func() {
		makeGeneration(testImage, oldest)
		makeGeneration(testImage, newest)

		Expect(generation.List(testImage)).To(ConsistOf(oldest, newest))
	})

	It("does not return generations of other images", func() {
		makeGeneration(testImage, oldest)
		makeGeneration("golang", newest)

		Expect(generation.List(testImage)).To(ConsistOf(oldest))
	})

	It("returns an empty list if all generations have been deleted", func() {
		Expect(os.Mkdir(filepath.Join(config.ImageGenerationsDir, testImage), 0o750)).To(Succeed())

		Expect(generation.List(testImage)).To(BeEmpty())
	})

	It("returns an empty list if the image was never built, and prints a warning", func() {
		var gens []string
		var err error

		stderr := captureStderr(func() { gens, err = generation.List(testImage) })
		Expect(err).NotTo(HaveOccurred())
		Expect(gens).To(BeEmpty())
		Expect(stderr).To(ContainSubstring("(Has the image been built yet?)"))
	})

	It("skips a generation without a base disk and warns about it", func() {
		makeGeneration(testImage, oldest)
		makeDir(testImage, newest)

		var generations []string
		var err error
		stderr := captureStderr(func() { generations, err = generation.List(testImage) })

		Expect(err).NotTo(HaveOccurred())
		Expect(generations).To(ConsistOf(oldest))
		Expect(stderr).To(And(ContainSubstring("WARNING"), ContainSubstring(newest)))
		Expect(stderr).NotTo(ContainSubstring(oldest))
	})

	It("skips a directory whose name is not a valid generation name", func() {
		makeGeneration(testImage, oldest)
		makeGeneration(testImage, "backup")

		Expect(generation.List(testImage)).To(ConsistOf(oldest))
	})

	It("does not return plain files", func() {
		makeGeneration(testImage, oldest)
		Expect(os.WriteFile(filepath.Join(config.ImageGenerationsDir, testImage, newest), nil, 0o640)).To(Succeed())

		Expect(generation.List(testImage)).To(ConsistOf(oldest))
	})

	It("rejects invalid image names", func() {
		for _, name := range invalidImageNames {
			_, err := generation.List(name)
			Expect(err).To(MatchError(ContainSubstring("invalid image name")), "image name %q", name)
		}
	})
})
