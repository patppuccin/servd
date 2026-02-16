package cli

import "github.com/spf13/cobra"

const helpStatusCmd = "Show status of one or all services"

var (
	flagStatusOutputFormat string
	flagStatusAll          bool
)

var statusCmd = &cobra.Command{
	Use:           "status",
	Short:         helpStatusCmd,
	Long:          banner(helpStatusCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	statusCmd.Flags().SortFlags = false
	statusCmd.Flags().StringVarP(&flagStatusOutputFormat, "output", "o", "table", "output format (table, json, yaml, csv)")
	statusCmd.Flags().BoolVarP(&flagStatusAll, "all", "a", false, "Show all services")
}
