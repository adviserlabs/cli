package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/cmd"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

func main() {
	// Ensure .env file exists, create if it doesn't
	envFile := ".env"
	if _, err := os.Stat(envFile); os.IsNotExist(err) {
		// Create .env file with basic structure
		file, err := os.Create(envFile)
		if err == nil {
			file.WriteString("# Adviser CLI Configuration\n")
			file.WriteString("# This file stores cached user information\n\n")
			file.Close()
		}
	}

	// use .env file for extra environment loading - is needed
	// before logger is set up, so cannot log error if failure
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Could not load cached config.\n")
	}

	log := logger.GetLogger()

	// Generate request ID for this CLI invocation
	reqID := requestid.Generate()
	log.Debug(fmt.Sprintf("Request ID: %s", reqID))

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
	acpUrl := os.Getenv("ACP_URL")
	if acpUrl == "" {
		acpUrl = "https://acp.prod.adviser.sh"
	}
	aimlUrl := os.Getenv("AIML_URL")
	if aimlUrl == "" {
		aimlUrl = "https://aiml.prod.adviser.sh"
	}
	log.Debug(fmt.Sprintf("DEBUG MODE - Servers\n  ACP=%v,\n  AIML=%v", acpUrl, aimlUrl))

	// Add all subcommands
	rootCmd.AddCommand(cmd.NewClusterCmd())
	rootCmd.AddCommand(cmd.NewJobCmd())
	rootCmd.AddCommand(cmd.NewRunCmd())
	rootCmd.AddCommand(cmd.NewInviteCmd())
	rootCmd.AddCommand(cmd.NewLoginCmd())
	rootCmd.AddCommand(cmd.NewLogoutCmd())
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
