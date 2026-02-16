package main

import (
	"os"

	"github.com/patppuccin/servd/src/cli"
	"github.com/patppuccin/servd/src/service"
)

func main() {

	if len(os.Args) > 2 && os.Args[1] == "__svc_exec__" {
		serviceName := os.Args[2]
		// if svc.Interactive() {
		// 	os.Stderr.WriteString("Error: " + os.Args[1] + "is an internal subcommand used for service management.\n")
		// 	os.Stderr.WriteString("Error: Use " + os.Args[0] + " start " + serviceName + " to start the service.\n")
		// 	os.Exit(1)
		// }
		service.Run(serviceName)
		return
	}

	if err := cli.ServdCmd.Execute(); err != nil {
		os.Stderr.WriteString("Error running the program: " + err.Error())
		os.Exit(1)
	}
}
