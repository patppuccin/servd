package cli

import "github.com/spf13/cobra"

const helpStartCmd = "Start a stopped service"

var startCmd = &cobra.Command{
	Use:           "start",
	Short:         helpStartCmd,
	Long:          banner(helpStartCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	startCmd.Flags().SortFlags = false
}
