package cli

import "github.com/spf13/cobra"

const helpEditCmd = "Edit an existing service definition"

var flagEditApply bool

var editCmd = &cobra.Command{
	Use:           "edit",
	Short:         helpEditCmd,
	Long:          banner(helpEditCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	editCmd.Flags().SortFlags = false
	editCmd.Flags().BoolVar(&flagEditApply, "apply", false, "apply changes & restart service after saving")
}
