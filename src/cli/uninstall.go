package cli

import "github.com/spf13/cobra"

const helpUninstallCmd = "Uninstall a service from the system"

var (
	flagUninstallPurge   bool
	flagUninstallConfirm bool
)

var uninstallCmd = &cobra.Command{
	Use:           "uninstall",
	Short:         helpUninstallCmd,
	Long:          banner(helpUninstallCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	uninstallCmd.Flags().SortFlags = false
	uninstallCmd.Flags().BoolVar(&flagUninstallPurge, "purge", false, "Remove all service data and logs")
	uninstallCmd.Flags().BoolVar(&flagUninstallConfirm, "confirm", false, "Skip confirmation prompt")
}
