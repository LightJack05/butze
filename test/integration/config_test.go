package integration_test

import (
	"strings"

	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Startup", func() {
	It("creates the directories butze needs", func() {
		run("image", "list")

		Expect(config.ImagesDir).To(BeADirectory())
		Expect(config.ImageGenerationsDir).To(BeADirectory())
		Expect(config.DisksDir).To(BeADirectory())
	})

	DescribeTable("refuses to run with an invalid option and attempts to name it in the first line (best effort)", func(option, content string) {
		writeConfig(content)

		firstLine, _, _ := strings.Cut(runFailing("image", "list"), "\n")
		Expect(firstLine).To(ContainSubstring(option))
	},
		Entry(nil, "builder_mode", "builder_mode: nix"),
		Entry(nil, "builder_image", "builder_image: ''"),
		Entry(nil, "builder_image", "builder_image: --privileged"),
		Entry(nil, "image", "vm_defaults: {image: ''}"),
		Entry(nil, "cpu_cores", "vm_defaults: {cpu_cores: 0}"),
		Entry(nil, "memory_mb", "vm_defaults: {memory_mb: -1}"),
		Entry(nil, "data_disk_size_gb", "vm_defaults: {data_disk_size_gb: 0}"),
		Entry(nil, "mount_provider", "vm_defaults: {mount_provider: nfs}"),
		Entry(nil, "mount_uid", "vm_defaults: {mount_uid: -1}"),
		Entry(nil, "mount_gid", "vm_defaults: {mount_gid: 4294967295}"),
		Entry(nil, "network_bridge", "vm_defaults: {network_bridge: 'a b'}"),
		Entry(nil, "domain_type", "vm_defaults: {domain_type: xen}"),
		Entry(nil, "cpu_architecture", "vm_defaults: {cpu_architecture: arm64}"),
		Entry(nil, "machine_type", "vm_defaults: {machine_type: ''}"),
	)

	DescribeTable("refuses to run with a YAML configuration that won't parse or has mismatched types", func(content string) {
		writeConfig(content)

		runFailing("image", "list")
	},
		// Won't parse, mismatched type on cores
		Entry(nil, "vm_defaults: {cpu_cores: many}"),
		// Won't parse, invalid YAML
		Entry(nil, "vm_defaults: [}"),
	)

	It("ignores options with a misspelled name", func() {
		writeConfig("sshuser: dev\n")
		run("image", "list")
	})
})
