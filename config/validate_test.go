package config_test

import (
	"github.com/LightJack05/butze/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Validators", func() {
	expect := func(validate func(string) error, valid, invalid []string) {
		GinkgoHelper()
		for _, value := range valid {
			Expect(validate(value)).To(Succeed(), "value %q", value)
		}
		for _, value := range invalid {
			Expect(validate(value)).NotTo(Succeed(), "value %q", value)
		}
	}

	It("accepts only the supported domain types", func() {
		expect(func(s string) error { return config.ValidateDomainType(config.DomainType(s)) },
			[]string{"kvm", "hvf", "qemu"},
			[]string{"", "KVM", "xen", "kvm "})
	})

	It("accepts only the supported mount providers", func() {
		expect(func(s string) error { return config.ValidateMountProvider(config.MountProvider(s)) },
			[]string{"virtiofs", "9p"},
			[]string{"", "nfs", "VirtioFS"})
	})

	It("accepts only the supported CPU architectures", func() {
		expect(func(s string) error { return config.ValidateCPUArchitecture(config.CPUArchitecture(s)) },
			[]string{"x86_64", "aarch64"},
			[]string{"", "amd64", "arm64"})
	})

	It("accepts libvirt machine types that are safe in the domain XML", func() {
		expect(config.ValidateMachineType,
			[]string{"q35", "virt", "pc-q35-9.2"},
			[]string{"", "q35'/>", "a b", "q35\n"})
	})

	It("accepts bridge names of up to 15 characters that are safe in the domain XML", func() {
		expect(config.ValidateNetworkBridge,
			[]string{"virbr0", "br-lan", "br0.100", "a23456789012345"},
			[]string{"", "a234567890123456", "br0'/>", "a b", "a/b", "br0\n"})
	})

	It("accepts only numbers greater than zero", func() {
		Expect(config.ValidatePositive(1)).To(Succeed())
		Expect(config.ValidatePositive(0)).NotTo(Succeed())
		Expect(config.ValidatePositive(-1)).NotTo(Succeed())
	})
})
