package main

import (
	"github.com/dowhaus/apprun"
	"github.com/dowhaus/apprun-showcase/internal/cmd"
)

func main() {
	myApp := apprun.NewCLI(
		cmd.RootCmd,
		"showcase",
		"Showcase CLI exercising apprun and appconf",
		apprun.WithAutoDotEnv(true),
	)
	myApp.Run()
}
