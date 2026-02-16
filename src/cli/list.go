package cli

import "github.com/spf13/cobra"

const helpListCmd = "List all installed services"

var (
	flagListOutputFormat string
	flagListDetailed     bool
	flagListStatusFilter []string
)

var listCmd = &cobra.Command{
	Use:           "list",
	Short:         helpListCmd,
	Long:          banner(helpListCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	listCmd.Flags().SortFlags = false
	listCmd.Flags().StringVarP(&flagListOutputFormat, "output", "o", "table", "output format (table, json, yaml, csv)")
	listCmd.Flags().BoolVarP(&flagListDetailed, "detailed", "d", false, "show detailed service information")
	listCmd.Flags().StringSliceVarP(&flagListStatusFilter, "status-filter", "s", []string{}, "filter by status (running, stopped, enabled, disabled)")
}
