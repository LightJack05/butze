package integration_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("butze image", func() {
	BeforeEach(func() {
		addImage("minimal")
		addImage("golang")
	})

	generations := func(image string) []string {
		GinkgoHelper()
		entries, err := os.ReadDir(filepath.Join(config.ImageGenerationsDir, image))
		if !os.IsNotExist(err) {
			Expect(err).NotTo(HaveOccurred())
		}
		names := []string{}
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		return names
	}

	Describe("list", func() {
		It("lists the images", func() {
			Expect(strings.Fields(run("image", "list"))).To(ConsistOf("IMAGE", "minimal", "golang"))
		})

		It("warns about entries that are not images", func() {
			Expect(os.Mkdir(filepath.Join(config.ImagesDir, "no-flake"), 0o750)).To(Succeed())
			writeFile(filepath.Join(config.ImagesDir, "a-file"), "")
			writeFile(filepath.Join(config.ImagesDir, ".hidden", "flake.nix"), "")

			session := start("", "image", "list")
			Eventually(session).Should(gexec.Exit(0))

			Expect(strings.Fields(string(session.Out.Contents()))).To(ConsistOf("IMAGE", "minimal", "golang"))
			for _, name := range []string{"no-flake", "a-file", ".hidden"} {
				Expect(string(session.Err.Contents())).To(ContainSubstring(name))
			}
		})
	})

	Describe("build", func() {
		It("prints only the name of the new generation to stdout", func() {
			before := time.Now().Unix()
			name := strings.TrimSuffix(run("image", "build", "minimal"), "\n")

			Expect(name).To(MatchRegexp(`^\d{19}$`))
			Expect(generations("minimal")).To(ConsistOf(name))
			built, err := strconv.ParseInt(name, 10, 64)
			Expect(err).NotTo(HaveOccurred())
			Expect(built).To(BeNumerically("~", before, 10))
		})

		It("prints nothing but the generation with --quiet", func() {
			session := start("", "--quiet", "image", "build", "minimal")
			Eventually(session).Should(gexec.Exit(0))

			Expect(string(session.Out.Contents())).To(MatchRegexp(`^\d{19}\n$`))
			Expect(session.Err.Contents()).To(BeEmpty())
		})

		It("builds multiple images at once", func() {
			// deduped
			run("image", "build", "minimal", "golang", "minimal")

			Expect(generations("minimal")).To(HaveLen(1))
			Expect(generations("golang")).To(HaveLen(1))
		})

		It("removes the incomplete generation if the build fails", func() {
			addGeneration("minimal", "0000000001700000000")
			GinkgoT().Setenv("FAKE_FAIL", "nix")

			Expect(runFailing("image", "build", "minimal")).To(ContainSubstring("fake nix stderr"))
			Expect(generations("minimal")).To(ConsistOf("0000000001700000000"))
		})

		It("fails for an image that does not exist", func() {
			runFailing("image", "build", "missing")
			Expect(generations("missing")).To(BeEmpty())
		})

		It("does not change the image, and leaves no temporary files behind", func() {
			tmp := GinkgoT().TempDir()
			GinkgoT().Setenv("TMPDIR", tmp)
			run("image", "build", "minimal")

			Expect(os.ReadDir(tmp)).To(BeEmpty())
			Expect(os.ReadDir(filepath.Join(config.ImagesDir, "minimal"))).To(HaveLen(1))
		})

		DescribeTable("in a container", func(tool string) {
			writeConfig("builder_mode: " + tool + "\nbuilder_image: example.com/nix:1\n")
			name := strings.TrimSpace(run("image", "build", "minimal"))

			// The fake writes its arguments to the disk.
			disk, err := os.ReadFile(generationDisk("minimal", name))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(disk)).To(And(
				HavePrefix(tool+" run "),
				ContainSubstring("--rm"),
				ContainSubstring("/dev/kvm"),
				ContainSubstring("example.com/nix:1"),
			))
		},
			Entry("with podman", "podman"),
			Entry("with docker", "docker"),
		)

		It("builds an image whose files are symlinks", func() {
			writeConfig("builder_mode: podman\n")
			target := filepath.Join(home, "dotfiles", "flake.nix")
			writeFile(target, "{}")
			Expect(os.Mkdir(filepath.Join(config.ImagesDir, "linked"), 0o750)).To(Succeed())
			Expect(os.Symlink(target, filepath.Join(config.ImagesDir, "linked", "flake.nix"))).To(Succeed())

			run("image", "build", "linked")
		})
	})
})
