package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/cmd"
	"github.com/adviserlabs/cli/golang/cmd/cluster"
	"github.com/adviserlabs/cli/golang/cmd/job"
	"github.com/adviserlabs/cli/golang/cmd/store"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

func main() {
	// Load $PWD/.env file into environment variables, if one exists
	_ = godotenv.Load()

	log := logger.GetLogger()

	if err := config.Load(); err != nil {
		log.Error(fmt.Sprintf("Error loading config: %v", err))
		os.Exit(1)
	}

	// Generate request ID for this CLI invocation
	reqID := requestid.Generate()

	// Set up the root command
	rootCmd := &cobra.Command{
		Use:   "adviser",
		Short: "Adviser CLI",
		Long:  "Command line interface for the Adviser platform",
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
	log.Debug(fmt.Sprintf("reqID:%s API Servers\n  ACP=%v,\n  AIML=%v", reqID, acpUrl, aimlUrl))

	// Add all subcommands
	rootCmd.AddCommand(cmd.NewAISuggestCmd())
	rootCmd.AddCommand(cmd.NewBillingCmd())
	rootCmd.AddCommand(cmd.NewCliCmd())
	rootCmd.AddCommand(cmd.NewInviteCmd())
	rootCmd.AddCommand(cmd.NewLoginCmd())
	rootCmd.AddCommand(cmd.NewLogoutCmd())
	rootCmd.AddCommand(cmd.NewRunCmd())
	rootCmd.AddCommand(cmd.NewSignupCmd())
	rootCmd.AddCommand(cmd.NewStatusCmd())

	rootCmd.AddCommand(cluster.NewCmd())
	rootCmd.AddCommand(job.NewCmd())
	rootCmd.AddCommand(store.NewCmd())

	// Execute the command
	if err := rootCmd.Execute(); err != nil {
		log.Error(fmt.Sprintf("Error executing command: %v", err))
		os.Exit(1)
	}
}
