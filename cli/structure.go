package cli

// CLI is the root of the command line. Quiet and Verbose apply to all commands.
type CLI struct {
	Quiet   bool `short:"q" xor:"verbosity" help:"Hide progress messages and the output of invoked commands."`
	Verbose bool `short:"v" xor:"verbosity" help:"Show additional debug output."`

	MachineCommonCmds `embed:"" group:"Shortcuts (for 'butze machine ...')"`

	Machine    MachineCmd     `cmd:"" aliases:"machines" help:"Manage machines."`
	Image      ImageCmd       `cmd:"" aliases:"images" help:"Manage image configurations."`
	Generation GenerationsCmd `cmd:"" aliases:"gen,generations" help:"Manage image generations."`
}

// MachineCmd groups the machine subcommands.
type MachineCmd struct {
	MachineCommonCmds `embed:""`
	Console           MachineConsoleCmd `cmd:"" help:"Connect to the serial console of the machine (invokes 'virsh console')."`
}

// MachineCommonCmds are the machine subcommands that are also available
// directly at the root (e.g. 'butze ls' for 'butze machine ls').
type MachineCommonCmds struct {
	Create MachineCreateCmd `cmd:"" help:"Create new machine(s) with given name(s)."`
	Delete MachineDeleteCmd `cmd:"" aliases:"rm" help:"Delete machine(s) with given name(s)."`
	Rebase MachineRebaseCmd `cmd:"" help:"Rebase machine(s) onto a new base image."`
	Start  MachineStartCmd  `cmd:"" help:"Start machine(s)."`
	Stop   MachineStopCmd   `cmd:"" help:"Stop machine(s)."`
	List   MachineListCmd   `cmd:"" aliases:"ls" help:"List existing machines"`
	SSH    MachineSSHCmd    `cmd:"" help:"Connect to a machine via SSH. NOTE: Host keys will not be checked."`
}

// ImageCmd groups the image subcommands.
type ImageCmd struct {
	List  ImageListCmd  `cmd:"" help:"List image configurations found."`
	Build ImageBuildCmd `cmd:"" help:"Update an image and create a new generation."`
}

// GenerationsCmd groups the generation subcommands.
type GenerationsCmd struct {
	List   GenerationsListCmd   `cmd:"" help:"List generations for an image found."`
	Delete GenerationsDeleteCmd `cmd:"" help:"Deletes a generation of an image."`
}

type MachineConsoleCmd struct {
	Name string `arg:"" help:"The machine to connect to."`
}

type MachineSSHCmd struct {
	User string   `optional:"" help:"The user to use while connecting."`
	Name string   `arg:"" help:"The machine to connect to."`
	Args []string `arg:"" optional:"" passthrough:"" help:"Following SSH parameters, passed to SSH."`
}

// MachineCreateCmd creates one or more machines. Unset flags fall back to
// vm_defaults in the config.
type MachineCreateCmd struct {
	Names          []string `arg:"" name:"name" help:"Name(s) of the machine(s) to create."`
	Image          string   `help:"Image to use for the machine (default: vm_defaults.image, 'default')."`
	Generation     string   `help:"Generation to use (default: <latest>)."`
	Hypervisor     string   `help:"Hypervisor to use, one of: 'kvm' (linux), 'hvf' (macos), 'qemu' (default: vm_defaults.domain_type)."`
	MountProvider  string   `help:"Mount provider to use, one of: '9p' (macos, legacy linux), 'virtiofs' (linux) (default: vm_defaults.mount_provider)."`
	MemoryMB       int      `help:"MB of RAM to assign to the VM (default: vm_defaults.memory_mb, 2048)."`
	Cores          int      `help:"Number of CPU Cores to assign to the VM (default: vm_defaults.cpu_cores, 2)."`
	DataDiskSizeGB int      `help:"GB of space to allocate for the machine's data disk (thin-provisioned, default: vm_defaults.data_disk_size_gb, 10)."`
	RootDiskSizeGB int      `help:"GB of space to allocate for the machine's root disk (thin-provisioned, default: vm_defaults.root_disk_size_gb, 40)"`
	Init           string   `help:"Script to execute once the machine starts up."`
	DirMounts      []string `short:"m" sep:"none" help:"Directories to mount into the VM, format: <host-path>:<vm-path>[:ro,rw] (default ro)"`
	Bridge         string   `help:"Host bridge to attach the VM's network interface to (default: vm_defaults.network_bridge, 'virbr0')."`
}

// MachineListCmd lists all machines managed by butze.
type MachineListCmd struct {
	NoHeader   bool   `help:"Omit header when printing output"`
	Image      string `help:"Filter machines by base image."`
	Generation string `help:"Filter machines by image generation."`
	PowerState string `help:"Filter machines by power-state. Possible values: 'on', 'off'."`
	NamesOnly  bool   `help:"Only print names and omit other data."`
}

// MachineDeleteCmd deletes a machine and its disks.
type MachineDeleteCmd struct {
	Names []string `name:"name" arg:"" help:"The machine(s) to delete."`
	Force bool     `short:"f" help:"Force stop the machine before deleting it."`
}

// MachineRebaseCmd replaces a machine's root disk with one based on another
// image generation.
type MachineRebaseCmd struct {
	Names      []string `arg:"" help:"The machine(s) to rebase."`
	Image      string   `name:"image" optional:"" help:"The new base image. (default: The current base image)"`
	Generation string   `name:"generation" optional:"" help:"The new generation of the image to rebase onto. (default: <latest>)"`
	NoConfirm  bool     `name:"no-confirm" help:"Skip confirmation for destructive operations."`
}

// MachineStartCmd starts a machine, optionally waiting until it has an IP.
type MachineStartCmd struct {
	Names []string `arg:"" help:"The machine(s) to start."`
	Wait  bool     `help:"Wait for the machine to be fully booted and ready to receive connections."`
}

// MachineStopCmd shuts a machine down, or kills it with --force.
type MachineStopCmd struct {
	Names []string `name:"name" arg:"" help:"The machine(s) to stop."`
	Force bool     `short:"f" help:"Immediately kill the domain using 'virsh destroy'."`
}

// ImageListCmd lists the available image configurations.
type ImageListCmd struct {
}

// GenerationsListCmd lists the generations built from an image.
type GenerationsListCmd struct {
	Image string `arg:"" help:"The image to list generations for."`
}

// ImageBuildCmd builds a new generation of an image. It prints the generation
// to stdout; everything else goes to stderr, and --quiet hides it.
type ImageBuildCmd struct {
	Images []string `arg:"" name:"image" help:"the image to build"`
}

// GenerationsDeleteCmd deletes one or all generations of an image, refusing
// generations that are still used by a machine.
type GenerationsDeleteCmd struct {
	NoConfirm  bool   `help:"Do not ask for confirmation before deleting the generation."`
	All        bool   `help:"Delete all generations for this image."`
	Unused     bool   `help:"Deletes all unused generations of this image."`
	Image      string `arg:"" help:"The image to delete a generation for."`
	Generation string `arg:"" optional:"" help:"The generation to delete."`
}
