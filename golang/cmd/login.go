package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/timeless/adviser-cli/golang/utils/logger"
)

func NewLoginCmd() *cobra.Command {
	log := logger.GetLogger()

	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to Adviser",
		Long:  "Log in to the Adviser platform with your credentials",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running login command")
			fmt.Println("[TODO] This command would log in a user")
			// TODO: This would implement the functionality from commands/login.py
			// - Prompt for email and password
			// - Send login request to the backend API
			// - Store the access token and refresh token
			// - Validate the credentials
			// - Update DB with AWS account info
		},
	}

	return loginCmd
}
