package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/envutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
)

// Version information set by linker flags during build
var (
	BuildTime string // Format: YYYY-MM-DD-HH:mm:ss
	GitCommit string // Git commit hash
)

// UserProfile represents the user profile information returned from the API
type UserProfile struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Organization struct {
		Name string `json:"name"`
	} `json:"organization"`
}

// removeOrgPrefix removes three-letter prefix and dash from organization names
// e.g., "ABC-Company Name" becomes "Company Name"
func removeOrgPrefix(orgName string) string {
	// Check if the organization name matches the pattern: 3 letters + dash + rest
	if len(orgName) > 4 && strings.Contains(orgName, "-") {
		parts := strings.SplitN(orgName, "-", 2)
		if len(parts) == 2 && len(parts[0]) == 3 {
			// Check if first part is exactly 3 letters
			firstPart := strings.ToUpper(parts[0])
			if len(firstPart) == 3 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return orgName
}

// GetPlatformInfo returns the platform (OS and architecture) the binary is running on, version, and other useful info
func GetPlatformInfo() (os string, arch string) {
	return runtime.GOOS, runtime.GOARCH
}

// NewInfoCliCmd creates a subcommand for the cli command
func NewCliInfoCmd() *cobra.Command {
	log := logger.GetLogger()

	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Adviser compiled for/running on.",
		Long:  "Info including platform (eg Mac/ARM64, Windows/AMD64) the binary was compiled for and is running on, version, and other info we deem useful.",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cli info command")

			log.Debug("Collecting Session/User Info from API Server")
			// Load environment variables
			_ = godotenv.Load()
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			// Get user profile information
			var userProfile UserProfile
			var userName, userEmail, orgName string
			var apiCallSuccessful bool

			// Default values in case API call fails
			userName = "Unknown (Not Logged In)"
			userEmail = "Unknown (Not Logged In)"
			orgName = "Unknown (Not Logged In)"

			// Load credentials for authentication
			credentials, err := credentials.LoadCredentials()
			if err == nil && len(credentials) > 0 {
				if accessToken, exists := credentials["accessToken"]; exists {
					// Create context with timeout for the API call
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()

					// Create a new request with context
					req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/api/v1/user/profile/", backendURL), nil)
					if err == nil {
						req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

						// Make the API call
						client := &http.Client{}
						resp, err := client.Do(req)
						if err == nil && resp != nil {
							defer resp.Body.Close()

							if resp.StatusCode == http.StatusOK {
								body, err := io.ReadAll(resp.Body)
								if err == nil {
									if err := json.Unmarshal(body, &userProfile); err == nil {
										// Successfully got user profile data
										userName = userProfile.Name
										userEmail = userProfile.Email
										orgName = removeOrgPrefix(userProfile.Organization.Name)
										apiCallSuccessful = true
									}
								}
							}
						}
					}
				}
			}

			// If API call failed, try to use cached values but retain "not logged in" verbiage
			if !apiCallSuccessful {
				cachedName := envutil.GetEnvValue("DEFAULT_CUST_NAME")
				cachedEmail := envutil.GetEnvValue("DEFAULT_CUST_EMAIL")
				cachedOrg := envutil.GetEnvValue("DEFAULT_CUST_ORGANIZATION")

				if cachedName != "" {
					userName = fmt.Sprintf("%s (Not Logged In)", cachedName)
				}
				if cachedEmail != "" {
					userEmail = fmt.Sprintf("%s (Not Logged In)", cachedEmail)
				}
				if cachedOrg != "" {
					orgName = fmt.Sprintf("%s (Not Logged In)", removeOrgPrefix(cachedOrg))
				}
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"Info Type", "Info Value"})
			table.SetBorder(false)
			table.SetCenterSeparator("---")
			table.SetColumnSeparator(" | ")
			table.SetHeaderLine(true)
			table.SetRowLine(false)
			table.SetAutoWrapText(false)
			table.SetColWidth(80)

			// Get the platform (OS/Arch)
			compiledOS, compiledArch := GetPlatformInfo()

			// Add user profile information to the table
			table.Append([]string{"Your Name", fmt.Sprintf("%v", userName)})
			table.Append([]string{"Your Email", fmt.Sprintf("%v", userEmail)})
			table.Append([]string{"Your Organization", fmt.Sprintf("%v", orgName)})

			table.Append([]string{
				"Operating System",
				fmt.Sprintf("%v", compiledOS),
			})
			table.Append([]string{
				"Architecture",
				fmt.Sprintf("%v", compiledArch),
			})
			// Format BuildTime for display
			var displayBuildTime string
			if BuildTime != "" {
				var parsedTime time.Time
				var err error

				// Try RFC3339 format first (preferred format: YYYY-MM-DDThh:mm:ssZ)
				if parsedTime, err = time.Parse(time.RFC3339, BuildTime); err != nil {
					// Fallback: try current build format (YYYY-MM-DD+hh:mm)
					if parsedTime, err = time.Parse("2006-01-02+15:04", BuildTime); err != nil {
						// Fallback: try old format (YYYY-MM-DD-hh:mm:ss)
						if parsedTime, err = time.Parse("2006-01-02-15:04:05", BuildTime); err != nil {
							displayBuildTime = BuildTime // fallback to raw value if parsing fails
						} else {
							displayBuildTime = parsedTime.Format("2006-01-02 at 15:04")
						}
					} else {
						displayBuildTime = parsedTime.Format("2006-01-02 at 15:04")
					}
				} else {
					displayBuildTime = parsedTime.Format("2006-01-02 at 15:04")
				}
			} else {
				displayBuildTime = "Unknown"
			}

			table.Append([]string{
				"Build Date",
				displayBuildTime,
			})
			table.Append([]string{
				"Build Version",
				fmt.Sprintf("v.%s", GitCommit),
			})

			table.Render()
		},
	}

	return infoCmd
}
