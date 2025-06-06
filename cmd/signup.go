package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/adviserlabs/cli/golang/utils/envutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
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
			reader := bufio.NewReader(os.Stdin)

			// 1. Personal Information
			fmt.Println("1. Personal Information")
			fmt.Print("Enter your name: ")
			name, _ := reader.ReadString('\n')
			userSignupInfo["name"] = strings.TrimSpace(name)

			// Email with validation
			for {
				fmt.Print("Enter your email: ")
				email, _ := reader.ReadString('\n')
				email = strings.TrimSpace(email)

				emailInfo, err := validation.ValidateEmail(email)
				if err != nil {
					fmt.Println(err.Error())
					continue
				}

				userSignupInfo["email"] = emailInfo.Normalized
				break
			}

			// 2. Password
			fmt.Println("\n2. Password")
			fmt.Println("Create a password. Use Uppercase, Lowercase, Numbers, and Special Characters")

			for {
				fmt.Print("New Password: ")
				passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
				if err != nil {
					log.Error(fmt.Sprintf("Error reading password: %v", err))
					return
				}
				fmt.Println() // Add newline after password input

				password := string(passwordBytes)
				if !validation.ValidatePassword(password) {
					continue
				}

				userSignupInfo["password"] = password

				fmt.Print("Type the password again: ")
				confirmPasswordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
				if err != nil {
					log.Error(fmt.Sprintf("Error reading confirmation password: %v", err))
					return
				}
				fmt.Println() // Add newline after password input

				confirmPassword := string(confirmPasswordBytes)
				if userSignupInfo["password"] != confirmPassword {
					fmt.Println("Passwords do not match")
					continue
				}

				userSignupInfo["passwordConfirmation"] = confirmPassword
				break
			}

			// 3. Organization
			fmt.Println("\n3. Organization")
			fmt.Println("Your organization is likely the name of your company or team within the company.")
			fmt.Println("If your company/team is already set up, you should instead ask your Adviser admninistrator for an invite.")
			fmt.Println("Organization name must be 32 or fewer characters, letters, numbers, and a few punctuation marks.")

			orgNameRegex := regexp.MustCompile(`^[a-zA-Z0-9\ \-\,\.\"\'\(\)\!\:]*$`)
			orgNameFail := true

			for orgNameFail {
				fmt.Print("Enter your organization: ")
				org, _ := reader.ReadString('\n')
				org = strings.TrimSpace(org)
				userSignupInfo["organization"] = org

				orgNameFail = false

				if len(userSignupInfo["organization"]) > 32 {
					fmt.Println("32 or fewer characters, please!")
					orgNameFail = true
				}

				if !orgNameRegex.MatchString(userSignupInfo["organization"]) {
					fmt.Println("Letters, Numbers, Dashes, Quotes, Dots, and Commas only, please!")
					orgNameFail = true
				}
			}

			// 4. Finalizing signup
			fmt.Println("\n4. Finalizing your Signup")

			// Prepare request body
			jsonData, err := json.Marshal(userSignupInfo)
			if err != nil {
				log.Error(fmt.Sprintf("Error marshalling signup data: %v", err))
				return
			}

			// Send signup request
			resp, err := http.Post(
				fmt.Sprintf("%s/api/v1/signup/", backendURL),
				"application/json",
				bytes.NewBuffer(jsonData),
			)
			if err != nil {
				log.Error("Failed to signup due to error on signup API call!")
				log.Debug(fmt.Sprintf("Failure was due to %v", err))
				return
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode == http.StatusOK {
				// Cache the user information from signup form
				envutil.UpdateEnvValue("DEFAULT_CUST_NAME", userSignupInfo["name"])
				envutil.UpdateEnvValue("DEFAULT_CUST_EMAIL", userSignupInfo["email"])
				envutil.UpdateEnvValue("DEFAULT_CUST_ORGANIZATION", userSignupInfo["organization"])

				log.Info("Signup Initiated. Check your email to validate it and complete the signup process.")
			} else {
				log.Error("Back-end Signup Initiation Failure. Please contact your Adviser technical support team. Reference your email address.")
				log.Debug(fmt.Sprintf("Failure on %s/api/v1/signup/ %d %s", backendURL, resp.StatusCode, string(body)))
			}
		},
	}

	return signupCmd
}
