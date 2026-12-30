package generation_test

import (
	"path/filepath"

	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/generation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GetGenerationPath", func() {
	It("is <generations dir>/<image>/<generation>", func() {
		Expect(generation.GetGenerationPath(testImage, oldest)).
			To(Equal(filepath.Join(config.ImageGenerationsDir, testImage, oldest)))
	})
})
