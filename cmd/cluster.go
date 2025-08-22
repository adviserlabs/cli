package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/htmlutil"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/richstreamer"
	"github.com/adviserlabs/cli/golang/utils/storageutil"
	"github.com/adviserlabs/cli/golang/utils/timeutil"
	"github.com/adviserlabs/cli/golang/utils/validation"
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

// ClusterFilter contains parameters for filtering the list of clusters
type ClusterFilter struct {
	StatusFilters      []string
	InstanceType       string
	InstanceCount      int
	Region             string
	CloudProvider      string
	OutputFormat       string
	ShowingAllStatuses bool // True when --status=all is explicitly specified
	OrganizationWide   bool // True when --org flag is used
}

// ListClusters retrieves and optionally filters clusters for the current user.
// It can be called from other parts of the codebase.
func ListClusters(filter ClusterFilter) ([]map[string]interface{}, error) {
	log := logger.GetLogger()

	// Validate user credentials
	isValid, errMsg := credentials.ValidateCredentials()
	if !isValid {
		return nil, fmt.Errorf("please log in to list clusters: %s", errMsg)
	}

	// Load credentials
	creds, err := credentials.LoadCredentials()
	if err != nil {
		return nil, fmt.Errorf("failed to load credentials: %v", err)
	}

	// API endpoint to list clusters
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Helper function to fetch clusters from a specific endpoint
	fetchClustersFromEndpoint := func(endpoint string) ([]map[string]interface{}, error) {
		client := &http.Client{}
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating request: %v", err)
		}
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
		requestid.AddToRequest(req)

		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("error fetching clusters: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				log.Info("You probably need to login again or sign up first.")
				log.Debug(fmt.Sprintf("4xx error: status=%d, response=%s", resp.StatusCode, string(body)))
			} else if resp.StatusCode >= 500 {
				log.Error(requestid.FormatError("An uncertain error occurred on the server, contact support@adviser.sh."))
				log.Debug(fmt.Sprintf("5xx error: status=%d, response=%s", resp.StatusCode, string(body)))
			} else {
				fmt.Printf("Non-OK response: %s\n%s\n", resp.Status, htmlutil.FormatResponseBody(body))
			}
			return nil, fmt.Errorf("Failed to retrieve clusters: status=%d, response=%s", resp.StatusCode, string(body))
		}

		// Parse the response
		var clusters []map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&clusters); err != nil {
			return nil, fmt.Errorf("error parsing response: %v", err)
		}
		return clusters, nil
	}

	var clusters []map[string]interface{}

	if filter.OrganizationWide {
		// Fetch both user clusters and org clusters, then combine them
		userClustersURL := fmt.Sprintf("%s/api/v1/users/clusters/", backendURL)
		orgClustersURL := fmt.Sprintf("%s/api/v1/clusters/org?include_deleted=true", backendURL)

		// Fetch user clusters
		userClusters, err := fetchClustersFromEndpoint(userClustersURL)
		if err != nil {
			return nil, fmt.Errorf("error fetching user clusters: %v", err)
		}

		// Fetch org clusters
		orgClusters, err := fetchClustersFromEndpoint(orgClustersURL)
		if err != nil {
			return nil, fmt.Errorf("error fetching org clusters: %v", err)
		}

		// Combine both sets
		clusters = append(userClusters, orgClusters...)
	} else {
		// Just fetch user clusters
		userClustersURL := fmt.Sprintf("%s/api/v1/users/clusters/", backendURL)
		var err error
		clusters, err = fetchClustersFromEndpoint(userClustersURL)
		if err != nil {
			return nil, err
		}
	}

	// Check if there are clusters
	if len(clusters) == 0 {
		return []map[string]interface{}{}, nil
	}

	// Filter the clusters
	filteredClusters := make([]map[string]interface{}, 0)
	for _, cluster := range clusters {
		// Filter by status
		status, exists := cluster["status"]
		if !exists {
			log.Debug("Field 'status' not returned by server for some clusters")
			continue
		}

		statusString := strings.ToLower(fmt.Sprintf("%v", status))

		if len(filter.StatusFilters) > 0 {
			// Explicit status filters provided - include only matching statuses
			statusMatch := false
			for _, statusFilter := range filter.StatusFilters {
				if strings.Contains(statusString, strings.ToLower(statusFilter)) {
					statusMatch = true
					break
				}
			}
			if !statusMatch {
				continue
			}
		} else if filter.ShowingAllStatuses {
			// --status=all was specified - show all clusters including deleted
			// No filtering needed
		} else {
			// Default behavior - exclude DELETED clusters
			if strings.Contains(statusString, "deleted") {
				continue
			}
		}

		// Apply instance type filter
		if filter.InstanceType != "" {
			instanceTypeVal, exists := cluster["instance_type"]
			if !exists {
				log.Debug("Field 'instance_type' not returned by server for some clusters")
				continue
			}
			if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", instanceTypeVal)), strings.ToLower(filter.InstanceType)) {
				continue
			}
		}

		// Apply instance count filter
		if filter.InstanceCount > 0 {
			instanceCountVal, exists := cluster["instance_count"]
			if !exists {
				log.Debug("Field 'instance_count' not returned by server for some clusters")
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
					log.Debug(fmt.Sprintf("Could not parse instance_count value '%v' as integer", v))
					continue
				}
			default:
				log.Debug(fmt.Sprintf("Unexpected type for instance_count: %T", instanceCountVal))
				continue
			}

			if count < filter.InstanceCount {
				continue
			}
		}

		// Apply region filter
		if filter.Region != "" {
			regionVal, exists := cluster["region"]
			if !exists {
				log.Debug("Field 'region' not returned by server for some clusters")
				continue
			}
			if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", regionVal)), strings.ToLower(filter.Region)) {
				continue
			}
		}

		// Apply cloud provider filter
		if filter.CloudProvider != "" {
			cloudVal, exists := cluster["cloud"]
			if !exists {
				log.Debug("Field 'cloud' not returned by server for some clusters")
				continue
			}
			if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", cloudVal)), strings.ToLower(filter.CloudProvider)) {
				continue
			}
		}

		// Add cluster to filtered results
		filteredClusters = append(filteredClusters, cluster)
	}

	return filteredClusters, nil
}

