package generation_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Latest", func() {
	It("returns the most recently built generation", func() {
		makeGeneration(testImage, middle)
		makeGeneration(testImage, newest)
		makeGeneration(testImage, oldest)

		Expect(generation.Latest(testImage)).To(Equal(newest))
	})

	It("ignores a newer generation without a base disk", func() {
		makeGeneration(testImage, oldest)
		makeDir(testImage, newest)

		Expect(generation.Latest(testImage)).To(Equal(oldest))
	})

	It("ignores a directory whose name is not a valid generation name", func() {
		makeGeneration(testImage, oldest)
		makeGeneration(testImage, "backup")

		Expect(generation.Latest(testImage)).To(Equal(oldest))
	})

	It("ignores newer generations of other images", func() {
		makeGeneration(testImage, oldest)
		makeGeneration("golang", newest)

		Expect(generation.Latest(testImage)).To(Equal(oldest))
	})

	It("reports that there are no generations if all have been deleted", func() {
		Expect(os.Mkdir(filepath.Join(config.ImageGenerationsDir, testImage), 0o750)).To(Succeed())

		_, err := generation.Latest(testImage)
		Expect(err).To(HaveOccurred())
		Expect(generation.IsNoGenerationsError(err)).To(BeTrue())
	})

	It("reports that there are no generations if none is valid", func() {
		makeDir(testImage, newest)

		_, err := generation.Latest(testImage)
		Expect(err).To(HaveOccurred())
		Expect(generation.IsNoGenerationsError(err)).To(BeTrue())
	})

	It("fails if the image was never built", func() {
		_, err := generation.Latest(testImage)
		Expect(err).To(HaveOccurred())
	})

	It("rejects invalid image names", func() {
		for _, name := range invalidImageNames {
			_, err := generation.Latest(name)
			Expect(err).To(MatchError(ContainSubstring("invalid image name")), "image name %q", name)
			Expect(generation.IsNoGenerationsError(err)).To(BeFalse(), "image name %q", name)
		}
	})
})

var _ = Describe("IsNoGenerationsError", func() {
	It("recognizes the error after callers have wrapped it", func() {
		Expect(os.Mkdir(filepath.Join(config.ImageGenerationsDir, testImage), 0o750)).To(Succeed())
		_, err := generation.Latest(testImage)
		Expect(err).To(HaveOccurred())

		Expect(generation.IsNoGenerationsError(fmt.Errorf("cannot create machine: %w", err))).To(BeTrue())
	})

	It("is false for no error and for unrelated errors", func() {
		Expect(generation.IsNoGenerationsError(nil)).To(BeFalse())
		Expect(generation.IsNoGenerationsError(errors.New("disk on fire"))).To(BeFalse())
	})
})
