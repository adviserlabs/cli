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
	// Check if UI mode is requested
	if len(os.Args) > 1 && os.Args[1] == "ui" {
		cmd.ExecuteUI()
		return
	}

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
	log.Debug(fmt.Sprintf("DEBUG MODE - Backend URL=%v, ACP URL=%v", backendURL, acpUrl))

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
	
	// Add UI command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "ui",
		Short: "Interactive UI mode",
		Long:  "Start an interactive UI to navigate and select commands",
		Run: func(c *cobra.Command, args []string) {
			cmd.ExecuteUI()
		},
	})

	// Execute the command
	if err := rootCmd.Execute(); err != nil {
		log.Error(fmt.Sprintf("Error executing command: %s", err))
		os.Exit(1)
	}
}
