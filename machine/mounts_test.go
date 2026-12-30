package machine_test

import (
	"os"
	"path/filepath"

	"github.com/LightJack05/butze/machine"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Directory mounts", func() {
	var hostDir string

	BeforeEach(func() {
		hostDir = GinkgoT().TempDir()
	})

	DescribeTable("modes", func(suffix string, readOnly bool) {
		Expect(machine.ParseDirMount(hostDir + ":/mnt" + suffix)).To(Equal(machine.VMDirectoryMount{
			SourcePath: hostDir, DestinationPath: "/mnt", ReadOnly: readOnly,
		}))
	},
		Entry("are read-only by default", "", true),
		Entry("can be read-only explicitly", ":ro", true),
		Entry("are writable only with rw", ":rw", false),
	)

	It("resolves a relative host path against the current directory", func() {
		Expect(os.Mkdir(filepath.Join(hostDir, "project"), 0o750)).To(Succeed())
		GinkgoT().Chdir(hostDir)

		mount, err := machine.ParseDirMount("project:/mnt")
		Expect(err).NotTo(HaveOccurred())
		Expect(mount.SourcePath).To(BeADirectory())
		Expect(filepath.IsAbs(mount.SourcePath)).To(BeTrue())
		Expect(filepath.Base(mount.SourcePath)).To(Equal("project"))
	})

	It("rejects invalid specs", func() {
		Expect(os.WriteFile(filepath.Join(hostDir, "file"), nil, 0o640)).To(Succeed())
		for _, spec := range []string{
			"",
			hostDir,
			":/mnt",
			hostDir + ":",
			hostDir + ":mnt",
			hostDir + ":/",
			hostDir + ":/mnt/..",
			hostDir + ":/mnt:",
			hostDir + ":/mnt:RW",
			hostDir + ":/mnt:rw:ro",
			hostDir + ":/mnt\n/etc",
			hostDir + "/missing:/mnt",
			hostDir + "/file:/mnt",
		} {
			_, err := machine.ParseDirMount(spec)
			Expect(err).To(HaveOccurred(), "spec %q", spec)
		}
	})

	It("parses multiple mounts in order", func() {
		mounts, err := machine.ParseDirMounts([]string{hostDir + ":/b", hostDir + ":/a:rw"})
		Expect(err).NotTo(HaveOccurred())
		Expect(mounts).To(Equal([]machine.VMDirectoryMount{
			{SourcePath: hostDir, DestinationPath: "/b", ReadOnly: true},
			{SourcePath: hostDir, DestinationPath: "/a", ReadOnly: false},
		}))
	})

	It("rejects two mounts onto the same path", func() {
		_, err := machine.ParseDirMounts([]string{hostDir + ":/mnt", GinkgoT().TempDir() + ":/mnt/"})
		Expect(err).To(HaveOccurred())
	})

	Describe("labels", func() {
		mount := machine.VMDirectoryMount{SourcePath: "/a", DestinationPath: "/b", ReadOnly: true}

		It("are the same for the same mount", func() {
			same := mount
			Expect(mount.GetLabel()).To(Equal(same.GetLabel()))
		})

		It("differ between mounts", func() {
			labels := map[string]bool{}
			for _, m := range []machine.VMDirectoryMount{
				mount,
				{SourcePath: "/a", DestinationPath: "/b", ReadOnly: false},
				{SourcePath: "/a", DestinationPath: "/c", ReadOnly: true},
				{SourcePath: "/a/b", DestinationPath: "/", ReadOnly: true},
				{SourcePath: "/b", DestinationPath: "/a", ReadOnly: true},
			} {
				labels[m.GetLabel()] = true
			}
			Expect(labels).To(HaveLen(5))
		})

		It("fit the 31 character limit of 9p mount tags, however long the paths are", func() {
			long := machine.VMDirectoryMount{SourcePath: "/" + string(make([]byte, 4000)), DestinationPath: "/b"}
			Expect(len(long.GetLabel())).To(BeNumerically("<=", 31))
		})
	})
})
