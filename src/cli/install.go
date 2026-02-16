package cli

import "github.com/spf13/cobra"

const helpInstallCmd = "Install a service to run as a system service"

var (
	flagInstallNow    bool
	flagInstallEnable bool
)

var installCmd = &cobra.Command{
	Use:           "install",
	Short:         helpInstallCmd,
	Long:          banner(helpInstallCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	installCmd.Flags().SortFlags = false
	installCmd.Flags().BoolVar(&flagInstallNow, "now", false, "start service immediately after install")
	installCmd.Flags().BoolVar(&flagInstallEnable, "enable", false, "enable service to start on boot")
}
