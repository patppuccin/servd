package cli

import "github.com/spf13/cobra"

const helpRestartCmd = "Restart a service"

var restartCmd = &cobra.Command{
	Use:           "restart",
	Short:         helpRestartCmd,
	Long:          banner(helpRestartCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
