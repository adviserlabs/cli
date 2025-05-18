package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/credentials"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
	"github.com/adviserlabs/cli/golang/utils/ziputil"
)

type AWSCredentials struct {
	AwsAccessKeyID     string `json:"aws_access_key_id"`
	AwsSecretAccessKey string `json:"aws_secret_access_key"`
	AwsSessionToken    string `json:"aws_session_token"`
}

type DeleteClusterRequest struct {
	ClusterID      string         `json:"cluster_id"`
	ClusterName    string         `json:"cluster_name"`
	AWSCredentials AWSCredentials `json:"aws_credentials"`
	Cloud          string         `json:"cloud"`
}

func NewClusterCmd() *cobra.Command {
	log := logger.GetLogger()

	clusterCmd := &cobra.Command{
		Use:   "cluster",
		Short: "Commands related to clusters",
		Long:  "Commands for creating, listing, and deleting clusters",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	// Create subcommand - This will use the Adviser CloudProxy (ACP) server at ACP_URL=acp.adviser.sh
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a cluster",
		Long:  "Create a new cluster on the specified Cloud, Region, with optional workdir and setup commands to help configure the cluster",
		Run: func(cmd *cobra.Command, args []string) {
			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}

			// API endpoint to create clusters
			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.adviser.sh"
			}

			// Get values from flags if provided
			cloudRaw, _ := cmd.Flags().GetString("cloud")
			// Normalize cloud immediately
			cloud := cloudutil.NormalizeCloudProvider(cloudRaw)
			region, _ := cmd.Flags().GetString("region")
			instanceType, _ := cmd.Flags().GetString("instance-type")
			workDir, _ := cmd.Flags().GetString("workdir")
			setup, _ := cmd.Flags().GetString("setup")

			// Only prompt for values that weren't provided as flags
			fields := []utils.Field{}

			// First, collect the cloud provider if it wasn't provided as a flag
			cloudValue := cloud
			if cloudValue == "" {
				// If cloud wasn't provided as a flag, collect it interactively first
				cloudFields := []utils.Field{
					{
						Key:    "cloud",
						Prompt: "Enter the cloud provider:",
						Validator: func(input string) bool {
							normalized := cloudutil.NormalizeCloudProvider(input)
							return normalized == "aws" || normalized == "azure" || normalized == "gcp"
						},
						Default:     "aws",
						ErrorPrompt: "Please choose between aws, azure, and gcp.",
					},
				}

				cloudInfo := utils.CollectInputFields(cloudFields)
				cloudValue = cloudutil.NormalizeCloudProvider(cloudInfo["cloud"])
			}

			// Now prompt for region with appropriate default based on selected cloud provider
			if region == "" {
				fields = append(fields, utils.Field{
					Key:     "region",
					Prompt:  fmt.Sprintf("Enter the region for %s:", cloudValue),
					Default: regionutil.GetDefaultRegion(cloudValue),
				})
			}

			if instanceType == "" {
				// Use the cloud value we already collected

				// Get all instance types for the selected cloud
				instancesForCloud := cloudtypes.GetInstanceTypesForCloud(cloudValue)

				// Get default instance type for the cloud
				defaultInstanceType := cloudtypes.GetDefaultInstanceType(cloudValue)

				// Create a formatted list of available instance types
				var instanceTypesList string
				for _, instance := range instancesForCloud {
					defaultMark := ""
					if instance.Default {
						defaultMark = " (recommended)"
					}
					instanceTypesList += fmt.Sprintf("\n - %s: %s%s",
						instance.Name, instance.Description, defaultMark)
				}

				// Create the input field with cloud-specific instance types
				fields = append(fields, utils.Field{
					Key:    "instanceType",
					Prompt: fmt.Sprintf("Enter the instance type. Here are some suggestions for %s:%s\n", cloudValue, instanceTypesList),
					Validator: func(input string) bool {
						input = strings.ToLower(input)

						// Prevent tiny instances in all clouds
						// "tiny" means less than 2GB RAM or less than 1 VCPU in this case
						if cloudValue == "aws" && (strings.Contains(input, ".nano") || strings.Contains(input, ".micro")) {
							return false
						}
						// For Azure, instance types with _A0_, _A1_, _B0_ or _B1_ are too small
						if cloudValue == "azure" && (strings.Contains(input, "_A0_") || strings.Contains(input, "_A1_") || strings.Contains(input, "_B0_") || strings.Contains(input, "_B1_")) {
							return false
						}
						// For GCP, instance types with e2-micro, e2-small, or f1-micro are too small
						if cloudValue == "gcp" && (strings.Contains(input, "e2-micro") || strings.Contains(input, "e2-small") || strings.Contains(input, "f1-micro")) {
							return false
						}

						// For a more complete validation, we could check if the instance type exists
						// in the list, but that would require accessing instancesForCloud from inside
						// this closure, which might be difficult
						return true
					},
					Default:     defaultInstanceType,
					ErrorPrompt: "Invalid instance type. Small instances (AWS: nano/micro, Azure: A0/A1/B0/B1, GCP: e2-micro/e2-small/f1-micro) have insufficient resources to function properly.",
				})
			}

			if workDir == "" {
				fields = append(fields, utils.Field{
					Key:     "workDir",
					Prompt:  "Enter the working directory of your project: ",
					Default: ".",
				})
			}

			if setup == "" {
				// Check if working directory contains requirements.txt and run command contains python
				workDirValue := workDir
				if workDirValue == "" {
					workDirValue = "." // Default if not provided
				}

				defaultSetup := "echo 'NoSetupAtClusterCreate'"

				// Check for Python
				_, reqTxtErr := os.Stat(filepath.Join(workDirValue, "requirements.txt"))
				// Check for Rust
				_, cargoTomlErr := os.Stat(filepath.Join(workDirValue, "Cargo.toml"))
				// Check for Ruby
				_, gemfileErr := os.Stat(filepath.Join(workDirValue, "Gemfile"))
				// Check for Golang
				_, goModErr := os.Stat(filepath.Join(workDirValue, "go.mod"))

				if reqTxtErr == nil {
					defaultSetup = "pip install -r requirements.txt"
				} else if cargoTomlErr == nil {
					defaultSetup = "cargo build"
				} else if gemfileErr == nil {
					defaultSetup = "bundle install"
				} else if goModErr == nil {
					defaultSetup = "go mod download"
				}

				fields = append(fields, utils.Field{
					Key:     "setup",
					Prompt:  "Setup command for new cluster: ",
					Default: defaultSetup,
				})
			}

			// Collect any missing values interactively
			clusterCreateInfo := make(map[string]string)
			if len(fields) > 0 {
				clusterCreateInfo = utils.CollectInputFields(fields)
			}

			// Set values from flags that were provided
			if cloud != "" {
				clusterCreateInfo["cloud"] = cloud
			}
			if region != "" {
				clusterCreateInfo["region"] = region
			}
			// No else needed - region was already collected with the appropriate default
			if instanceType != "" {
				clusterCreateInfo["instanceType"] = instanceType
			}
			if workDir != "" {
				clusterCreateInfo["workDir"] = workDir
			}
			if setup != "" {
				clusterCreateInfo["setup"] = setup
			}

			// we cannot support tiniest of instances
			instanceType = clusterCreateInfo["instanceType"]
			cloud = clusterCreateInfo["cloud"]

			// Check for tiny instances across all cloud providers
			isTinyInstance := false

			// AWS tiny instances
			if cloud == "aws" && (strings.Contains(instanceType, ".nano") || strings.Contains(instanceType, ".micro")) {
				isTinyInstance = true
			}

			// Azure tiny instances
			if cloud == "azure" && (strings.Contains(instanceType, "_A0_") || strings.Contains(instanceType, "_A1_") ||
				strings.Contains(instanceType, "_B0_") || strings.Contains(instanceType, "_B1_")) {
				isTinyInstance = true
			}

			// GCP tiny instances
			if cloud == "gcp" && (strings.Contains(instanceType, "e2-micro") || strings.Contains(instanceType, "e2-small") ||
				strings.Contains(instanceType, "f1-micro")) {
				isTinyInstance = true
			}

			if isTinyInstance {
				log.Error(fmt.Sprintf("Small instances have insufficient resources to function properly. You specified instance type of %v for %v.", instanceType, cloud))
				return
			}

			// clusterCreateInfo["workDir"] may need ~ interpolation
			workDir = clusterCreateInfo["workDir"]
			if workDir != "" && workDir[0] == '~' {
				// Get the home directory
				home, err := os.UserHomeDir()
				if err != nil {
					log.Error(fmt.Sprintf("Error getting homedir from os to fix ~ in %v", workDir))
					return
				}
				// Replace ~ with home directory
				workDir = filepath.Join(home, workDir[1:])

				// Convert workDir to absolute path
				absWorkDirPath, err := filepath.Abs(workDir)
				if err != nil {
					log.Error(fmt.Sprintf("Error getting absolute path from %v", workDir))
					return
				}
				workDir = absWorkDirPath

				clusterCreateInfo["workDir"] = workDir
			}

			// Create cluster using ACP
			var acpRequestBody bytes.Buffer
			writer := multipart.NewWriter(&acpRequestBody)
			// Add form fields
			acpRequestFields := map[string]string{
				"cloud":         clusterCreateInfo["cloud"],
				"region":        clusterCreateInfo["region"],
				"instance_type": clusterCreateInfo["instanceType"],
				"work_dir":      clusterCreateInfo["workDir"],
				"setup":         clusterCreateInfo["setup"],
			}
			for key, value := range acpRequestFields {
				if err := writer.WriteField(key, value); err != nil {
					log.Error(fmt.Sprintf("Error writing field %s: %v", key, err))
					return
				}
			}

			// Create zip file in CWD for upload to ACP
			zipPath := "Adviser-Cloudproxy-User-Workdir.zip"
			workDir = clusterCreateInfo["workDir"]
			if err := ziputil.CreateZipFile(zipPath, workDir); err != nil {
				log.Error(fmt.Sprintf("Failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err))
				os.Remove(zipPath)
				return
			}

			// Add zip file
			zipFile, err := os.Open(zipPath)
			if err != nil {
				log.Error(fmt.Sprintf("Error opening zip file: %v", err))
				os.Remove(zipPath)
				return
			}
			defer zipFile.Close()
			part, err := writer.CreateFormFile("zip_file", zipPath)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating form file: %v", err))
				os.Remove(zipPath)
				return
			}
			_, err = io.Copy(part, zipFile)
			if err != nil {
				log.Error(fmt.Sprintf("Error copying zip file: %v", err))
				os.Remove(zipPath)
				return
			}
			writer.Close()

			// Create request
			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/cluster/create/", acpURL), &acpRequestBody)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				os.Remove(zipPath)
				return
			}
			req.Header.Set("Content-Type", writer.FormDataContentType())
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error sending request: %v", err))
				os.Remove(zipPath)
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("Non-OK response: %s\n%s\n", resp.Status, string(body))
				os.Remove(zipPath)
				return
			}

			// Delete the created zip file
			os.Remove(zipPath)

			// Stream response line by line
			log.Info("Streaming response:")
			reader := bufio.NewReader(resp.Body)
			for {
				line, err := reader.ReadString('\n')
				if err != nil {
					if err == io.EOF {
						break
					}
					log.Error("Cluster Creation Failed! Contact Adviser Support.")
					log.Error(fmt.Sprintf("Failure Detail: %v\n", err))
					break
				}

				fmt.Print(line)
			}
		},
	}

	// Delete subcommand - This will use the Adviser CloudProxy (ACP) server at ACP_URL=acp.adviser.sh
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a cluster",
		Long:  "Delete a cluster by ID",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster delete command")

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}

			// API endpoint to delete clusters
			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.adviser.sh"
			}

			// Get cluster ID from --id flag
			clusterID, err := cmd.Flags().GetString("id")
			if err != nil {
				log.Error(fmt.Sprintf("Error getting cluster ID: %v", err))
				return
			}

			if clusterID != "" {
				// Strip non-numeric characters from before the end of the string
				clusterID = regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(clusterID)[0]

				// Check if the resulting string is numeric
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(clusterID) {
					log.Error(fmt.Sprintf("Invalid cluster ID: %s", clusterID))
					return
				}

				log.Debug(fmt.Sprintf("Using ClusterID=%s", clusterID))
			}

			// Delete cluster using ACP
			req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/api/v1/cluster/delete/%s/", acpURL, clusterID), nil)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			req.Header.Set("Content-Type", "application/json")
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error getting Access Token. You probably need to login again. Detail: %v", err))
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to delete cluster: status=%d, response=%s",
					resp.StatusCode, string(body)))
				if resp.StatusCode == 403 {
					log.Error("You probably need to login again.")
				}
				return
			}
			log.Info("Cluster deleted successfully")

		},
	}

	// List subcommand - This will use the Adviser Legacy Backend server
	// Use API_SERVER=api.adviser.sh
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List clusters",
		Long:  "List all clusters, optionally including deleted/used ones, with filtering options",
		Run: func(cmd *cobra.Command, args []string) {
			"""
			TODO: implement the capability to output JSON by way of commandline flag.

			Also be sure this can be called from other parts of the CLI. For example, the
			cmd/run.go needs to call this routine to get a list of clusters on which it may
			schedule jobs.
			"""

			// Validate user credentials
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to list clusters: " + errMsg)
				return
			}

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}

			// API endpoint to list clusters
			backendURL := os.Getenv("BACKEND_URL")
			if backendURL == "" {
				backendURL = "https://api.adviser.sh"
			}
			listClustersURL := fmt.Sprintf("%s/api/v1/users/clusters/", backendURL)

			// Fetch the clusters from backend
			client := &http.Client{}
			req, err := http.NewRequest("GET", listClustersURL, nil)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))

			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error fetching clusters: %v", err))
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to retrieve clusters: status=%d, response=%s",
					resp.StatusCode, string(body)))
				return
			}

			// Parse the response
			var clusters []map[string]interface{}
			if err := json.NewDecoder(resp.Body).Decode(&clusters); err != nil {
				log.Error(fmt.Sprintf("Error parsing response: %v", err))
				return
			}

			// Check if there are clusters
			if len(clusters) == 0 {
				log.Info("No clusters found.")
				return
			}

			// Get the flags
			instanceType, _ := cmd.Flags().GetString("instance-type")
			instanceCount, _ := cmd.Flags().GetInt("instance-count")
			region, _ := cmd.Flags().GetString("region")
			cloudRaw, _ := cmd.Flags().GetString("cloud")

			// Only normalize cloud provider if explicitly provided
			var cloudProvider string
			if cloudRaw != "" {
				cloudProvider = cloudutil.NormalizeCloudProvider(cloudRaw)
			}

			statusFilter, _ := cmd.Flags().GetString("status")

			// Parse status filter into a slice if provided
			var statusFilters []string
			var showingDefaultFilter bool
			if statusFilter != "" {
				// Check for special "all" value
				if strings.ToLower(statusFilter) == "all" || strings.ToLower(statusFilter) == "any" {
					// Don't set any status filters to show all statuses
					statusFilters = []string{}
				} else {
					statusFilters = strings.Split(statusFilter, ",")
					// Trim spaces from each status
					for i := range statusFilters {
						statusFilters[i] = strings.TrimSpace(statusFilters[i])
					}
				}
			} else {
				// Default to showing only READY clusters
				statusFilters = []string{"ready"}
				showingDefaultFilter = true
			}

			// Create a table for output
			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"ID", "CLUSTER NAME", "STATUS", "CLOUD", "INSTANCE_TYPE", "REGION", "INSTANCE_COUNT"})
			table.SetBorder(false)

			// Populate the table with filtered results
			hasRows := false
			for _, cluster := range clusters {
				// Filter by status if specified
				if len(statusFilters) > 0 {
					status, exists := cluster["status"]
					if !exists {
						log.Info("Field 'status' not returned by server for some clusters")
						continue
					}

					statusString := strings.ToLower(fmt.Sprintf("%v", status))
					statusMatch := false
					for _, filter := range statusFilters {
						if strings.Contains(statusString, strings.ToLower(filter)) {
							statusMatch = true
							break
						}
					}

					if !statusMatch {
						continue
					}
				}

				// Apply filters
				if instanceType != "" {
					instanceTypeVal, exists := cluster["instance_type"]
					if !exists {
						log.Info("Field 'instance_type' not returned by server for some clusters")
						continue
					}
					if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", instanceTypeVal)), strings.ToLower(instanceType)) {
						continue
					}
				}

				if instanceCount > 0 {
					instanceCountVal, exists := cluster["instance_count"]
					if !exists {
						log.Info("Field 'instance_count' not returned by server for some clusters")
						continue
					}

					// Try to convert to int for comparison
					var count int
					switch v := instanceCountVal.(type) {
					case float64:
						count = int(v)
					case int:
						count = v
					case string:
						parsedCount, err := fmt.Sscanf(v, "%d", &count)
						if err != nil || parsedCount != 1 {
							log.Info(fmt.Sprintf("Could not parse instance_count value '%v' as integer", v))
							continue
						}
					default:
						log.Info(fmt.Sprintf("Unexpected type for instance_count: %T", instanceCountVal))
						continue
					}

					if count < instanceCount {
						continue
					}
				}

				if region != "" {
					regionVal, exists := cluster["region"]
					if !exists {
						log.Info("Field 'region' not returned by server for some clusters")
						continue
					}
					if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", regionVal)), strings.ToLower(region)) {
						continue
					}
				}

				if cloudProvider != "" {
					cloudVal, exists := cluster["cloud"]
					if !exists {
						log.Info("Field 'cloud' not returned by server for some clusters")
						continue
					}
					if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", cloudVal)), strings.ToLower(cloudProvider)) {
						continue
					}
				}

				// Get values with safe fallbacks for table display
				regionVal := "N/A"
				if val, exists := cluster["region"]; exists {
					regionVal = fmt.Sprintf("%v", val)
				}

				instanceCountVal := "N/A"
				if val, exists := cluster["instance_count"]; exists {
					instanceCountVal = fmt.Sprintf("%v", val)
				}

				table.Append([]string{
					fmt.Sprintf("%v", cluster["id"]),
					fmt.Sprintf("%v", cluster["name"]),
					fmt.Sprintf("%v", cluster["status"]),
					fmt.Sprintf("%v", cluster["cloud"]),
					fmt.Sprintf("%v", cluster["instance_type"]),
					regionVal,
					instanceCountVal,
				})
				hasRows = true
			}

			// Display the table if there are rows
			if !hasRows {
				log.Info("No clusters matched your filter criteria. Try modifying your filters.")
			} else {
				table.Render()

				// Show info message about default filtering if applicable
				if showingDefaultFilter {
					log.Info("No cluster statuses specified: only READY clusters shown. Pass --status=all to see any/all statuses.")
				}
			}
		},
	}

	// Add flags
	listCmd.Flags().String("status", "", "Filter clusters by status (comma-separated list for multiple statuses, eg 'ready,down', or 'all' to show all statuses)")
	listCmd.Flags().String("instance-type", "", "Filter clusters by instance type (substring match)")
	listCmd.Flags().Int("instance-count", 0, "Filter clusters by minimum instance count")
	listCmd.Flags().String("region", "", "Filter clusters by region (substring match)")
	listCmd.Flags().String("cloud", "", "Filter clusters by cloud provider (substring match)")

	// Add flags for delete command
	deleteCmd.Flags().String("id", "", "Cluster ID to delete")
	_ = deleteCmd.MarkFlagRequired("id")

	// Add flags for create command
	createCmd.Flags().String("cloud", "", "Cloud provider (aws, azure, gcp)")
	createCmd.Flags().String("region", "", "Region for the cluster")
	createCmd.Flags().String("instance-type", "", "Instance type for the cluster")
	createCmd.Flags().String("workdir", "", "Working directory to upload to the cluster")
	createCmd.Flags().String("setup", "", "Setup command to run in the cluster")

	// Add all subcommands to the cluster command
	clusterCmd.AddCommand(createCmd)
	clusterCmd.AddCommand(listCmd)
	clusterCmd.AddCommand(deleteCmd)

	return clusterCmd
}
