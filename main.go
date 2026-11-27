package main

import (
	"fmt"

	"github.com/LightJack05/butze/cli"
	"github.com/LightJack05/butze/config"
	"github.com/LightJack05/butze/setup"
)

func main() {
	config.Setup()
	if err := setup.EnsureSetup(); err != nil {
		fmt.Printf("butze: %s", err.Error())
	}
	cli.RunCli()
}
