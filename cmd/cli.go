package cmd

import (
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/spf13/cobra"
)

func NewCliCmd() *cobra.Command {
	log := logger.GetLogger()

	cliCmd := &cobra.Command{
		Use:   "cli",
		Short: "CLI-related commands",
		Long:  "Commands related to the CLI itself, such as version, platform info, and updating",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cli command")
			_ = cmd.Help()
		},
	}

	// Add subcommands
	cliCmd.AddCommand(NewCliInfoCmd())
	cliCmd.AddCommand(NewCliUpdateCmd())
	cliCmd.AddCommand(NewCliDocsCmd())
	cliCmd.AddCommand(NewCliDoctorCmd())
	cliCmd.AddCommand(NewCliForgotCmd())

	return cliCmd
}
