package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/timeless/adviser-cli/golang/cmd"
	"github.com/timeless/adviser-cli/golang/utils/logger"
)

func main() {
	log := logger.GetLogger()

	// Set up the root command
	rootCmd := &cobra.Command{
		Use:   "adviser",
		Short: "Adviser CLI",
		Long:  "Command line interface for the Adviser platform",
		Run: func(cmd *cobra.Command, args []string) {
			// If no subcommand is specified, print help
			cmd.Help()
		},
	}

	// Print debug info if environment variable is set
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "https://api.adviser.sh"
	}
	log.Debug(fmt.Sprintf("DEBUG MODE - Backend URL=%s\n", backendURL))

	// Add all subcommands
	rootCmd.AddCommand(cmd.NewClusterCmd())
	rootCmd.AddCommand(cmd.NewJobCmd())
	rootCmd.AddCommand(cmd.NewRunCmd())
	rootCmd.AddCommand(cmd.NewInviteCmd())
	rootCmd.AddCommand(cmd.NewLoginCmd())
	rootCmd.AddCommand(cmd.NewSignupCmd())
	rootCmd.AddCommand(cmd.NewBillingCmd())

	// Execute the command
	if err := rootCmd.Execute(); err != nil {
		log.Error(fmt.Sprintf("Error executing command: %s", err))
		os.Exit(1)
	}
}
