// Package cli implements butze's command line interface on top of kong.
package cli

import (
	"github.com/LightJack05/butze/util"
	"github.com/alecthomas/kong"
)

// RunCli parses the command line, applies the output level and runs the
// selected command, exiting on error.
func RunCli() {
	var cliInstance CLI
	ctx := kong.Parse(
		&cliInstance,
		kong.Description("Manage on-demand Dev VMs."),
		kong.ShortUsageOnError(),
	)
	switch {
	case cliInstance.Quiet:
		util.SetOutputLevel(util.OutputQuiet)
	case cliInstance.Verbose:
		util.SetOutputLevel(util.OutputVerbose)
	}
	ctx.FatalIfErrorf(ctx.Run())
}
