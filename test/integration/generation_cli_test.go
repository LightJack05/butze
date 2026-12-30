package integration_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("butze generation", func() {
	const (
		older = "0000000001700000000"
		newer = "0000000001750000000"
	)

	BeforeEach(func() {
		addGeneration("minimal", older)
		addGeneration("minimal", newer)
	})

	expectGenerations := func(names ...string) {
		GinkgoHelper()
		for _, name := range []string{older, newer} {
			matcher := BeAnExistingFile()
			if !strings.Contains(strings.Join(names, " "), name) {
				matcher = Not(matcher)
			}
			Expect(generationDisk("minimal", name)).To(matcher)
		}
	}

	Describe("list", func() {
		It("prints the generations and when they were built", func() {
			GinkgoT().Setenv("TZ", "UTC")

			lines := strings.Split(strings.TrimSpace(run("generation", "list", "minimal")), "\n")
			Expect(lines).To(HaveLen(3))
			Expect(lines[1:]).To(ConsistOf(
				MatchRegexp(older+`\s+2023-11-14 22:13:20`),
				MatchRegexp(newer+`\s+2025-06-15 15:06:40`),
			))
		})
	})

	Describe("delete", func() {
		It("deletes a single generation", func() {
			run("generation", "delete", "minimal", older, "--no-confirm")
			expectGenerations(newer)
		})

		It("deletes all generations of the image only", func() {
			addGeneration("golang", older)

			run("generation", "delete", "minimal", "--all", "--no-confirm")
			expectGenerations()
			Expect(generationDisk("golang", older)).To(BeAnExistingFile())
		})

		It("refuses to delete a generation used by a machine", func() {
			run("create", "m1", "--image", "minimal", "--generation", older)

			runFailing("generation", "delete", "minimal", older, "--no-confirm")
			expectGenerations(older, newer)
		})

		It("deletes nothing with --all if any generation is in use", func() {
			run("create", "m1", "--image", "minimal", "--generation", newer)

			runFailing("generation", "delete", "minimal", "--all", "--no-confirm")
			expectGenerations(older, newer)
		})

		It("deletes only generations without a machine with --unused", func() {
			run("create", "m1", "--image", "minimal", "--generation", older)

			run("generation", "delete", "minimal", "--unused", "--no-confirm")
			expectGenerations(older)
		})

		It("deletes the latest generation with --unused, too", func() {
			run("generation", "delete", "minimal", "--unused", "--no-confirm")
			expectGenerations()
		})

		It("deletes nothing if it cannot find out which generations are in use", func() {
			GinkgoT().Setenv("FAKE_FAIL", "virsh-list")

			for _, what := range []string{older, "--all", "--unused"} {
				runFailing("generation", "delete", "minimal", what, "--no-confirm")
			}
			expectGenerations(older, newer)
		})

		DescribeTable("asks for confirmation first", func(what string) {
			for _, answer := range []string{"n\n", "\n", ""} {
				Eventually(start(answer, "generation", "delete", "minimal", what)).Should(gexec.Exit())
				expectGenerations(older, newer)
			}

			Eventually(start("y\n", "generation", "delete", "minimal", what)).Should(gexec.Exit(0))
			Expect(generationDisk("minimal", older)).NotTo(BeAnExistingFile())
		},
			Entry("for a single generation", older),
			Entry("for --all", "--all"),
			Entry("for --unused", "--unused"),
		)

		It("rejects unclear requests", func() {
			for _, args := range [][]string{
				{},
				{older, "--all"},
				{older, "--unused"},
				{"--all", "--unused"},
			} {
				runFailing(append([]string{"generation", "delete", "--no-confirm", "minimal"}, args...)...)
			}
			expectGenerations(older, newer)
		})
	})
})
