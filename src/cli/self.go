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

var selfInstallCmd = &cobra.Command{
	Use:           "install",
	Short:         helpSelfInstall,
	Long:          banner(helpSelfInstall),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var selfUninstallCmd = &cobra.Command{
	Use:           "uninstall",
	Short:         helpSelfUninstall,
	Long:          banner(helpSelfUninstall),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var selfStartCmd = &cobra.Command{
	Use:           "start",
	Short:         helpSelfStart,
	Long:          banner(helpSelfStart),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var selfStopCmd = &cobra.Command{
	Use:           "stop",
	Short:         helpSelfStop,
	Long:          banner(helpSelfStop),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var selfRestartCmd = &cobra.Command{
	Use:           "restart",
	Short:         helpSelfRestart,
	Long:          banner(helpSelfRestart),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var selfEnableCmd = &cobra.Command{
	Use:           "enable",
	Short:         helpSelfEnable,
	Long:          banner(helpSelfEnable),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var selfDisableCmd = &cobra.Command{
	Use:           "disable",
	Short:         helpSelfDisable,
	Long:          banner(helpSelfDisable),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	selfCmd.AddCommand(selfInstallCmd)
	selfCmd.AddCommand(selfUninstallCmd)
	selfCmd.AddCommand(selfStartCmd)
	selfCmd.AddCommand(selfStopCmd)
	selfCmd.AddCommand(selfRestartCmd)
	selfCmd.AddCommand(selfEnableCmd)
	selfCmd.AddCommand(selfDisableCmd)
}
