package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/cmd"
	"github.com/adviserlabs/cli/golang/utils/logger"
)

func main() {
	// use .env file for extra environment loading - is needed
	// before logger is set up, so cannot log error if failure
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Use .env file for extra configuration environment variables.\n")
	}

	log := logger.GetLogger()

	// Set up the root command
	rootCmd := &cobra.Command{
		Use:   "adviser",
		Short: "Adviser CLI",
		Long:  "Command line interface for the Adviser platform",
		Run: func(cmd *cobra.Command, args []string) {
			// If no subcommand is specified, print help
			_ = cmd.Help()
		},
	}

	// Print debug info if environment variable is set
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "https://api.adviser.sh"
	}
	acpUrl := os.Getenv("ACP_URL")
	if acpUrl == "" {
		acpUrl = "https://acp.adviser.sh"
	}
	aimlUrl := os.Getenv("AIML_URL")
	if acpUrl == "" {
		acpUrl = "https://aiml.adviser.sh"
	}
	log.Debug(fmt.Sprintf("DEBUG MODE - Servers\n  Backend=%v,\n  ACP=%v,\n  AIML=%v", backendURL, acpUrl, aimlUrl))

	// Add all subcommands
	rootCmd.AddCommand(cmd.NewClusterCmd())
	rootCmd.AddCommand(cmd.NewJobCmd())
	rootCmd.AddCommand(cmd.NewRunCmd())
	rootCmd.AddCommand(cmd.NewInviteCmd())
	rootCmd.AddCommand(cmd.NewLoginCmd())
	rootCmd.AddCommand(cmd.NewSignupCmd())
	rootCmd.AddCommand(cmd.NewBillingCmd())
	rootCmd.AddCommand(cmd.NewCliCmd())
	rootCmd.AddCommand(cmd.NewAISuggestCmd())

	// Execute the command
	if err := rootCmd.Execute(); err != nil {
		log.Error(fmt.Sprintf("Error executing command: %s", err))
		os.Exit(1)
	}
}
