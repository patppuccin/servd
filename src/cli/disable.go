package cli

import "github.com/spf13/cobra"

const helpDisableCmd = "Disable a service from starting on boot"

var flagDisableNow bool

var disableCmd = &cobra.Command{
	Use:           "disable",
	Short:         helpDisableCmd,
	Long:          banner(helpDisableCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	disableCmd.Flags().SortFlags = false
	disableCmd.Flags().BoolVar(&flagDisableNow, "now", false, "also stop the service immediately")
}
