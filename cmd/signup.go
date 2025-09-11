package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"

	"github.com/adviserlabs/cli/golang/utils/config"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/validation"
)

func NewSignupCmd() *cobra.Command {
	log := logger.GetLogger()

	signupCmd := &cobra.Command{
		Use:   "signup",
		Short: "Sign up for an Adviser account",
		Long:  "Create a new user account on the Adviser platform",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running signup command")

			// Load environment variables
			_ = godotenv.Load()
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			userSignupInfo := make(map[string]string)

			// 1. Personal Information
			fmt.Println("1. Personal Information")

			// Collect name and email using improved input system
			personalFields := []utils.Field{
				{
					Key:    "name",
					Prompt: "Enter your name",
				},
				{
					Key:    "email",
					Prompt: "Enter your email",
					Validator: func(email string) bool {
						_, err := validation.ValidateEmail(email)
						return err == nil
					},
					ErrorPrompt: "Please enter a valid email address",
				},
			}

			personalInfo := utils.CollectInputFields(personalFields)
			userSignupInfo["name"] = personalInfo["name"]

			// Validate and normalize the email
			emailInfo, err := validation.ValidateEmail(personalInfo["email"])
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Email validation failed: %v", err)))
				return
			}
			userSignupInfo["email"] = emailInfo.Normalized

			// 2. Password
			fmt.Println("\n2. Password")
			fmt.Println("Create a password. Use Uppercase, Lowercase, Numbers, and Special Characters")

			for {
				fmt.Print("New Password: ")
				passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error reading password: %v", err)))
					return
				}
				fmt.Println() // Add newline after password input

				password := string(passwordBytes)
				isValid, errorMessages := validation.ValidatePasswordWithErrors(password)
				if !isValid {
					// Move cursor up and overwrite with weakness indicator
					fmt.Printf("\033[1A\033[KNew Password: Weak/Insecure\n")
					// Now print validation errors
					for _, message := range errorMessages {
						fmt.Println(message)
					}
					continue
				}

				// Move cursor up and overwrite with strength indicator
				fmt.Printf("\033[1A\033[KNew Password: Strong/Secure\n")
				userSignupInfo["password"] = password

				fmt.Print("Type the password again: ")
				confirmPasswordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error reading confirmation password: %v", err)))
					return
				}
				fmt.Println() // Add newline after password input

				confirmPassword := string(confirmPasswordBytes)
				if userSignupInfo["password"] != confirmPassword {
					// Move cursor up and overwrite with mismatch indicator
					fmt.Printf("\033[1A\033[KType the password again: Passwords do not match\n")
					continue
				}

				// Move cursor up and overwrite with matching confirmation
				fmt.Printf("\033[1A\033[KType the password again: Matching Passwords Entered\n")
				userSignupInfo["passwordConfirmation"] = confirmPassword
				break
			}

			// 3. Organization
			fmt.Println("\n3. Organization")
			fmt.Println("Your organization is likely the name of your company or team within the company.")
			fmt.Println("If your company/team is already set up, you should instead ask your Adviser admninistrator for an invite.")
			fmt.Println("Organization name must be 32 or fewer characters, letters, numbers, and a few punctuation marks.")

			orgNameRegex := regexp.MustCompile(`^[a-zA-Z0-9\ \-\,\.\"\'\(\)\!\:]*$`)

			orgField := utils.Field{
				Key:    "organization",
				Prompt: "Enter your organization",
				Validator: func(org string) bool {
					if len(org) > 32 {
						return false
					}
					return orgNameRegex.MatchString(org)
				},
				ErrorPrompt: "32 or fewer characters, letters, numbers, dashes, quotes, dots, and commas only, please!",
			}

			orgInfo := utils.CollectInputFields([]utils.Field{orgField})
			userSignupInfo["organization"] = orgInfo["organization"]

			// 4. Finalizing signup
			fmt.Println("\n4. Finalizing your Signup")

			// Prepare request body
			jsonData, err := json.Marshal(userSignupInfo)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error marshalling signup data: %v", err)))
				return
			}

			// Send signup request
			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/signup/", backendURL), bytes.NewBuffer(jsonData))
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating signup request: %v", err)))
				return
			}
			req.Header.Set("Content-Type", "application/json")
			requestid.AddToRequest(req)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError("Failed to signup due to error on signup API call!"))
				log.Debug(fmt.Sprintf("Failure was due to %v", err))
				return
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == http.StatusOK {
				// Cache the user information from signup form
				config.Set(config.DefaultCustName, userSignupInfo["name"])
				config.Set(config.DefaultCustEmail, userSignupInfo["email"])
				config.Set(config.DefaultCustOrganization, userSignupInfo["organization"])

				if err := config.WriteConfig(); err != nil {
					log.Debug(fmt.Sprintf("Failed to save user profile to %s: %v", viper.ConfigFileUsed(), err))
				}

				log.Info("Signup Initiated. Check your email to validate it and complete the signup process.")
			} else {
				log.Error(requestid.FormatError("Back-end Signup Initiation Failure. Please contact your Adviser technical support team. Reference your email address."))
				log.Debug(fmt.Sprintf("Failure on %s/api/v1/signup/ %d %s", backendURL, resp.StatusCode, string(body)))
			}
		},
	}

	return signupCmd
}
