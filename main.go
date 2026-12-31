// Butze manages on-demand development VMs built from NixOS images.
package main

import (
	"fmt"
	"os"

	"github.com/LightJack05/butze/cli"
	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/setup"
)

// main loads the config, ensures butze's directories exist and runs the CLI.
func main() {
	if err := config.Setup(); err != nil {
		fmt.Fprintf(os.Stderr, "butze: error: setup failed: %v", err)
		os.Exit(1)
	}
	if err := setup.EnsureSetup(); err != nil {
		fmt.Fprintf(os.Stderr, "butze: %s", err.Error())
		os.Exit(1)
	}
	cli.RunCli()
}
