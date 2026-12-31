package config_test

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Setup", func() {
	var home string

	BeforeEach(func() {
		home = GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CONFIG_HOME", "")
		GinkgoT().Setenv("XDG_DATA_HOME", "")
	})

	Describe("paths", func() {
		BeforeEach(func() {
			if runtime.GOOS != "linux" {
				Skip("documented paths are for Linux")
			}
		})

		It("uses the documented locations below the home directory", func() {
			Expect(config.Setup()).NotTo(HaveOccurred())

			Expect(config.ImagesDir).To(Equal(filepath.Join(home, ".config/butze/images")))
			Expect(config.ImageGenerationsDir).To(Equal(filepath.Join(home, ".local/share/butze/imageGenerations")))
			Expect(config.DisksDir).To(Equal(filepath.Join(home, ".local/share/butze/disks")))
		})

		It("uses the XDG directories if they are set", func() {
			GinkgoT().Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg-config"))
			GinkgoT().Setenv("XDG_DATA_HOME", filepath.Join(home, "xdg-data"))
			config.Setup()

			Expect(config.ImagesDir).To(Equal(filepath.Join(home, "xdg-config/butze/images")))
			Expect(config.ImageGenerationsDir).To(Equal(filepath.Join(home, "xdg-data/butze/imageGenerations")))
			Expect(config.DisksDir).To(Equal(filepath.Join(home, "xdg-data/butze/disks")))
		})
	})

	Describe("configuration", func() {
		// load runs Setup with the given config.yaml.
		load := func(content string) *config.Config {
			GinkgoHelper()
			config.Setup()
			Expect(os.MkdirAll(config.ConfigDir, 0o750)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(config.ConfigDir, "config.yaml"), []byte(content), 0o640)).To(Succeed())
			config.Setup()
			return config.CurrentConfig
		}

		It("has the documented defaults without a config file", func() {
			config.Setup()

			c := config.CurrentConfig
			Expect(c.BuilderMode).To(BeEquivalentTo("host"))
			Expect(c.BuilderImage).To(Equal("docker.io/nixos/nix:latest"))
			Expect(c.SSHUser).To(BeEmpty())
			Expect(c.SSHKeyFile).To(BeEmpty())
			Expect(c.VMDefaults.Image).To(Equal("default"))
			Expect(c.VMDefaults.CPUCores).To(BeEquivalentTo(2))
			Expect(c.VMDefaults.MemoryMB).To(BeEquivalentTo(2048))
			Expect(c.VMDefaults.DataDiskSizeGB).To(BeEquivalentTo(10))
			Expect(c.VMDefaults.DirMounts).To(BeEmpty())
			Expect(c.VMDefaults.MountUID).To(BeEquivalentTo(1000))
			Expect(c.VMDefaults.MountGID).To(BeEquivalentTo(1000))
			Expect(c.VMDefaults.NetworkBridge).To(Equal("virbr0"))
		})

		It("has the documented platform-specific defaults", func() {
			Expect(config.Setup()).NotTo(HaveOccurred())

			d := config.CurrentConfig.VMDefaults
			switch runtime.GOOS {
			case "linux":
				Expect(d.DomainType).To(BeEquivalentTo("kvm"))
				Expect(d.MountProvider).To(BeEquivalentTo("virtiofs"))
			case "darwin":
				Expect(d.DomainType).To(BeEquivalentTo("hvf"))
				Expect(d.MountProvider).To(BeEquivalentTo("9p"))
			}
			switch runtime.GOARCH {
			case "amd64":
				Expect(d.CPUArchitecture).To(BeEquivalentTo("x86_64"))
				Expect(d.MachineType).To(Equal("q35"))
			case "arm64":
				Expect(d.CPUArchitecture).To(BeEquivalentTo("aarch64"))
				Expect(d.MachineType).To(Equal("virt"))
			}
		})

		It("keeps the defaults of options that are not in the file", func() {
			c := load("ssh_user: dev\nvm_defaults:\n  image: minimal\n  cpu_cores: 4\n")

			Expect(c.SSHUser).To(Equal("dev"))
			Expect(c.VMDefaults.Image).To(Equal("minimal"))
			Expect(c.VMDefaults.CPUCores).To(BeEquivalentTo(4))
			Expect(c.VMDefaults.MemoryMB).To(BeEquivalentTo(2048))
			Expect(c.BuilderMode).To(BeEquivalentTo("host"))
		})

		It("reads every documented option", func() {
			c := load(`
builder_mode: podman
builder_image: example.com/nix:1
ssh_user: dev
ssh_key_file: /home/me/.ssh/key
vm_defaults:
  image: golang
  cpu_cores: 3
  memory_mb: 4096
  data_disk_size_gb: 20
  root_disk_size_gb: 50
  dir_mounts: ["/a:/b:rw"]
  mount_provider: 9p
  mount_uid: 1001
  mount_gid: 1002
  network_bridge: br0
  domain_type: qemu
  cpu_architecture: aarch64
  machine_type: virt
i_know_what_im_doing_config:
  libvirt_domain_xml_template_override: <domain/>
  ssh_opts_override: ["-4"]
`)

			Expect(c).To(Equal(&config.Config{
				BuilderMode:  "podman",
				BuilderImage: "example.com/nix:1",
				SSHUser:      "dev",
				SSHKeyFile:   "/home/me/.ssh/key",
				VMDefaults: config.VMDefaults{
					Image:           "golang",
					CPUCores:        3,
					MemoryMB:        4096,
					DataDiskSizeGB:  20,
					RootDiskSizeGB:  50,
					DirMounts:       []string{"/a:/b:rw"},
					MountProvider:   "9p",
					MountUID:        1001,
					MountGID:        1002,
					NetworkBridge:   "br0",
					DomainType:      "qemu",
					CPUArchitecture: "aarch64",
					MachineType:     "virt",
				},
				IKnowWhatImDoingConfig: config.IKnowWhatImDoingConfig{
					LibvirtDomainXmlTemplateOverride: "<domain/>",
					SSHOptsOverride:                  []string{"-4"},
				},
			}))
		})
	})
})
