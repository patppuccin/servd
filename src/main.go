package main

import (
	"os"

	"github.com/patppuccin/servd/src/cli"
)

func main() {
	if err := cli.ServdCmd.Execute(); err != nil {
		os.Stdout.WriteString("Error running the program: " + err.Error())
		os.Exit(1)
	}
}
