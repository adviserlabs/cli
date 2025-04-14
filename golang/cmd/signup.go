package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/timeless/adviser-cli/golang/utils/logger"
)

func NewSignupCmd() *cobra.Command {
	log := logger.GetLogger()

	signupCmd := &cobra.Command{
		Use:   "signup",
		Short: "Sign up for an Adviser account",
		Long:  "Create a new user account on the Adviser platform",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running signup command")
			fmt.Println("[TODO] This command would sign up a new user")
			// TODO: This would implement the functionality from commands/signup.py
			// - Collect user information (name, email, password)
			// - Validate email and password
			// - Collect organization information
			// - Send signup request to the backend API
			// - Prompt the user to check their email to complete signup
		},
	}

	return signupCmd
}
