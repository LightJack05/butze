package cli

import "github.com/alecthomas/kong"

func RunCli() {
	var cliInstance CLI
	ctx := kong.Parse(
		&cliInstance,
		kong.Description("Manage on-demand Dev VMs."),
		kong.ShortUsageOnError(),
	)
	ctx.FatalIfErrorf(ctx.Run())
}
