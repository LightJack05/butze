package machine_test

import (
	"encoding/xml"
	"os"

	"github.com/LightJack05/butze/machine"
	"github.com/LightJack05/butze/virsh"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Machine names", func() {
	It("may contain letters, digits, '.', '_' and '-', and must start with letter", func() {
		for _, name := range []string{"my-machine", "Dev_1.2", "a"} {
			Expect(machine.ValidateMachineName(name)).To(Succeed(), "name %q", name)
		}
	})

	It("must not contain anything else, or start with a symbol", func() {
		for _, name := range []string{"", ".", "..", "-flag", "_a", "a/b", "../a", "a b", "a<b", "a\n", "ä"} {
			Expect(machine.ValidateMachineName(name)).NotTo(Succeed(), "name %q", name)
		}
	})
	It("may not start with a digit, underscore or dash", func() {
		for _, name := range []string{"1", "1a", "25", "-a", "_a", "64ab"} {
			Expect(machine.ValidateMachineName(name)).NotTo(Succeed(), "name %q", name)
		}
	})
})

var _ = Describe("IsMatch", func() {
	state := &machine.MachineState{
		PowerState: machine.MachinePowerStateRunning,
		Metadata:   virsh.MachineMetadata{Image: "minimal", Generation: "1"},
	}

	DescribeTable("filters", func(filter machine.MachineFilterCriteria, expected bool) {
		Expect(machine.IsMatch(state, &filter)).To(Equal(expected))
	},
		Entry("no criteria", machine.MachineFilterCriteria{}, true),
		Entry("same image", machine.MachineFilterCriteria{Image: new("minimal")}, true),
		Entry("other image", machine.MachineFilterCriteria{Image: new("golang")}, false),
		Entry("same generation", machine.MachineFilterCriteria{Generation: new("1")}, true),
		Entry("other generation", machine.MachineFilterCriteria{Generation: new("2")}, false),
		Entry("same power state", machine.MachineFilterCriteria{PowerState: new(machine.MachinePowerStateRunning)}, true),
		Entry("other power state", machine.MachineFilterCriteria{PowerState: new(machine.MachinePowerStateOff)}, false),
		Entry("all matching", machine.MachineFilterCriteria{Image: new("minimal"), Generation: new("1"), PowerState: new(machine.MachinePowerStateRunning)}, true),
		Entry("only some matching", machine.MachineFilterCriteria{Image: new("minimal"), Generation: new("2")}, false),
	)
})

var _ = Describe("BuildMetadata", func() {
	It("renders XML that contains the image and generation", func() {
		metadata := virsh.MachineMetadata{Image: "minimal", Generation: "0000000001798249005"}
		rendered, err := machine.BuildMetadata(&metadata)
		Expect(err).NotTo(HaveOccurred())

		var parsed virsh.MachineMetadata
		Expect(xml.Unmarshal([]byte(rendered), &parsed)).To(Succeed())
		Expect(parsed).To(Equal(metadata))
	})
})

var _ = Describe("BuildMountIDMap", func() {
	It("maps only the current host user and group to the guest IDs", func() {
		idMap := machine.BuildMountIDMap(1000, 100)

		Expect(idMap.UID).To(ConsistOf(machine.IDMapEntry{Start: 1000, Target: uint32(os.Getuid()), Count: 1}))
		Expect(idMap.GID).To(ConsistOf(machine.IDMapEntry{Start: 100, Target: uint32(os.Getgid()), Count: 1}))
	})
})
