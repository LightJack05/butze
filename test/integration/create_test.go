package integration_test

import (
	"encoding/base64"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// domain is the part of a VM's libvirt XML that the specs look at.
type domain struct {
	Type   string `xml:"type,attr"`
	Memory int    `xml:"memory"`
	CPUs   int    `xml:"vcpu"`
	Disks  []struct {
		Source struct {
			File string `xml:"file,attr"`
		} `xml:"source"`
	} `xml:"devices>disk"`
	Filesystems []struct {
		Driver struct {
			Type string `xml:"type,attr"`
		} `xml:"driver"`
		UID []struct {
			Start  int `xml:"start,attr"`
			Target int `xml:"target,attr"`
			Count  int `xml:"count,attr"`
		} `xml:"idmap>uid"`
		Source struct {
			Dir string `xml:"dir,attr"`
		} `xml:"source"`
		Target struct {
			Dir string `xml:"dir,attr"`
		} `xml:"target"`
		ReadOnly *struct{} `xml:"readonly"`
	} `xml:"devices>filesystem"`
	Interface struct {
		Source struct {
			Bridge string `xml:"bridge,attr"`
		} `xml:"source"`
	} `xml:"devices>interface"`
	Credentials []string `xml:"sysinfo>oemStrings>entry"`
}

// readDomain returns the definition of a VM in the fake virsh.
func readDomain(name string) domain {
	GinkgoHelper()
	content, err := os.ReadFile(filepath.Join(domainsDir, name, "xml"))
	Expect(err).NotTo(HaveOccurred())
	var d domain
	Expect(xml.Unmarshal(content, &d)).To(Succeed())
	return d
}

// credential returns a systemd credential passed to the VM, decoded.
func (d domain) credential(name string) string {
	GinkgoHelper()
	for _, entry := range d.Credentials {
		if encoded, ok := strings.CutPrefix(entry, "io.systemd.credential.binary:"+name+"="); ok {
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			Expect(err).NotTo(HaveOccurred())
			return string(decoded)
		}
	}
	Fail("no credential " + name)
	return ""
}

// diskPath returns the path of a machine's disk.
func diskPath(machine, disk string) string {
	return filepath.Join(config.DisksDir, machine, disk)
}

var _ = Describe("butze create", func() {
	const (
		older = "0000000001700000000"
		newer = "0000000001750000000"
	)

	BeforeEach(func() {
		addGeneration("minimal", older)
		addGeneration("minimal", newer)
	})

	expectNothingCreated := func(name string) {
		GinkgoHelper()
		Expect(filepath.Join(domainsDir, name)).NotTo(BeAnExistingFile())
		Expect(filepath.Join(config.DisksDir, name)).NotTo(BeAnExistingFile())
	}

	It("creates a machine based on the latest generation, without starting it", func() {
		run("create", "m1", "--image", "minimal")

		Expect(run("list", "--no-header")).To(MatchRegexp(`^m1\s+shut off\s+minimal\s+` + newer + `\n$`))
		Expect(os.ReadFile(diskPath("m1", "overlay.qcow2"))).To(BeEquivalentTo("40G overlay of " + generationDisk("minimal", newer) + "\n"))
		disks := readDomain("m1").Disks
		Expect(disks).To(HaveLen(2))
		Expect(disks[0].Source.File).To(Equal(diskPath("m1", "overlay.qcow2")))
		Expect(disks[1].Source.File).To(Equal(diskPath("m1", "data.qcow2")))
	})

	It("uses the generation given by --generation", func() {
		run("create", "m1", "--image", "minimal", "--generation", older)

		Expect(run("list")).To(ContainSubstring(older))
		Expect(os.ReadFile(diskPath("m1", "overlay.qcow2"))).To(BeEquivalentTo("40G overlay of " + generationDisk("minimal", older) + "\n"))
	})

	It("creates the overlay with the specified size when given explicitly", func() {
		run("create", "m1", "--image", "minimal", "--root-disk-size-gb", "60")

		Expect(os.ReadFile(diskPath("m1", "overlay.qcow2"))).To(BeEquivalentTo("60G overlay of " + generationDisk("minimal", newer) + "\n"))
	})

	It("refuses to create a machine with <20GB root storage", func() {
		runFailing("create", "m1", "--image", "minimal", "--root-disk-size-gb", "10")
		expectNothingCreated("m1")
	})

	It("does the same as 'butze machine create'", func() {
		run("machine", "create", "m1", "--image", "minimal")
		Expect(run("list", "--names-only")).To(Equal("m1\n"))
	})

	It("creates multiple machines with the same settings", func() {
		// deduped
		run("create", "m1", "m2", "m1", "--image", "minimal", "--cores", "3")

		Expect(strings.Fields(run("list", "--names-only"))).To(ConsistOf("m1", "m2"))
		Expect(readDomain("m1").CPUs).To(Equal(3))
		Expect(readDomain("m2").CPUs).To(Equal(3))
	})

	It("takes the settings from the config, unless there is a flag", func() {
		writeConfig(`
vm_defaults:
  image: minimal
  cpu_cores: 3
  memory_mb: 4096
  data_disk_size_gb: 20
  root_disk_size_gb: 70
  network_bridge: br0
  domain_type: qemu
`)
		run("create", "configured")
		run("create", "flags", "--cores", "5", "--memory-mb", "1024", "--data-disk-size-gb", "7", "--root-disk-size-gb", "30", "--bridge", "br1", "--hypervisor", "kvm")

		d := readDomain("configured")
		Expect(d.CPUs).To(Equal(3))
		Expect(d.Memory).To(Equal(4096))
		Expect(d.Interface.Source.Bridge).To(Equal("br0"))
		Expect(d.Type).To(Equal("qemu"))
		Expect(os.ReadFile(diskPath("configured", "data.qcow2"))).To(BeEquivalentTo("empty disk of 20G\n"))
		Expect(os.ReadFile(diskPath("configured", "overlay.qcow2"))).To(BeEquivalentTo("70G overlay of " + generationDisk("minimal", newer) + "\n"))

		d = readDomain("flags")
		Expect(d.CPUs).To(Equal(5))
		Expect(d.Memory).To(Equal(1024))
		Expect(d.Interface.Source.Bridge).To(Equal("br1"))
		Expect(d.Type).To(Equal("kvm"))
		Expect(os.ReadFile(diskPath("flags", "data.qcow2"))).To(BeEquivalentTo("empty disk of 7G\n"))
		Expect(os.ReadFile(diskPath("flags", "overlay.qcow2"))).To(BeEquivalentTo("30G overlay of " + generationDisk("minimal", newer) + "\n"))
	})

	It("passes the init script to the machine unchanged", func() {
		script := "#!/bin/sh\necho \"<a> & 'b'\" > /data/ü\n"
		run("create", "m1", "--image", "minimal", "--init", script)

		Expect(readDomain("m1").credential("vm.setup")).To(Equal(script))
	})

	It("uses the template override from the config", func() {
		writeConfig("i_know_what_im_doing_config:\n  libvirt_domain_xml_template_override: <domain type='custom'><name>{{ .Config.Name }}</name></domain>\n")
		run("create", "m1", "--image", "minimal")

		Expect(readDomain("m1").Type).To(Equal("custom"))
	})

	Describe("directory mounts", func() {
		var project string

		BeforeEach(func() {
			project = filepath.Join(home, "a <b> & 'c'")
			Expect(os.Mkdir(project, 0o750)).To(Succeed())
		})

		It("mounts directories at the requested paths", func() {
			run("create", "m1", "--image", "minimal", "-m", project+":/home/dev/my project:rw", "-m", home+":/mnt")

			d := readDomain("m1")
			Expect(d.Filesystems).To(HaveLen(2))
			Expect(d.Filesystems[0].Source.Dir).To(Equal(project))
			Expect(d.Filesystems[0].ReadOnly).To(BeNil())
			Expect(d.Filesystems[1].Source.Dir).To(Equal(home))
			Expect(d.Filesystems[1].ReadOnly).NotTo(BeNil())

			// The guest finds each mount by its tag. fstab escapes spaces as \040.
			fstab := strings.Split(d.credential("fstab.extra"), "\n")
			Expect(fstab).To(HaveLen(2))
			Expect(fstab[0]).To(MatchRegexp(`^` + d.Filesystems[0].Target.Dir + ` /home/dev/my\\040project virtiofs \S*\brw\b\S* 0 0$`))
			Expect(fstab[1]).To(MatchRegexp(`^` + d.Filesystems[1].Target.Dir + ` /mnt virtiofs \S*\bro\b\S* 0 0$`))
		})

		It("mounts a directory with a comma in its path", func() {
			dir := filepath.Join(home, "a,b")
			Expect(os.Mkdir(dir, 0o750)).To(Succeed())
			run("create", "m1", "--image", "minimal", "-m", dir+":/mnt")

			Expect(readDomain("m1").Filesystems).To(HaveLen(1))
			Expect(readDomain("m1").Filesystems[0].Source.Dir).To(Equal(dir))
		})

		It("maps only the host user, to the configured guest user", func() {
			writeConfig("vm_defaults:\n  mount_uid: 1234\n")
			run("create", "m1", "--image", "minimal", "-m", project+":/mnt")

			mapping := readDomain("m1").Filesystems[0].UID
			Expect(mapping).To(HaveLen(1))
			Expect(mapping[0].Start).To(Equal(1234))
			Expect(mapping[0].Target).To(Equal(os.Getuid()))
			Expect(mapping[0].Count).To(Equal(1))
		})

		It("supports 9p", func() {
			run("create", "m1", "--image", "minimal", "-m", project+":/mnt", "--mount-provider", "9p")

			d := readDomain("m1")
			Expect(d.Filesystems[0].Driver.Type).NotTo(Equal("virtiofs"))
			Expect(d.credential("fstab.extra")).To(MatchRegexp(`^\S+ /mnt 9p \S*\bro\b`))
		})

		It("replaces the mounts from the config with those given by -m", func() {
			writeConfig("vm_defaults:\n  dir_mounts: [\"" + home + ":/from-config\"]\n")
			run("create", "configured", "--image", "minimal")
			run("create", "flags", "--image", "minimal", "-m", project+":/from-flag")

			Expect(readDomain("configured").Filesystems).To(HaveLen(1))
			Expect(readDomain("configured").Filesystems[0].Source.Dir).To(Equal(home))
			Expect(readDomain("flags").Filesystems).To(HaveLen(1))
			Expect(readDomain("flags").Filesystems[0].Source.Dir).To(Equal(project))
		})
	})

	DescribeTable("creates nothing for invalid requests", func(args ...string) {
		runFailing(append([]string{"create", "m1", "--image", "minimal"}, args...)...)
		expectNothingCreated("m1")
	},
		Entry("missing image", "--image", "missing"),
		Entry("missing generation", "--generation", "0000000000000000001"),
		Entry("invalid generation", "--generation", "../minimal/"+older),
		Entry("negative cores", "--cores=-1"),
		Entry("negative memory", "--memory-mb=-1"),
		Entry("negative disk size", "--data-disk-size-gb=-1"),
		Entry("unknown hypervisor", "--hypervisor", "xen"),
		Entry("unknown mount provider", "--mount-provider", "nfs"),
		Entry("invalid bridge", "--bridge", "br0'/>"),
		Entry("missing host directory", "-m", "/does/not/exist:/mnt"),
		Entry("two mounts at one path", "-m", "/:/mnt", "-m", "/usr:/mnt"),
	)

	It("creates nothing if any of the names is invalid", func() {
		runFailing("create", "m1", "../m2", "--image", "minimal")
		expectNothingCreated("m1")
	})

	DescribeTable("leaves nothing behind if a tool fails", func(tool string) {
		GinkgoT().Setenv("FAKE_FAIL", tool)

		Expect(runFailing("create", "m1", "--image", "minimal")).To(ContainSubstring("fake failure"))
		expectNothingCreated("m1")
	},
		Entry("qemu-img", "qemu-img"),
		Entry("virsh define", "virsh-define"),
	)

	It("does not touch an existing machine with the same name", func() {
		run("create", "m1", "--image", "minimal", "--generation", older)
		writeFile(diskPath("m1", "data.qcow2"), "precious data")

		runFailing("create", "m1", "--image", "minimal")

		Expect(os.ReadFile(diskPath("m1", "data.qcow2"))).To(BeEquivalentTo("precious data"))
		Expect(run("list")).To(ContainSubstring(older))
	})

	It("does not touch a VM of someone else with the same name", func() {
		addForeignVM("m1")

		runFailing("create", "m1", "--image", "minimal")

		Expect(os.ReadFile(filepath.Join(domainsDir, "m1", "xml"))).To(BeEquivalentTo("foreign"))
		Expect(filepath.Join(config.DisksDir, "m1")).NotTo(BeAnExistingFile())
	})
})