// RenderClusterOutput renders the clusters list in the specified format
func RenderClusterOutput(clusters []map[string]interface{}, format string, showingDefaultFilter bool) {
	log := logger.GetLogger()

	if len(clusters) == 0 {
		if showingDefaultFilter {
			log.Info("No clusters found (excluding DELETED clusters). To see all including deleted, pass --status=all.")
		} else {
			log.Info("No clusters matched your filter criteria. Try modifying your filters or pass --status=all to see all clusters.")
		}
		return
	}

	switch strings.ToLower(format) {
	case "json":
		// Convert to JSON and print
		jsonOutput, err := json.MarshalIndent(clusters, "", "  ")
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Error converting to JSON: %v", err)))
			return
		}
		fmt.Println(string(jsonOutput))

	case "csv":
		// Print as CSV
		fmt.Println("ID,CLUSTER NAME,SHORT NAME,STATUS,CLOUD,INSTANCE_TYPE,NODES,REGION,UPTIME")
		for _, cluster := range clusters {
			// Get values with safe fallbacks
			regionVal := "N/A"
			if val, exists := cluster["region"]; exists {
				regionVal = fmt.Sprintf("%v", val)
			}

			instanceCountVal := "N/A"
			if val, exists := cluster["instance_count"]; exists {
				instanceCountVal = fmt.Sprintf("%v", val)
			}

			shortNameVal := "None"
			if val, exists := cluster["short_name"]; exists && val != nil && fmt.Sprintf("%v", val) != "" {
				shortNameVal = fmt.Sprintf("%v", val)
			}

			// Calculate uptime
			uptimeVal := timeutil.CalculateDuration(cluster["created_at"], cluster["deleted_at"])

			fmt.Printf("%v,%v,%v,%v,%v,%v,%v,%v,%v\n",
				cluster["id"],
				cluster["name"],
				shortNameVal,
				cluster["status"],
				cluster["cloud"],
				cluster["instance_type"],
				instanceCountVal,
				regionVal,
				uptimeVal)
		}

	default: // "table" or any other unrecognized format
		// Create a table for output
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"ID", "CLUSTER NAME", "SHORT NAME", "STATUS", "CLOUD", "INSTANCE_TYPE", "NODES", "REGION", "UPTIME"})
		table.SetBorder(false)
		table.SetCenterSeparator("---")
		table.SetColumnSeparator(" | ")
		table.SetHeaderLine(true)
		table.SetRowLine(false)

		// Populate the table with filtered results
		for _, cluster := range clusters {
			// Get values with safe fallbacks for table display
			regionVal := "N/A"
			if val, exists := cluster["region"]; exists {
				regionVal = fmt.Sprintf("%v", val)
			}

			instanceCountVal := "N/A"
			if val, exists := cluster["instance_count"]; exists {
				instanceCountVal = fmt.Sprintf("%v", val)
			}

			shortNameVal := "None"
			if val, exists := cluster["short_name"]; exists && val != nil && fmt.Sprintf("%v", val) != "" {
				shortNameVal = fmt.Sprintf("%v", val)
			}

			// Calculate uptime
			uptimeVal := timeutil.CalculateDuration(cluster["created_at"], cluster["deleted_at"])

			table.Append([]string{
				fmt.Sprintf("%v", cluster["id"]),
				fmt.Sprintf("%v", cluster["name"]),
				shortNameVal,
				fmt.Sprintf("%v", cluster["status"]),
				fmt.Sprintf("%v", cluster["cloud"]),
				fmt.Sprintf("%v", cluster["instance_type"]),
				instanceCountVal,
				regionVal,
				uptimeVal,
			})
		}

		// Show info message about default filtering if applicable
		if showingDefaultFilter {
			log.Info("No cluster statuses specified: all clusters shown except DELETED. Pass --status=all to see any/all statuses.\n")
		}

		table.Render()
	}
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

	// Create subcommand - This will use the Adviser CloudProxy (ACP) server at ACP_URL=acp.prod.adviser.sh
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a cluster",
		Long:  "Create a new cluster on the specified Cloud, Region, with optional workdir and setup commands to help configure the cluster",
		Run: func(cmd *cobra.Command, args []string) {
			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to load credentials: %v", err)))
				return
			}

			// API endpoint to create clusters
			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.prod.adviser.sh"
			}

			// Get values from flags if provided
			cloudRaw, _ := cmd.Flags().GetString("cloud")
			// Normalize cloud immediately
			cloud := cloudutil.NormalizeCloudProvider(cloudRaw)
			region, _ := cmd.Flags().GetString("region")
			instanceType, _ := cmd.Flags().GetString("instance-type")
			workDir, _ := cmd.Flags().GetString("workdir")
			setup, _ := cmd.Flags().GetString("setup")
			storageSizeStr, _ := cmd.Flags().GetString("storage-size")
			imageID, _ := cmd.Flags().GetString("image-id")
			shortName, _ := cmd.Flags().GetString("short-name")

			// Only prompt for values that weren't provided as flags
			fields := []utils.Field{}

			// First, collect the cloud provider if it wasn't provided as a flag
			cloudValue := cloud
			if cloudValue == "" {
				// If cloud wasn't provided as a flag, collect it interactively first
				cloudFields := []utils.Field{
					{
						Key:    "cloud",
						Prompt: "Cloud provider",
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
					Prompt:  fmt.Sprintf("Region for %s", cloudValue),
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
					Key:        "instanceType",
					Prompt:     "Instance type",
					PreMessage: fmt.Sprintf("Suggestions for %s:%s", cloudValue, instanceTypesList),
					Validator: func(input string) bool {
						// Prevent tiny instances using centralized validation
						return !cloudtypes.IsInstanceTypeTooSmall(cloudValue, input)
					},
					Default:     defaultInstanceType,
					ErrorPrompt: "Invalid instance type. Small instances (AWS: nano/micro, Azure: A0/A1/B0/B1, GCP: e2-micro/e2-small/f1-micro) have insufficient resources to function properly.",
				})
			}

			if workDir == "" {
				fields = append(fields, utils.Field{
					Key:     "workDir",
					Prompt:  "Working directory",
					Default: ".",
				})
			}

			if setup == "" {
				// Check if working directory contains requirements.txt and run command contains python
				workDirValue := workDir
				if workDirValue == "" {
					workDirValue = "." // Default if not provided
				}

				// I think Sky needs setup cmd on cluster create so make it a no-op
				defaultSetup := "echo 'Adviser Empty Cluster Setup'"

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
					Prompt:  "Cluster Setup Cmd",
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
			if imageID != "" {
				clusterCreateInfo["image_id"] = imageID
			}

			// Check if setup command from input is empty and substitute with echo command
			if setupFromInput, exists := clusterCreateInfo["setup"]; exists && setupFromInput == "" {
				clusterCreateInfo["setup"] = "echo 'Adviser Empty Cluster Setup'"
				log.Info("Cluster setup command cannot be blank. Using simple echo command which is quick and has no side-effects.")
			}

			// Validate storage size if provided and convert to GiB
			var storageSizeGiB int64
			if storageSizeStr != "" {
				storageBytes, err := storageutil.ParseStorageSize(storageSizeStr)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid storage size format: %v", err)))
					return
				}
				storageSizeGiB = storageBytes / (1024 * 1024 * 1024) // Convert bytes to GiB
				log.Debug(fmt.Sprintf("Storage-Size of %d GiB (%d bytes) should be allocated per node.", storageSizeGiB, storageBytes))
			}

			// Validate short-name if provided (max 24 UTF-8 characters)
			if shortName != "" {
				shortNameRunes := []rune(shortName)
				if len(shortNameRunes) > 24 {
					log.Error(requestid.FormatError(fmt.Sprintf("Short name must be 24 UTF-8 characters or less. Current length: %d characters", len(shortNameRunes))))
					return
				}
			}

			// we cannot support tiniest of instances
			instanceType = clusterCreateInfo["instanceType"]
			cloud = clusterCreateInfo["cloud"]
			region = clusterCreateInfo["region"]
			setup = clusterCreateInfo["setup"]

			// Validate setup command for common issues
			validation.ValidateSetupCommand(setup)

			// Validate region is valid for the specified cloud provider
			if !regionutil.IsValidRegion(cloud, region) {
				validRegions := regionutil.GetValidRegionsString(cloud)
				log.Error(requestid.FormatError(fmt.Sprintf("Invalid region '%s' for %s. Valid regions are: %s", region, cloud, validRegions)))
				return
			}

			// Check for tiny instances across all cloud providers
			if cloudtypes.IsInstanceTypeTooSmall(cloud, instanceType) {
				log.Error(requestid.FormatError(fmt.Sprintf("Small instances have insufficient resources to function properly. You specified instance type of %v for %v.", instanceType, cloud)))
				return
			}

			// clusterCreateInfo["workDir"] may need ~ interpolation
			workDir = clusterCreateInfo["workDir"]
			if workDir != "" && workDir[0] == '~' {
				// Get the home directory
				home, err := os.UserHomeDir()
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error getting homedir from os to fix ~ in %v", workDir)))
					return
				}
				// Replace ~ with home directory
				workDir = filepath.Join(home, workDir[1:])

				// Convert workDir to absolute path
				absWorkDirPath, err := filepath.Abs(workDir)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error getting absolute path from %v", workDir)))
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

			// Add storage size if provided (in GiB)
			if storageSizeStr != "" {
				acpRequestFields["storage_size_gib"] = fmt.Sprintf("%d", storageSizeGiB)
			}

			// Add short name if provided
			if shortName != "" {
				acpRequestFields["short_name"] = shortName
			}
			for key, value := range acpRequestFields {
				if err := writer.WriteField(key, value); err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error writing field %s: %v", key, err)))
					return
				}
			}

			// Create zip file in temp directory for upload to ACP with unique name to avoid conflicts
			// Use ~/tmp if it exists, otherwise /tmp to avoid including other ZIP files
			var tempDir string
			homeDir, err := os.UserHomeDir()
			if err == nil {
				homeTmpDir := filepath.Join(homeDir, "tmp")
				if _, err := os.Stat(homeTmpDir); err == nil {
					tempDir = homeTmpDir
				} else {
					tempDir = "/tmp"
				}
			} else {
				tempDir = "/tmp"
			}

			uniqueID := generateUniqueID()
			zipPath := filepath.Join(tempDir, fmt.Sprintf("Adviser-Cloudproxy-User-Workdir-%s.zip", uniqueID))
			workDir = clusterCreateInfo["workDir"]
			if err := ziputil.CreateZipFile(zipPath, workDir); err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err)))
				os.Remove(zipPath)
				return
			}

			// Add zip file
			zipFile, err := os.Open(zipPath)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error opening zip file: %v", err)))
				os.Remove(zipPath)
				return
			}
			defer zipFile.Close()
			part, err := writer.CreateFormFile("zip_file", zipPath)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating form file: %v", err)))
				os.Remove(zipPath)
				return
			}
			_, err = io.Copy(part, zipFile)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error copying zip file: %v", err)))
				os.Remove(zipPath)
				return
			}
			writer.Close()

			// Create request
			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/cluster/create/", acpURL), &acpRequestBody)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating request: %v", err)))
				os.Remove(zipPath)
				return
			}
			req.Header.Set("Content-Type", writer.FormDataContentType())
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			requestid.AddToRequest(req)
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error sending request: %v", err)))
				os.Remove(zipPath)
				return
			}
			defer resp.Body.Close()
			log.Debug(fmt.Sprintf("HTTP response status: %d", resp.StatusCode))
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				if resp.StatusCode >= 400 && resp.StatusCode < 500 {
					// Check for specific error types in 400 responses
					bodyStr := string(body)
					if resp.StatusCode == http.StatusBadRequest && strings.Contains(bodyStr, "Invalid") && strings.Contains(bodyStr, "region") {
						// Extract valid regions from the error message if available
						if strings.Contains(bodyStr, "Valid regions are:") {
							// Find the part after "Valid regions are:"
							parts := strings.Split(bodyStr, "Valid regions are:")
							if len(parts) > 1 {
								// Extract the regions part and clean it up
								regionsStr := strings.Trim(parts[1], " \"]}")
								log.Error(requestid.FormatError(fmt.Sprintf("Invalid region specified. Valid regions are: %s", regionsStr)))
							} else {
								log.Error(requestid.FormatError("Invalid region specified. Please check the region name and try again."))
							}
						} else {
							log.Error(requestid.FormatError("Invalid region specified. Please check the region name and try again."))
						}
						log.Debug(fmt.Sprintf("Region validation error: %s", bodyStr))
					} else {
						log.Info("You probably need to login again or sign up first.")
						log.Debug(fmt.Sprintf("4xx error: status=%d, response=%s", resp.StatusCode, string(body)))
					}
				} else if resp.StatusCode >= 500 {
					log.Error(requestid.FormatError("An uncertain error occurred on the server, contact support@adviser.sh."))
					log.Debug(fmt.Sprintf("5xx error: status=%d, response=%s", resp.StatusCode, string(body)))
				} else {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to retrieve clusters: status=%d, response=%s", resp.StatusCode, string(body))))
				}
				os.Remove(zipPath)
				return
			}

			// Delete the created zip file
			os.Remove(zipPath)

			// Stream response with rich formatting and progress tracking in real-time
			log.Info("Creating cluster...")
			log.Debug("About to call real-time rich streamer with progress tracking")

			// Extract cluster ID from response headers or initial response
			// For now, we'll use a placeholder - the real cluster ID should be extracted
			// from the streaming response or response headers when available
			clusterID := "" // Will be extracted from response when available

			jobResult := richstreamer.StreamRealtime(resp.Body, clusterID)
			if jobResult.Error != nil {
				log.Error(requestid.FormatError("Cluster Creation Failed! Contact Adviser Support."))
				log.Error(requestid.FormatError(fmt.Sprintf("Failure Detail: %v\n", jobResult.Error)))
			}
			log.Debug("Real-time rich streamer with progress tracking completed")
		},
	}

	// Delete subcommand - This will use the Adviser CloudProxy (ACP) server at ACP_URL=acp.prod.adviser.sh
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a cluster",
		Long:  "Delete a cluster by ID",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster delete command")

			// Get cluster ID from --id flag
			clusterIDRaw, err := cmd.Flags().GetString("id")
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error getting cluster ID: %v", err)))
				return
			}

			// Delete cluster using utility function
			if err := clusterutil.DeleteCluster(clusterIDRaw); err != nil {
				log.Error(requestid.FormatError(err.Error()))
				return
			}

		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List clusters",
		Long:  "List all clusters, optionally including deleted/used ones, with filtering options",
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetLogger()

			// Get the flags
			instanceType, _ := cmd.Flags().GetString("instance-type")
			instanceCount, _ := cmd.Flags().GetInt("instance-count")
			region, _ := cmd.Flags().GetString("region")
			cloudRaw, _ := cmd.Flags().GetString("cloud")
			outputFormat, _ := cmd.Flags().GetString("output")
			organizationWide, _ := cmd.Flags().GetBool("org")

			// Only normalize cloud provider if explicitly provided
			var cloudProvider string
			if cloudRaw != "" {
				cloudProvider = cloudutil.NormalizeCloudProvider(cloudRaw)
			}

			statusFilter, _ := cmd.Flags().GetString("status")

			// Parse status filter into a slice if provided
			var statusFilters []string
			var showingDefaultFilter bool
			var showingAllStatuses bool
			if statusFilter != "" {
				// Check for special "all" value
				if strings.ToLower(statusFilter) == "all" || strings.ToLower(statusFilter) == "any" {
					// Show all statuses including deleted
					statusFilters = []string{}
					showingAllStatuses = true
				} else {
					statusFilters = strings.Split(statusFilter, ",")
					// Trim spaces from each status
					for i := range statusFilters {
						statusFilters[i] = strings.TrimSpace(statusFilters[i])
					}
				}
			} else {
				// Default to showing all clusters except DELETED
				statusFilters = []string{} // Empty means show all except excluded ones
				showingDefaultFilter = true
			}

			filter := ClusterFilter{
				StatusFilters:      statusFilters,
				InstanceType:       instanceType,
				InstanceCount:      instanceCount,
				Region:             region,
				CloudProvider:      cloudProvider,
				OutputFormat:       outputFormat,
				ShowingAllStatuses: showingAllStatuses,
				OrganizationWide:   organizationWide,
			}

			// Get filtered clusters
			clusters, err := ListClusters(filter)
			if err != nil {
				log.Error(requestid.FormatError(err.Error()))
				return
			}

			// If no clusters returned and not using --org flag, try organization-wide listing
			if len(clusters) == 0 && !organizationWide {
				log.Warning(requestid.FormatWarning("You do not have any clusters. Listing all clusters in your organization."))

				// Retry with organization-wide flag
				filter.OrganizationWide = true
				clusters, err = ListClusters(filter)
				if err != nil {
					log.Error(requestid.FormatError(err.Error()))
					return
				}
			}

			// Render the output in the requested format
			RenderClusterOutput(clusters, outputFormat, showingDefaultFilter)
		},
	}

	// Add flags for list command
	listCmd.Flags().String("status", "", "Filter clusters by status (comma-separated list for multiple statuses, eg 'ready,down', or 'all' to show all statuses)")
	listCmd.Flags().String("instance-type", "", "Filter clusters by instance type (substring match)")
	listCmd.Flags().Int("instance-count", 0, "Filter clusters by minimum instance count")
	listCmd.Flags().String("region", "", "Filter clusters by region (substring match)")
	listCmd.Flags().String("cloud", "", "Filter clusters by cloud provider (substring match)")
	listCmd.Flags().String("output", "table", "Output format: table, json, or csv (default: table)")
	listCmd.Flags().Bool("org", false, "List all clusters in your organization instead of just your own")

	// Add flags for delete command
	deleteCmd.Flags().String("id", "", "Cluster ID to delete")
	_ = deleteCmd.MarkFlagRequired("id")

	// Add flags for create command
	createCmd.Flags().String("cloud", "", "Cloud provider (aws, azure, gcp)")
	createCmd.Flags().String("region", "", "Region for the cluster")
	createCmd.Flags().String("instance-type", "", "Instance type for the cluster")
	createCmd.Flags().String("workdir", "", "Working directory to upload to the cluster")
	createCmd.Flags().String("setup", "", "Setup command to run in the cluster")
	createCmd.Flags().String("storage-size", "", "Size of storage to provision (e.g. '1TB', '500GB', '1MiB')")
	createCmd.Flags().String("image-id", "", "OS image ID for the instance (mainly for AWS)")
	createCmd.Flags().String("short-name", "", "Short name for the cluster (up to 24 UTF-8 characters)")

	// Status subcommand
	statusCmd := &cobra.Command{
		Use:   "status --id=N STATUS",
		Short: "Update cluster status (PENDING, INUSE, DELETED, READY)",
		Long:  "Update the status of a cluster.\n\nSuggested statuses: PENDING, INUSE, DELETED, READY\n\nExample: adviser cluster status --id=1234 READY",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("requires exactly 1 status argument (PENDING, INUSE, DELETED, READY)")
			}
			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster status command")

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to load credentials: %v", err)))
				return
			}

			// Get cluster ID from flag
			clusterIDRaw, err := cmd.Flags().GetString("id")
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error getting cluster ID: %v", err)))
				return
			}

			clusterID, err := clusterutil.ValidateAndExtractClusterID(clusterIDRaw)
			if err != nil {
				log.Error(requestid.FormatError(err.Error()))
				return
			}

			// Get status from first argument and convert to uppercase
			status := strings.ToUpper(args[0])

			// API endpoint
			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.prod.adviser.sh"
			}

			// Create request body
			requestBody := map[string]string{
				"status": status,
			}
			jsonBody, err := json.Marshal(requestBody)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error marshaling request body: %v", err)))
				return
			}

			// Create and send request
			req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/api/v1/clusters/%s/status/", acpURL, clusterID), bytes.NewBuffer(jsonBody))
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating request: %v", err)))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			req.Header.Set("Content-Type", "application/json")
			requestid.AddToRequest(req)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error sending request: %v", err)))
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to update cluster status: status=%d, response=%s",
					resp.StatusCode, string(body))))
				if resp.StatusCode == 403 {
					log.Error(requestid.FormatError("You probably need to login again."))
				}
				return
			}

			log.Info(fmt.Sprintf("Cluster %s status updated to %s", clusterID, status))
		},
	}

	// Add flags for status command
	statusCmd.Flags().String("id", "", "Cluster ID to update")
	_ = statusCmd.MarkFlagRequired("id")

	// Add all subcommands to the cluster command
	clusterCmd.AddCommand(createCmd)
	clusterCmd.AddCommand(listCmd)
	clusterCmd.AddCommand(deleteCmd)
	clusterCmd.AddCommand(statusCmd)

	return clusterCmd
}
