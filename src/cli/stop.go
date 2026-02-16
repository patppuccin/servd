package cli

import "github.com/spf13/cobra"

const helpStopCmd = "Stop a running service"

var stopCmd = &cobra.Command{
	Use:           "stop",
	Short:         helpStopCmd,
	Long:          banner(helpStopCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
