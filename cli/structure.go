package cli

type CLI struct {
	Quiet   bool `short:"q" xor:"verbosity" help:"Hide progress messages and the output of invoked commands (it is still shown if they fail)."`
	Verbose bool `short:"v" xor:"verbosity" help:"Show additional debug output."`

	Machine    MachineCmd     `cmd:"" aliases:"machines" help:"Manage machines."`
	Image      ImageCmd       `cmd:"" aliases:"images" help:"Manage image configurations."`
	Generation GenerationsCmd `cmd:"" aliases:"gen,generations" help:"Manage image generations."`
}

type MachineCmd struct {
	Create MachineCreateCmd `cmd:"" help:"Create a new machine."`
	Delete MachineDeleteCmd `cmd:"" help:"Delete a machine."`
	Rebase MachineRebaseCmd `cmd:"" help:"Rebase a machine onto a new base image."`
	Start  MachineStartCmd  `cmd:"" help:"Start a machine that is currently shut down."`
	Stop   MachineStopCmd   `cmd:"" help:"Stop a machine that is currently running."`
	List   MachineListCmd   `cmd:"" help:"List existing machines"`
}

type ImageCmd struct {
	List  ImageListCmd  `cmd:"" help:"List image configurations found."`
	Build ImageBuildCmd `cmd:"" help:"Update an image and create a new generation."`
}

type GenerationsCmd struct {
	List   GenerationsListCmd   `cmd:"" help:"List generations for an image found."`
	Delete GenerationsDeleteCmd `cmd:"" help:"Deletes a generation of an image."`
}

type MachineCreateCmd struct {
	Names          []string `arg:"" name:"name" help:"Name of the machine(s) to create."`
	Image          string   `help:"Image to use for the machine (default: vm_defaults.image, 'default')."`
	Generation     string   `help:"Generation to use (default: <latest>)."`
	Hypervisor     string   `help:"Hypervisor to use, one of: 'kvm' (linux), 'hvf' (macos), 'qemu' (default: vm_defaults.domain_type)."`
	MountProvider  string   `help:"Mount provider to use, one of: '9p' (macos, legacy linux), 'virtiofs' (linux) (default: vm_defaults.mount_provider)."`
	MemoryMB       int      `help:"MB of RAM to assign to the VM (default: vm_defaults.memory_mb, 2048)."`
	Cores          int      `help:"Number of CPU Cores to assign to the VM (default: vm_defaults.cpu_cores, 2)."`
	DataDiskSizeGB int      `help:"GB of space to allocate for the machine's data disk (thin-provisioned, default: vm_defaults.data_disk_size_gb, 10)."`
	Init           string   `help:"Script to execute once the machine starts up."`
	DirMounts      []string `short:"m" help:"Directories to mount into the VM, format: <host-path>:<vm-path>[:ro,rw] (default ro)"`
	Bridge         string   `help:"Host bridge to attach the VM's network interface to (default: vm_defaults.network_bridge, 'virbr0')."`
}

type MachineListCmd struct {
}

type MachineDeleteCmd struct {
	Name  string `arg:"" help:"The machine to delete."`
	Force bool   `short:"f" help:"Force stop the machine before deleting it."`
}

type MachineRebaseCmd struct {
	Name       string `arg:"" help:"The machine to rebase."`
	Image      string `name:"image" optional:"" help:"The new base image. (default: The current base image)"`
	Generation string `name:"generation" optional:"" help:"The new generation of the image to rebase onto. (default: <latest>)"`
	NoConfirm  bool   `name:"no-confirm" help:"Skip confirmation for destructive operations."`
}

type MachineStartCmd struct {
	Name string `arg:"" help:"The machine to start."`
	Wait bool   `help:"Wait for the machine to be fully booted and ready to receive connections."`
}

type MachineStopCmd struct {
	Name  string `arg:"" help:"The machine to stop."`
	Force bool   `short:"f" help:"Immediately kill the domain using 'virsh destroy'."`
}

type ImageListCmd struct {
}

type GenerationsListCmd struct {
	Image string `arg:"" help:"The image to list generations for."`
}

// ImageBuildCmd prints the new generation to stdout; everything else goes to
// stderr, and --quiet hides it.
type ImageBuildCmd struct {
	Image string `arg:"" help:"the image to build"`
}

type GenerationsDeleteCmd struct {
	NoConfirm  bool   `help:"Do not ask for confirmation before deleting the generation."`
	All        bool   `help:"Delete all generations for this image."`
	Unused     bool   `help:"Currently not implemented. RESERVED: Will delete all unused generations of this image."`
	Image      string `arg:"" help:"The image to delete a generation for."`
	Generation string `arg:"" optional:"" help:"The generation to delete."`
}
