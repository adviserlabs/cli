package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

func NewLogoutCmd() *cobra.Command {
	log := logger.GetLogger()

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Log out of Adviser",
		Long:  "Log out of the Adviser platform and revoke your refresh token",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running logout command")

			// Load environment variables
			_ = godotenv.Load()
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			// Load existing credentials
			existingCreds, err := credentials.LoadCredentials()
			if err != nil {
				log.Info("No active session found.")
				return
			}

			var refreshToken string
			if token, exists := existingCreds["refreshToken"]; exists {
				refreshToken = token
			}

			if refreshToken == "" {
				log.Info("No active session found.")
				return
			}

			// Revoke the refresh token
			revokeData := map[string]string{"refreshToken": refreshToken}
			revokeJSON, err := json.Marshal(revokeData)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error preparing logout request: %v", err)))
				return
			}

			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/revoke-refresh-token/", backendURL), bytes.NewBuffer(revokeJSON))
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating logout request: %v", err)))
				return
			}
			req.Header.Set("Content-Type", "application/json")
			requestid.AddToRequest(req)
			
			client := &http.Client{}
			response, err := client.Do(req)

			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error revoking token: %v", err)))
				return
			}

			if response != nil {
				defer response.Body.Close()
				if response.StatusCode == http.StatusOK {
					log.Debug("Token revocation was successful")
				} else {
					log.Debug(fmt.Sprintf("Token revocation returned status: %d", response.StatusCode))
				}
			}

			// Clear local credentials regardless of revocation result
			// (user may want to clear local state even if server call fails)
			err = credentials.ClearCredentials()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error clearing local credentials: %v", err)))
				return
			}

			log.Info("Successfully logged out.")
		},
	}

	return logoutCmd
}
