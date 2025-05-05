package cmd

import (
	"github.com/spf13/cobra"
	"github.com/adviserlabs/cli/golang/utils/logger"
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

	return cliCmd
}
