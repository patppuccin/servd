package cli

import "github.com/spf13/cobra"

const helpEnableCmd = "Enable a service to start on boot"

var flagEnableNow bool

var enableCmd = &cobra.Command{
	Use:           "enable",
	Short:         helpEnableCmd,
	Long:          banner(helpEnableCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	enableCmd.Flags().SortFlags = false
	enableCmd.Flags().BoolVar(&flagEnableNow, "now", false, "also start the service immediately")
}
