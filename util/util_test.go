package util_test

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/LightJack05/butze/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// capture returns everything f writes to stdout and stderr.
func capture(f func()) (stdout, stderr string) {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	outPath, errPath := filepath.Join(dir, "out"), filepath.Join(dir, "err")
	outFile, err := os.Create(outPath)
	Expect(err).NotTo(HaveOccurred())
	defer outFile.Close()
	errFile, err := os.Create(errPath)
	Expect(err).NotTo(HaveOccurred())
	defer errFile.Close()

	originalOut, originalErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outFile, errFile
	defer func() { os.Stdout, os.Stderr = originalOut, originalErr }()
	f()

	out, err := os.ReadFile(outPath)
	Expect(err).NotTo(HaveOccurred())
	errOut, err := os.ReadFile(errPath)
	Expect(err).NotTo(HaveOccurred())
	return string(out), string(errOut)
}

var _ = Describe("UniqStringSlice", func() {
	It("returns every value once, sorted", func() {
		Expect(util.UniqStringSlice([]string{"b", "a", "b", "c", "a"})).To(Equal([]string{"a", "b", "c"}))
	})

	It("does not modify the slice passed to it", func() {
		original := []string{"b", "a", "b"}
		util.UniqStringSlice(original)

		Expect(original).To(Equal([]string{"b", "a", "b"}))
	})

	It("returns nothing for no values", func() {
		Expect(util.UniqStringSlice(nil)).To(BeEmpty())
	})
})

var _ = Describe("EnsureDir", func() {
	It("creates the directory and its parents", func() {
		path := filepath.Join(GinkgoT().TempDir(), "a", "b")

		Expect(util.EnsureDir(path)).To(Succeed())
		Expect(path).To(BeADirectory())
	})

	It("leaves an existing directory alone", func() {
		path := GinkgoT().TempDir()
		file := filepath.Join(path, "file")
		Expect(os.WriteFile(file, nil, 0o640)).To(Succeed())

		Expect(util.EnsureDir(path)).To(Succeed())
		Expect(file).To(BeARegularFile())
	})

	It("fails if the path is a file", func() {
		path := filepath.Join(GinkgoT().TempDir(), "file")
		Expect(os.WriteFile(path, nil, 0o640)).To(Succeed())

		Expect(util.EnsureDir(path)).NotTo(Succeed())
		Expect(path).To(BeARegularFile())
	})
})

var _ = Describe("Yes/no questions", func() {
	// answer runs ask with the given input on stdin.
	answer := func(input string, ask func(string, ...any) bool) (result bool, stdout string) {
		GinkgoHelper()
		path := filepath.Join(GinkgoT().TempDir(), "stdin")
		Expect(os.WriteFile(path, []byte(input), 0o640)).To(Succeed())
		file, err := os.Open(path)
		Expect(err).NotTo(HaveOccurred())
		defer file.Close()

		original := os.Stdin
		os.Stdin = file
		defer func() { os.Stdin = original }()
		stdout, _ = capture(func() { result = ask("Delete %s?", "it") })
		return result, stdout
	}

	DescribeTable("answers", func(input string, defaultYes, defaultNo bool) {
		result, _ := answer(input, util.IsUserYesNoDefaultYes)
		Expect(result).To(Equal(defaultYes), "default yes")
		result, _ = answer(input, util.IsUserYesNoDefaultNo)
		Expect(result).To(Equal(defaultNo), "default no")
	},
		Entry("y", "y\n", true, true),
		Entry("yes in any case", "YES\n", true, true),
		Entry("n", "n\n", false, false),
		Entry("no", "no\n", false, false),
		Entry("anything else counts as no", "maybe\n", false, false),
		Entry("an empty answer uses the default", "\n", true, false),
	)

	It("prints the question", func() {
		_, stdout := answer("y\n", util.IsUserYesNoDefaultNo)
		Expect(stdout).To(Equal("Delete it?"))
	})
})

var _ = Describe("Output", func() {
	BeforeEach(func() {
		DeferCleanup(util.SetOutputLevel, util.OutputNormal)
	})

	DescribeTable("messages shown at each level", func(level util.OutputLevel, expected string) {
		util.SetOutputLevel(level)

		stdout, _ := capture(func() {
			util.Progress("progress %d", 1)
			util.Debug("debug %d", 1)
		})
		Expect(stdout).To(Equal(expected))

		stdout, stderr := capture(func() {
			util.ProgressErr("progress %d", 1)
			util.DebugErr("debug %d", 1)
		})
		Expect(stdout).To(BeEmpty())
		Expect(stderr).To(Equal(expected))
	},
		Entry("quiet", util.OutputQuiet, ""),
		Entry("normal", util.OutputNormal, "progress 1\n"),
		Entry("verbose", util.OutputVerbose, "progress 1\nDEBUG: debug 1\n"),
	)

	Describe("of commands", func() {
		command := func() *exec.Cmd { return exec.Command("sh", "-c", "echo out; echo err >&2") }

		It("is forwarded only as requested", func() {
			stdout, stderr := capture(func() { Expect(util.RunCmd(command(), true, false)).To(Succeed()) })
			Expect(stdout).To(Equal("out\n"))
			Expect(stderr).To(BeEmpty())

			stdout, stderr = capture(func() { Expect(util.RunCmd(command(), false, true)).To(Succeed()) })
			Expect(stdout).To(BeEmpty())
			Expect(stderr).To(Equal("err\n"))
		})

		It("is hidden by --quiet if the command succeeds", func() {
			util.SetOutputLevel(util.OutputQuiet)

			stdout, stderr := capture(func() { Expect(util.RunCmd(command(), true, true)).To(Succeed()) })
			Expect(stdout).To(BeEmpty())
			Expect(stderr).To(BeEmpty())
		})

		It("is returned by OutputCmd, even with --quiet", func() {
			util.SetOutputLevel(util.OutputQuiet)

			stdout, _ := capture(func() {
				Expect(util.OutputCmd(command(), true)).To(BeEquivalentTo("out\n"))
			})
			Expect(stdout).To(BeEmpty())
		})

		It("does not hide that the command failed", func() {
			Expect(util.RunCmd(exec.Command("false"), true, true)).NotTo(Succeed())
			_, err := util.OutputCmd(exec.Command("false"), true)
			Expect(err).To(HaveOccurred())
		})
	})
})
