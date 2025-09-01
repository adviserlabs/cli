package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/envutil"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/validation"
)

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Error        string `json:"error,omitempty"`
	Message      string `json:"message,omitempty"`
}

type VersionCheckRequest struct {
	BuildDate string `json:"build_date"`
}

type VersionCheckResponse struct {
	Status string `json:"status"`
}

// checkClientVersion checks if the CLI version is up to date
func checkClientVersion(backendURL, accessToken string, log logger.Logger) {
	// Convert BuildTime to ISO timestamp format
	var buildDate string
	if BuildTime != "" {
		var parsedTime time.Time
		var err error

		// Try RFC3339 format first (preferred format: YYYY-MM-DDThh:mm:ssZ)
		if parsedTime, err = time.Parse(time.RFC3339, BuildTime); err != nil {
			// Fallback: try current build format (YYYY-MM-DD+hh:mm)
			if parsedTime, err = time.Parse("2006-01-02+15:04", BuildTime); err != nil {
				// Fallback: try old format (YYYY-MM-DD-hh:mm:ss)
				if parsedTime, err = time.Parse("2006-01-02-15:04:05", BuildTime); err != nil {
					log.Debug(fmt.Sprintf("Failed to parse BuildTime '%s' with any known format: %v", BuildTime, err))
					return
				}
			}
		}

		buildDate = parsedTime.Format(time.RFC3339)
	} else {
		log.Debug("BuildTime is empty, skipping version check")
		return
	}

	// Make API call with build_date as query parameter
	client := &http.Client{}
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/cli-check/?build_date=%s", backendURL, buildDate), nil)
	if err != nil {
		log.Debug(fmt.Sprintf("Failed to create version check request: %v", err))
		return
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	requestid.AddToRequest(req)

	resp, err := client.Do(req)
	if err != nil {
		log.Debug(fmt.Sprintf("Failed to perform version check: %v", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Read response body for debugging
		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			log.Debug(fmt.Sprintf("Version check API returned status %d (failed to read response body: %v)", resp.StatusCode, readErr))
		} else {
			log.Debug(fmt.Sprintf("Version check API returned status %d, response: %s", resp.StatusCode, string(body)))
		}
		return
	}

	// Parse response
	var versionResp VersionCheckResponse
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Debug(fmt.Sprintf("Failed to read version check response: %v", err))
		return
	}

	log.Debug(fmt.Sprintf("Version check response: %s", string(body)))

	if err := json.Unmarshal(body, &versionResp); err != nil {
		log.Debug(fmt.Sprintf("Failed to parse version check response: %v", err))
		return
	}

	// Check result
	if versionResp.Status == "outOfDate" {
		log.Warning(requestid.FormatWarning("Your CLI client is out of date. Please run 'adviser cli update' to get the latest version."))
	}
}

func NewLoginCmd() *cobra.Command {
	log := logger.GetLogger()

	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to Adviser",
		Long:  "Log in to the Adviser platform with your credentials",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running login command")

			// Load environment variables
			_ = godotenv.Load()
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			// Get email with validation
			userLoginInfo := make(map[string]string)

			// Check for cached email
			cachedEmail := envutil.GetEnvValue("DEFAULT_CUST_EMAIL")

			// Create field for email input
			emailField := utils.Field{
				Key:    "email",
				Prompt: "Enter your email",
				Validator: func(email string) bool {
					// If email is blank and we have a cached email, allow it
					if email == "" && cachedEmail != "" {
						return true
					}
					_, err := validation.ValidateEmail(email)
					return err == nil
				},
				ErrorPrompt: "Please enter a valid email address",
			}

			if cachedEmail != "" {
				emailField.Prompt = fmt.Sprintf("Enter your email (leave blank for %s)", cachedEmail)
				emailField.Default = cachedEmail
			}

			emailResult := utils.CollectInputFields([]utils.Field{emailField})
			email := emailResult["email"]

			// If email is blank and we have a cached email, use the cached one
			if email == "" && cachedEmail != "" {
				email = cachedEmail
				fmt.Printf("Using cached email: %s\n", email)
			}

			// Validate and normalize the email
			emailInfo, err := validation.ValidateEmail(email)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Email validation failed: %v", err)))
				return
			}

			userLoginInfo["email"] = emailInfo.Normalized

			// Get password (hidden input)
			fmt.Print("Enter your password: ")
			passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error reading password: %v", err)))
				return
			}
			fmt.Println() // Add newline after password input

			userLoginInfo["password"] = string(passwordBytes)

			// Prepare request body
			jsonData, err := json.Marshal(userLoginInfo)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error marshalling login data: %v", err)))
				return
			}

			// Send login request
			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/login/", backendURL), bytes.NewBuffer(jsonData))
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating login request: %v", err)))
				return
			}
			req.Header.Set("Content-Type", "application/json")
			requestid.AddToRequest(req)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError("Failed to Login due to error on login API call!"))
				log.Debug(fmt.Sprintf("Failure was due to %v", err))
				return
			}
			defer resp.Body.Close()

			// Handle response
			if resp.StatusCode == http.StatusOK {
				// Parse response
				var loginResp LoginResponse
				body, err := io.ReadAll(resp.Body)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error reading response: %v", err)))
					return
				}

				log.Debug(fmt.Sprintf("Login API response body: %s", string(body)))

				if err := json.Unmarshal(body, &loginResp); err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error parsing response: %v", err)))
					return
				}

				log.Debug(fmt.Sprintf("Login API response: AccessToken length=%d, RefreshToken length=%d", len(loginResp.AccessToken), len(loginResp.RefreshToken)))

				// Check if the response contains an error
				if loginResp.Error != "" {
					log.Error(requestid.FormatError("Failed to login. Invalid Credentials caused an error response. Check email and password, contact your admin, or support."))
					log.Info("If you've forgotten your password, run 'adviser cli forgot'")
					log.Debug(fmt.Sprintf("Login API returned error: %s", loginResp.Error))
					return
				}

				// Check if we received valid tokens
				if loginResp.AccessToken == "" || loginResp.RefreshToken == "" {
					log.Error(requestid.FormatError("Failed to login. Invalid Credentials returned empty access tokens. Check email and password, contact your admin, or support."))
					log.Info("If you've forgotten your password, run 'adviser cli forgot'")
					log.Debug("Login API returned empty tokens, indicating invalid credentials")
					return
				}

				// Load existing credentials before saving new ones (for token revocation later)
				var existingRefreshToken string
				existingCreds, err := credentials.LoadCredentials()
				if err == nil && existingCreds != nil {
					if refreshToken, exists := existingCreds["refreshToken"]; exists {
						existingRefreshToken = refreshToken
					}
				}

				// Save new tokens, once for AccessToken once for RefreshToken
				if err := credentials.SaveCredentials(loginResp.AccessToken, "accessToken"); err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error saving access token: %v", err)))
					return
				}
				if err := credentials.SaveCredentials(loginResp.RefreshToken, "refreshToken"); err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error saving refresh token: %v", err)))
					return
				}

				// Validate credentials
				valid, errMsg := credentials.ValidateCredentials()
				if !valid {
					log.Error(requestid.FormatError("Login succeeded, but credential validation failed. Contact your admin or support for help."))
					log.Debug(fmt.Sprintf("Validation error: %s", errMsg))
					return
				}

				// Now that login is successful, revoke previous refresh token if it exists
				// (We do this after validation to avoid revoking old tokens when login fails)
				if existingRefreshToken != "" && existingRefreshToken != loginResp.RefreshToken {
					revokeData := map[string]string{"refreshToken": existingRefreshToken}
					revokeJSON, _ := json.Marshal(revokeData)

					revokeReq, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/revoke-refresh-token/", backendURL), bytes.NewBuffer(revokeJSON))
					if err != nil {
						log.Debug("Error creating revoke request (non-critical)")
					} else {
						revokeReq.Header.Set("Content-Type", "application/json")
						requestid.AddToRequest(revokeReq)
						response, err := client.Do(revokeReq)

						if err != nil {
							log.Debug("Error revoking old refresh token (non-critical)")
						} else if response != nil {
							log.Debug("Revocation of old token was successful.")
						}
					}
				}

				// Update DB with AWS account info
				log.Debug("Updating DB with AWS account info")
				client := &http.Client{}
				req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/clusters/", backendURL), nil)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error creating request: %v", err)))
					return
				}

				req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", loginResp.AccessToken))
				requestid.AddToRequest(req)

				_, err = client.Do(req)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error updating DB with AWS account info: %v", err)))
					return
				}

				// Check CLI version
				checkClientVersion(backendURL, loginResp.AccessToken, log)

				// Fetch and cache user profile information
				profileReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/user/profile/", backendURL), nil)
				if err == nil {
					profileReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", loginResp.AccessToken))
					requestid.AddToRequest(profileReq)
					profileResp, err := client.Do(profileReq)
					if err == nil && profileResp != nil {
						defer profileResp.Body.Close()
						if profileResp.StatusCode == http.StatusOK {
							profileBody, err := io.ReadAll(profileResp.Body)
							if err == nil {
								var userProfile UserProfile
								if err := json.Unmarshal(profileBody, &userProfile); err == nil {
									// Cache user information in .env file
									envutil.UpdateEnvValue("DEFAULT_CUST_NAME", userProfile.Name)
									envutil.UpdateEnvValue("DEFAULT_CUST_EMAIL", userProfile.Email)
									envutil.UpdateEnvValue("DEFAULT_CUST_ORGANIZATION", userProfile.Organization.Name)
								}
							}
						}
					}
				}

				log.Info("Successfully logged in.")
			} else if resp.StatusCode == http.StatusNotFound {
				log.Debug(fmt.Sprintf("Tried login with %v", userLoginInfo))
				log.Error(requestid.FormatError("Invalid email or password. Check email and password. Probably you need to sign up first."))
				log.Info("If you've forgotten your password, run 'adviser cli forgot'")
			} else if resp.StatusCode == http.StatusUnauthorized {
				log.Error(requestid.FormatError("Invalid email or password. Potentially a typo. Contact your admin or support if you're certain it's correct."))
				log.Info("If you've forgotten your password, run 'adviser cli forgot'")
			} else if resp.StatusCode == http.StatusForbidden {
				log.Error(requestid.FormatError("Disallowed email or password. Contact your admin or support if you're certain they're correct."))
				log.Info("If you've forgotten your password, run 'adviser cli forgot'")
			} else if resp.StatusCode == http.StatusInternalServerError {
				log.Error(requestid.FormatError("System overload. Please try again shortly or contact support."))
			} else {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to login. Cause=%d. Please try again shortly or contact support.", resp.StatusCode)))
				log.Info("If you've forgotten your password, run 'adviser cli forgot'")
			}
		},
	}

	return loginCmd
}
