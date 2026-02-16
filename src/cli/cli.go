package cli

import (
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/patppuccin/servd/src/consts"
	"github.com/patppuccin/servd/src/helpers"
	"github.com/spf13/cobra"
)

type cliLogger struct{}

func (c cliLogger) Debug(msg string) {
	os.Stdout.WriteString(color.New(color.FgHiBlack).Sprint("[~]") + " " + msg + "\n")
}

func (c cliLogger) Info(msg string) {
	os.Stdout.WriteString(color.New(color.FgBlue).Sprint("[i]") + " " + msg + "\n")
}

func (c cliLogger) Warn(msg string) {
	os.Stdout.WriteString(color.New(color.FgYellow).Sprint("[!]") + " " + msg + "\n")
}

func (c cliLogger) Error(msg string) {
	os.Stdout.WriteString(color.New(color.FgRed).Sprint("[x]") + " " + msg + "\n")
}

var log = cliLogger{}

func banner(msg string) string {
	var sb strings.Builder
	sb.WriteString(consts.AppBanner)
	sb.WriteString("\n")
	sb.WriteString(color.New(color.FgBlue).Sprint(msg))
	sb.WriteString("\n")
	return sb.String()
}

var (
	flagGlobalConfigFile string
	flagGlobalQuiet      bool
	flagGlobalEditor     string
)

var ServdCmd = &cobra.Command{
	Use:           consts.AppName,
	Short:         consts.AppDesc,
	Long:          banner(consts.AppDesc),
	Version:       consts.AppVersion,
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	cobra.EnableCommandSorting = false
	ServdCmd.CompletionOptions.DisableDefaultCmd = true

	var footer string
	installed, running := helpers.GetManagerStat(flagGlobalConfigFile)

	if !installed {
		footer = color.New(color.FgRed).Sprint("\nservd manager not installed. Run: servd self install")
	} else if !running {
		footer = color.New(color.FgYellow).Sprint("\nservd manager not running. Run: servd self start")
	}

	ServdCmd.SetHelpTemplate(ServdCmd.HelpTemplate() + footer)

	ServdCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		cmd.Help()
		os.Stdout.WriteString("\n")
		log.Error(err.Error())
		os.Stdout.WriteString("\n")
		os.Exit(1)
		return nil
	})

	ServdCmd.PersistentFlags().StringVarP(&flagGlobalConfigFile, "config", "c", "", "custom config file location")
	ServdCmd.PersistentFlags().BoolVarP(&flagGlobalQuiet, "quiet", "q", false, "show only the errors")
	ServdCmd.PersistentFlags().StringVarP(&flagGlobalEditor, "editor", "e", "", "select the editor to use")

	ServdCmd.AddCommand(initCmd)
	ServdCmd.AddCommand(editCmd)
	ServdCmd.AddCommand(validateCmd)
	ServdCmd.AddCommand(installCmd)
	ServdCmd.AddCommand(uninstallCmd)
	ServdCmd.AddCommand(startCmd)
	ServdCmd.AddCommand(stopCmd)
	ServdCmd.AddCommand(restartCmd)
	ServdCmd.AddCommand(enableCmd)
	ServdCmd.AddCommand(disableCmd)
	ServdCmd.AddCommand(statusCmd)
	ServdCmd.AddCommand(logsCmd)
	ServdCmd.AddCommand(listCmd)
	ServdCmd.AddCommand(selfCmd)

}
