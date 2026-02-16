package cli

import "github.com/spf13/cobra"

const helpInitCmd = "Initialize a new service definition file"

var (
	flagInitTemplate    string
	flagInitInteractive bool
	flagInitForce       bool
	flagInitShowPath    bool
	flagInitOpenEditor  bool
)

var initCmd = &cobra.Command{
	Use:           "init",
	Short:         helpInitCmd,
	Long:          banner(helpInitCmd),
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	initCmd.Flags().SortFlags = false
	initCmd.Flags().StringVarP(&flagInitTemplate, "template", "t", "", "template to be used (local or remote)")
	initCmd.Flags().BoolVarP(&flagInitInteractive, "interactive", "i", false, "interactive mode")
	initCmd.Flags().BoolVarP(&flagInitForce, "force", "f", false, "force overwrite, if already exists")
	initCmd.Flags().BoolVarP(&flagInitShowPath, "show-path", "p", false, "show path to the created file")
	initCmd.Flags().BoolVar(&flagInitOpenEditor, "edit", false, "open editor after creation")
}
