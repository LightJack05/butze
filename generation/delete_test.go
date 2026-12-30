package generation_test

import (
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Delete", func() {
	It("removes the generation and nothing else", func() {
		deleted := makeGeneration(testImage, oldest)
		sibling := makeGeneration(testImage, newest)
		otherImage := makeGeneration("golang", oldest)

		Expect(generation.Delete(testImage, oldest)).To(Succeed())

		Expect(deleted).NotTo(BeAnExistingFile())
		Expect(filepath.Join(sibling, "nixos.qcow2")).To(BeARegularFile())
		Expect(filepath.Join(otherImage, "nixos.qcow2")).To(BeARegularFile())
	})

	It("fails for a generation that does not exist", func() {
		sibling := makeGeneration(testImage, oldest)

		Expect(generation.Delete(testImage, newest)).To(MatchError(os.ErrNotExist))
		Expect(sibling).To(BeADirectory())
	})

	It("refuses to delete something that is not a directory", func() {
		makeGeneration(testImage, oldest)
		file := filepath.Join(config.ImageGenerationsDir, testImage, newest)
		Expect(os.WriteFile(file, nil, 0o640)).To(Succeed())

		Expect(generation.Delete(testImage, newest)).NotTo(Succeed())
		Expect(file).To(BeARegularFile())
	})

	It("rejects invalid image names without deleting anything", func() {
		existing := makeGeneration(testImage, oldest)
		for _, name := range invalidImageNames {
			Expect(generation.Delete(name, oldest)).To(MatchError(ContainSubstring("invalid image name")), "image name %q", name)
		}
		Expect(filepath.Join(existing, "nixos.qcow2")).To(BeARegularFile())
	})

	It("rejects invalid generation names without deleting anything", func() {
		existing := makeGeneration(testImage, oldest)
		for _, name := range invalidGenerationNames {
			Expect(generation.Delete(testImage, name)).To(MatchError(ContainSubstring("invalid generation name")), "generation name %q", name)
		}
		Expect(filepath.Join(existing, "nixos.qcow2")).To(BeARegularFile())
	})
})

var _ = Describe("DeleteAll", func() {
	It("removes all generations of the image, but not those of other images", func() {
		first := makeGeneration(testImage, oldest)
		second := makeGeneration(testImage, newest)
		otherImage := makeGeneration("golang", oldest)

		Expect(generation.DeleteAll(testImage)).To(Succeed())

		Expect(first).NotTo(BeAnExistingFile())
		Expect(second).NotTo(BeAnExistingFile())
		Expect(filepath.Join(otherImage, "nixos.qcow2")).To(BeARegularFile())
	})

	It("leaves a directory whose name is not a valid generation name alone", func() {
		valid := makeGeneration(testImage, oldest)
		backup := makeGeneration(testImage, "backup")

		Expect(generation.DeleteAll(testImage)).To(Succeed())

		Expect(valid).NotTo(BeAnExistingFile())
		Expect(filepath.Join(backup, "nixos.qcow2")).To(BeARegularFile())
	})

	It("succeeds if there is nothing left to delete", func() {
		makeGeneration(testImage, oldest)

		Expect(generation.DeleteAll(testImage)).To(Succeed())
		Expect(generation.DeleteAll(testImage)).To(Succeed())
	})

	It("succeeds if the image was never built", func() {
		Expect(generation.DeleteAll(testImage)).To(Succeed())
	})

	It("rejects invalid image names without deleting anything", func() {
		existing := makeGeneration(testImage, oldest)
		for _, name := range invalidImageNames {
			Expect(generation.DeleteAll(name)).To(MatchError(ContainSubstring("invalid image name")), "image name %q", name)
		}
		Expect(filepath.Join(existing, "nixos.qcow2")).To(BeARegularFile())
	})
})
