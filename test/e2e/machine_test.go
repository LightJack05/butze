//go:build e2e

package e2e_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Machines", func() {
	It("can be created, started, used, stopped and deleted", func() {
		create("life", "--cores", "3", "--memory-mb", "1536", "--data-disk-size-gb", "4", "--root-disk-size-gb", "50")
		Expect(run("list")).To(MatchRegexp(`(?m)^life +shut off +first +\d+$`))

		By("starting it")
		run("start", "life", "--wait")
		Expect(run("list")).To(MatchRegexp(`(?m)^life +running +\d+\.\d+\.\d+\.\d+ +first +\d+$`))

		By("connecting to it right after --wait")
		Expect(run("ssh", "life", "hostname")).To(Equal("life\n"))

		By("checking its resources")
		Expect(run("ssh", "life", "nproc")).To(Equal("3\n"))
		Expect(run("ssh", "life", "lsblk", "-bdno", "SIZE", "/dev/disk/by-id/virtio-butze-data")).To(ContainSubstring("4294967296"))
		// Unlike free, lsmem includes the memory that the kernel keeps for itself.
		Expect(run("ssh", "life", "lsmem", "--bytes", "--summary=only")).To(MatchRegexp(`Total online memory: +1610612736\n`))

		By("refusing to delete or rebase it while it is running")
		runFailing("delete", "life")
		runFailing("rebase", "life", "--no-confirm")
		By("checking the hostname")
		Expect(run("ssh", "life", "hostname")).To(Equal("life\n"))
		By("Ensuring the root disk size was applied and the partition is grown")
		// (?m) enabled multi-line matching for ^
		Expect(run("ssh", "life", "lsblk -n -o NAME,SIZE,TYPE")).To(MatchRegexp("(?m)^ *vda +50G +disk"))
		Expect(run("ssh", "life", "lsblk -n -o NAME,SIZE,TYPE")).To(MatchRegexp(`(?m)^.*vda\d +4\d(\.\d+)?G +part`))
		

		By("stopping it")
		stop("life")

		By("deleting it")
		run("delete", "life")
		Expect(run("list", "--names-only")).NotTo(ContainLine("life"))
		Expect(virsh("", "list", "--all", "--name")).NotTo(ContainLine("life"))
		Expect(filepath.Join(home, ".local/share/butze/disks/life")).NotTo(BeADirectory())
	})

	It("can be deleted while running with --force", func() {
		create("forced")
		run("start", "forced")

		run("delete", "forced", "--force")

		Expect(virsh("", "list", "--all", "--name")).NotTo(ContainLine("forced"))
	})

	It("only keep /data when they are rebased", func() {
		create("rebased")
		run("start", "rebased", "--wait")
		Expect(run("ssh", "rebased", "cat", "/etc/image")).To(Equal("first"))
		run("ssh", "rebased", "touch /data/in-data ~/in-home")
		stop("rebased")

		run("rebase", "rebased", "--image", "second", "--no-confirm")
		Expect(run("list")).To(MatchRegexp(`(?m)^rebased +shut off +second +\d+$`))

		run("start", "rebased", "--wait")
		Expect(run("ssh", "rebased", "cat", "/etc/image")).To(Equal("second"))
		Expect(run("ssh", "rebased", "ls /data ~")).To(And(ContainSubstring("in-data"), Not(ContainSubstring("in-home"))))
	})

	It("run the init script as root on the first boot, and again after a rebase", func() {
		// Waits for the boot to finish, as --wait does not wait for the script.
		initLog := func() string {
			GinkgoHelper()
			run("start", "init", "--wait")
			return run("ssh", "init", "systemctl is-system-running --wait > /dev/null; cat /data/init-log")
		}
		create("init", "--init", "whoami >> /data/init-log")

		Expect(initLog()).To(Equal("root\n"))
		stop("init")
		Expect(initLog()).To(Equal("root\n"), "the script should not run on the second boot")
		stop("init")
		run("rebase", "init", "--no-confirm")
		Expect(initLog()).To(Equal("root\nroot\n"))
	})

	// Only virtiofs translates the owner of files. With 9p, the guest's user only
	// has access if it happens to have the same ID as the host user, so use root.
	DescribeTable("can mount host directories", func(name, provider, shell string) {
		writable := filepath.Join(GinkgoT().TempDir(), "with, comma")
		readOnly := GinkgoT().TempDir()
		writeFile(filepath.Join(writable, "from-host"), "hello guest")
		writeFile(filepath.Join(readOnly, "from-host"), "hello guest")

		create(name, "--mount-provider", provider, "-m", writable+":/mnt/writable:rw", "-m", readOnly+":/mnt/read-only")
		run("start", name, "--wait")

		Expect(run("ssh", name, shell+" 'cat /mnt/writable/from-host'")).To(Equal("hello guest"))
		Expect(run("ssh", name, shell+" 'cat /mnt/read-only/from-host'")).To(Equal("hello guest"))

		By("writing to the writable mount")
		run("ssh", name, shell+" 'echo hello host > /mnt/writable/from-guest'")
		created := filepath.Join(writable, "from-guest")
		Expect(os.ReadFile(created)).To(BeEquivalentTo("hello host\n"))
		info, err := os.Stat(created)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Sys().(*syscall.Stat_t).Uid).To(BeEquivalentTo(os.Getuid()), "the file should belong to the host user")

		By("not being able to write to the read-only mount, even if root remounts it")
		runFailing("ssh", name, "sudo mount -o remount,rw /mnt/read-only; sudo touch /mnt/read-only/from-guest")
		Expect(filepath.Join(readOnly, "from-guest")).NotTo(BeAnExistingFile())
	},
		Entry("with virtiofs", "virtiofs", "virtiofs", "sh -c"),
		Entry("with 9p", "p9", "9p", "sudo sh -c"),
	)

	It("offer a login on the serial console", func() {
		create("console")
		run("start", "console", "--wait")

		// 'script' provides the terminal that virsh needs.
		cmd := exec.Command("script", "-qec", butzePath+" machine console console", "/dev/null")
		stdin, err := cmd.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { session.Kill().Wait() })

		Eventually(func() *gbytes.Buffer {
			_, _ = stdin.Write([]byte("\r"))
			return session.Out
		}).Should(gbytes.Say("console login:"))
	})
})

var _ = Describe("VMs that were not created by butze", func() {
	It("are left alone", func() {
		virsh(`<domain type='qemu'>
			<name>foreign</name>
			<memory unit='MiB'>64</memory>
			<os><type>hvm</type></os>
		</domain>`, "define", "/dev/stdin")
		DeferCleanup(func() { virsh("", "undefine", "foreign") })
		before := virsh("", "dumpxml", "foreign")

		Expect(run("list", "--names-only")).NotTo(ContainLine("foreign"))
		runFailing("create", "foreign")
		runFailing("start", "foreign")
		runFailing("rebase", "foreign", "--image", "first", "--no-confirm")
		runFailing("delete", "foreign", "--force")

		Expect(virsh("", "dumpxml", "foreign")).To(Equal(before))
		Expect(strings.TrimSpace(virsh("", "domstate", "foreign"))).To(Equal("shut off"))
	})
})
