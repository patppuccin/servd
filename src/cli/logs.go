package cli

import "github.com/spf13/cobra"

const helpLogsCmd = "Show logs from a service"

var (
	flagLogsWatch bool
	flagLogsLines int
	flagLogsSince string
	flagLogsLevel string
)

var logsCmd = &cobra.Command{
	Use:           "logs",
	Short:         helpLogsCmd,
	Long:          banner(helpLogsCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	logsCmd.Flags().SortFlags = false
	logsCmd.Flags().BoolVarP(&flagLogsWatch, "watch", "w", false, "live update the logs")
	logsCmd.Flags().IntVarP(&flagLogsLines, "lines", "n", 50, "number of lines to show")
	logsCmd.Flags().StringVar(&flagLogsSince, "since", "", "Show logs since timestamp (e.g., '2024-01-01' or '1h')")
	logsCmd.Flags().StringVar(&flagLogsLevel, "level", "", "Filter by log level (debug, info, warn, error)")
}
