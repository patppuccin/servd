package cli

import "github.com/spf13/cobra"

const helpValidateCmd = "Validate a service definition file"

var validateCmd = &cobra.Command{
	Use:           "validate",
	Short:         helpValidateCmd,
	Long:          banner(helpValidateCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
