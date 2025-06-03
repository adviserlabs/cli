package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/validation"
)

type InviteResponse struct {
	User    User   `json:"user"`
	Message string `json:"message"`
}

type User struct {
	Email string `json:"email"`
}

func NewInviteCmd() *cobra.Command {
	log := logger.GetLogger()
	var name, email string

	inviteCmd := &cobra.Command{
		Use:   "invite",
		Short: "Invite users to your organization",
		Long:  "Invite new users to join your organization on the Adviser platform",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running invite command")

			// Load environment variables
			_ = godotenv.Load()
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			// Validate user credentials
			valid, _ := credentials.ValidateCredentials()
			if !valid {
				log.Error("Please log in to invite users")
				return
			}

			// Load user credentials to get access token
			userCredentials, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Error loading credentials: %v", err))
				return
			}
			accessToken, exists := userCredentials["accessToken"]
			if !exists {
				log.Error("Access token not found. Please log in again.")
				return
			}

			// Get name from flag or prompt the user
			reader := bufio.NewReader(os.Stdin)
			if name == "" {
				fmt.Print("Enter the name of the user to invite: ")
				nameInput, _ := reader.ReadString('\n')
				name = strings.TrimSpace(nameInput)
			}

			// Get email from flag or prompt the user with validation
			if email == "" {
				for {
					fmt.Print("Enter the email of the user to invite: ")
					emailInput, _ := reader.ReadString('\n')
					emailInput = strings.TrimSpace(emailInput)

					emailInfo, err := validation.ValidateEmail(emailInput)
					if err != nil {
						fmt.Printf("Invalid email address: %v\n", err)
						continue
					}

					email = emailInfo.Normalized
					break
				}
			} else {
				// Validate the email provided via flag
				emailInfo, err := validation.ValidateEmail(email)
				if err != nil {
					log.Error(fmt.Sprintf("Invalid email address: %v", err))
					return
				}
				email = emailInfo.Normalized
			}

			// Prepare the payload
			invitePayload := map[string]string{
				"name":  name,
				"email": email,
			}

			// Convert to JSON
			jsonData, err := json.Marshal(invitePayload)
			if err != nil {
				log.Error(fmt.Sprintf("Error marshalling invite data: %v", err))
				return
			}

			// Send the POST request to invite the user
			client := &http.Client{}
			req, err := http.NewRequest(
				"POST",
				fmt.Sprintf("%s/api/v1/invite/", backendURL),
				bytes.NewBuffer(jsonData),
			)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}

			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("An error occurred while sending the invitation: %v", err))
				return
			}
			defer resp.Body.Close()

			// Handle the response
			if resp.StatusCode == http.StatusOK {
				body, err := io.ReadAll(resp.Body)
				if err != nil {
					log.Error(fmt.Sprintf("Error reading response: %v", err))
					return
				}

				var inviteResp InviteResponse
				if err := json.Unmarshal(body, &inviteResp); err != nil {
					log.Error(fmt.Sprintf("Error parsing response: %v", err))
					return
				}

				log.Info(fmt.Sprintf("Invitation sent successfully to %s.", inviteResp.User.Email))
				log.Info(fmt.Sprintf("Message: %s", inviteResp.Message))
			} else {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to invite user. Status code: %d", resp.StatusCode))
				log.Error(fmt.Sprintf("Error: %s", string(body)))
			}
		},
	}

	// Add flags for name and email
	inviteCmd.Flags().StringVar(&name, "name", "", "Name of the user to invite")
	inviteCmd.Flags().StringVar(&email, "email", "", "Email of the user to invite")

	return inviteCmd
}
