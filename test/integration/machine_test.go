package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

// addForeignVM adds a running VM that was not created by butze.
func addForeignVM(name string) {
	GinkgoHelper()
	writeFile(filepath.Join(domainsDir, name, "xml"), "foreign")
	writeFile(filepath.Join(domainsDir, name, "metadata"), "\n")
	writeFile(filepath.Join(domainsDir, name, "state"), "running\n")
}

// setAddresses makes the guest agent of a VM report the given IPv4 address.
func setAddresses(name, ip string) {
	GinkgoHelper()
	path := filepath.Join(domainsDir, name, "addresses")
	writeFile(path+".new", ` Name       MAC address          Protocol     Address
-------------------------------------------------------------------------------
 lo         00:00:00:00:00:00    ipv4         127.0.0.1/8
 -          -                    ipv6         ::1/128
 enp1s0     52:54:00:12:34:56    ipv4         `+ip+`/24
 -          -                    ipv6         fe80::5054:ff:fe12:3456/64

`)
	Expect(os.Rename(path+".new", path)).To(Succeed())
}

func vmState(name string) string {
	GinkgoHelper()
	state, err := os.ReadFile(filepath.Join(domainsDir, name, "state"))
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(state))
}

var _ = Describe("Existing machines", func() {
	const (
		older = "0000000001700000000"
		newer = "0000000001750000000"
	)

	// m1 and m2 are shut off machines on the older generation.
	BeforeEach(func() {
		addImage("minimal")
		addGeneration("minimal", older)
		run("create", "m1", "m2", "--image", "minimal")
		addForeignVM("foreign")
	})

	Describe("butze list", func() {
		It("shows the state of butze's machines only", func() {
			run("start", "m1")
			setAddresses("m1", "192.168.122.158")

			lines := strings.Split(strings.TrimSpace(run("list")), "\n")
			Expect(lines).To(ConsistOf(
				MatchRegexp(`^NAME\s+POWER STATE\s+IP\(s\)\s+IMAGE\s+GENERATION$`),
				MatchRegexp(`^m1\s+running\s+192\.168\.122\.158\s+minimal\s+`+older+`$`),
				MatchRegexp(`^m2\s+shut off\s+minimal\s+`+older+`$`),
			))
		})

		It("prints no machines if there are none", func() {
			run("delete", "m1", "m2")
			Expect(run("list", "--names-only")).To(BeEmpty())
		})

		It("filters machines", func() {
			addGeneration("golang", newer)
			run("create", "m3", "--image", "golang")
			run("start", "m2")

			list := func(args ...string) []string {
				GinkgoHelper()
				return strings.Fields(run(append([]string{"list", "--names-only"}, args...)...))
			}
			Expect(list()).To(ConsistOf("m1", "m2", "m3"))
			Expect(list("--image", "minimal")).To(ConsistOf("m1", "m2"))
			Expect(list("--generation", newer)).To(ConsistOf("m3"))
			Expect(list("--power-state", "on")).To(ConsistOf("m2"))
			Expect(list("--power-state", "off")).To(ConsistOf("m1", "m3"))
			Expect(list("--power-state", "off", "--image", "minimal")).To(ConsistOf("m1"))
		})

		It("rejects an unknown power state", func() {
			runFailing("list", "--power-state", "paused")
		})
	})

	// Regression test for #58: virsh translates the power state.
	It("can be managed if the user's language is not English", func() {
		GinkgoT().Setenv("LC_ALL", "de_DE.UTF-8")

		run("start", "m1")
		Expect(run("list", "--names-only", "--power-state", "on")).To(Equal("m1\n"))
		Expect(run("list", "--names-only", "--power-state", "off")).To(Equal("m2\n"))

		run("stop", "m1")
		run("rebase", "m1", "--no-confirm")
		run("delete", "m1")
		Expect(run("list", "--names-only")).To(Equal("m2\n"))
	})

	Describe("butze start", func() {
		It("starts all given machines", func() {
			run("start", "m1", "m2")

			Expect(vmState("m1")).To(Equal("running"))
			Expect(vmState("m2")).To(Equal("running"))
		})

		It("returns only once the machine has an IP address with --wait", func() {
			session := start("", "start", "m1", "--wait")
			Eventually(vmState).WithArguments("m1").Should(Equal("running"))
			Consistently(session).WithTimeout(1500 * time.Millisecond).ShouldNot(gexec.Exit())

			setAddresses("m1", "192.168.122.158")
			Eventually(session).Should(gexec.Exit(0))
		})

		It("fails for a machine that is already running, but starts the others", func() {
			run("start", "m1")

			Expect(runFailing("start", "m1", "m2")).To(ContainSubstring("m1"))
			Expect(vmState("m2")).To(Equal("running"))
		})
	})

	Describe("butze stop", func() {
		It("asks the machine to shut down", func() {
			run("start", "m1")
			run("stop", "m1")

			Expect(vmState("m1")).To(Equal("shut off"))
			Expect(os.ReadFile(filepath.Join(domainsDir, "m1", "stopped-by"))).To(BeEquivalentTo("shutdown\n"))
		})

		It("turns the machine off with --force", func() {
			run("start", "m1")
			run("stop", "m1", "--force")

			Expect(vmState("m1")).To(Equal("shut off"))
			Expect(os.ReadFile(filepath.Join(domainsDir, "m1", "stopped-by"))).To(BeEquivalentTo("destroy\n"))
		})

		It("fails if the machine is not running", func() {
			runFailing("stop", "m1")
			runFailing("stop", "m1", "--force")
		})
	})

	Describe("butze delete", func() {
		It("deletes the machine and all of its disks, but keeps the generation", func() {
			run("delete", "m1")

			Expect(run("list", "--names-only")).To(Equal("m2\n"))
			Expect(filepath.Join(config.DisksDir, "m1")).NotTo(BeAnExistingFile())
			Expect(diskPath("m2", "data.qcow2")).To(BeAnExistingFile())
			Expect(generationDisk("minimal", older)).To(BeAnExistingFile())
		})

		It("refuses to delete a running machine without --force", func() {
			run("start", "m1")

			runFailing("delete", "m1")
			Expect(vmState("m1")).To(Equal("running"))
			Expect(diskPath("m1", "data.qcow2")).To(BeAnExistingFile())

			run("delete", "m1", "--force")
			Expect(run("list", "--names-only")).To(Equal("m2\n"))
			Expect(filepath.Join(config.DisksDir, "m1")).NotTo(BeAnExistingFile())
		})

		It("accepts --force for a machine that is shut off", func() {
			run("delete", "m1", "--force")
			Expect(run("list", "--names-only")).To(Equal("m2\n"))
		})

		It("keeps the disks if the machine cannot be undefined", func() {
			GinkgoT().Setenv("FAKE_FAIL", "virsh-undefine")

			runFailing("delete", "m1")
			Expect(diskPath("m1", "data.qcow2")).To(BeAnExistingFile())
		})
	})

	Describe("butze rebase", func() {
		BeforeEach(func() {
			addGeneration("minimal", newer)
			writeFile(diskPath("m1", "overlay.qcow2"), "used overlay")
			writeFile(diskPath("m1", "data.qcow2"), "precious data")
		})

		expectBase := func(image, generation string) {
			GinkgoHelper()
			Expect(run("list", "--names-only", "--image", image, "--generation", generation)).To(Equal("m1\n"))
			Expect(os.ReadFile(diskPath("m1", "overlay.qcow2"))).To(BeEquivalentTo("40G overlay of " + generationDisk(image, generation) + "\n"))
			Expect(os.ReadFile(diskPath("m1", "data.qcow2"))).To(BeEquivalentTo("precious data"))
		}
		expectUnchanged := func() {
			GinkgoHelper()
			Expect(run("list", "--names-only", "--generation", older)).To(ContainSubstring("m1\n"))
			Expect(os.ReadFile(diskPath("m1", "overlay.qcow2"))).To(BeEquivalentTo("used overlay"))
			Expect(os.ReadFile(diskPath("m1", "data.qcow2"))).To(BeEquivalentTo("precious data"))
			Expect(os.ReadDir(filepath.Join(config.DisksDir, "m1"))).To(HaveLen(2))
		}

		It("moves the machine to the latest generation and keeps its data disk", func() {
			run("rebase", "m1", "--no-confirm")
			expectBase("minimal", newer)
		})

		It("can go back to an older generation", func() {
			run("rebase", "m1", "--no-confirm")
			run("rebase", "m1", "m2", "--generation", older, "--no-confirm")
			Expect(run("list", "--names-only", "--generation", older)).To(Equal("m1\nm2\n"))
			Expect(os.ReadFile(diskPath("m1", "overlay.qcow2"))).To(BeEquivalentTo("40G overlay of " + generationDisk("minimal", older) + "\n"))
		})

		It("can move to another image", func() {
			addImage("golang")
			addGeneration("golang", older)

			run("rebase", "m1", "--image", "golang", "--no-confirm")
			expectBase("golang", older)
		})

		It("asks for confirmation first", func() {
			for _, answer := range []string{"n\n", "\n", ""} {
				Eventually(start(answer, "rebase", "m1")).Should(gexec.Exit())
				expectUnchanged()
			}

			Eventually(start("y\n", "rebase", "m1")).Should(gexec.Exit(0))
			expectBase("minimal", newer)
		})

		It("refuses to rebase a running machine", func() {
			run("start", "m1")
			runFailing("rebase", "m1", "--no-confirm")
			expectUnchanged()
		})

		It("changes nothing if the target does not exist", func() {
			runFailing("rebase", "m1", "--image", "missing", "--no-confirm")
			runFailing("rebase", "m1", "--generation", "0000000000000000001", "--no-confirm")
			expectUnchanged()
		})

		It("changes nothing if the new overlay cannot be created", func() {
			GinkgoT().Setenv("FAKE_FAIL", "qemu-img")
			runFailing("rebase", "m1", "--no-confirm")
			expectUnchanged()
		})
	})

	Describe("butze ssh", func() {
		// The fake ssh prints one argument per line.
		sshArgs := func(args ...string) []string {
			GinkgoHelper()
			return strings.Split(strings.TrimSpace(run(append([]string{"ssh"}, args...)...)), "\n")
		}

		BeforeEach(func() {
			run("start", "m1")
			setAddresses("m1", "192.168.122.158")
		})

		It("connects without checking or saving host keys", func() {
			args := sshArgs("m1")
			Expect(args).To(ContainElements("StrictHostKeyChecking=no", "UserKnownHostsFile=/dev/null"))
			Expect(args[len(args)-1]).To(Equal("192.168.122.158"))
		})

		It("passes everything after the name on to ssh", func() {
			args := sshArgs("--user", "dev", "m1", "-L", "8080:localhost:8080", "uname", "-a")
			Expect(args[len(args)-5:]).To(Equal([]string{"dev@192.168.122.158", "-L", "8080:localhost:8080", "uname", "-a"}))
		})

		It("uses the user, key and options from the config", func() {
			writeConfig("ssh_user: me\nssh_key_file: /key\ni_know_what_im_doing_config:\n  ssh_opts_override: [\"-o\", \"StrictHostKeyChecking=accept-new\"]\n")

			Expect(sshArgs("m1")).To(Equal([]string{"-o", "StrictHostKeyChecking=accept-new", "-i", "/key", "me@192.168.122.158"}))
			Expect(sshArgs("--user", "dev", "m1")).To(ContainElement("dev@192.168.122.158"))
		})

		It("fails if the machine is not running or has no IP address", func() {
			runFailing("ssh", "m2")
			run("start", "m2")
			runFailing("ssh", "m2")
		})
	})

	Describe("butze machine console", func() {
		It("opens the serial console of a running machine", func() {
			run("start", "m1")
			Expect(run("machine", "console", "m1")).To(ContainSubstring("console of m1"))
		})

		It("fails if the machine is not running", func() {
			runFailing("machine", "console", "m1")
		})
	})

	DescribeTable("leaves missing machines and VMs of others alone", func(command ...string) {
		runFailing(append(command, "missing")...)
		runFailing(append(command, "foreign")...)
		Expect(vmState("foreign")).To(Equal("running"))
	},
		Entry("start", "start"),
		Entry("stop", "stop"),
		Entry("stop --force", "stop", "--force"),
		Entry("delete", "delete"),
		Entry("delete --force", "delete", "--force"),
		Entry("rebase", "rebase", "--no-confirm"),
		Entry("ssh", "ssh"),
		Entry("console", "machine", "console"),
	)

	Describe("--quiet", func() {
		It("hides progress messages and the output of tools", func() {
			session := start("", "--quiet", "create", "m3", "--image", "minimal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(session.Out.Contents()).To(BeEmpty())
			Expect(session.Err.Contents()).To(BeEmpty())
		})
	})
})
