package cli

import "github.com/spf13/cobra"

const (
	helpSelfCmd       = "Manage the servd command as a system service"
	helpSelfInstall   = "Install servd as a system service"
	helpSelfUninstall = "Uninstall servd from the system"
	helpSelfStart     = "Start servd as a system service"
	helpSelfStop      = "Stop servd as a system service"
	helpSelfRestart   = "Restart servd as a system service"
	helpSelfEnable    = "Enable servd to start on boot"
	helpSelfDisable   = "Disable servd from starting on boot"
)

var selfCmd = &cobra.Command{
	Use:           "self",
	Short:         helpSelfCmd,
	Long:          banner(helpSelfCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
