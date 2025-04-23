package cmd

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
)

type AWSCredentials struct {
	AwsAccessKeyID     string `json:"aws_access_key_id"`
	AwsSecretAccessKey string `json:"aws_secret_access_key"`
	AwsSessionToken    string `json:"aws_session_token"`
}

type DeleteClusterRequest struct {
	ClusterName    string         `json:"cluster_name"`
	AWSCredentials AWSCredentials `json:"aws_credentials"`
	Cloud          string         `json:"cloud"`
}

// createZipFile creates a zip archive at zipPath containing all files from rootPath
func createZipFile(zipPath, rootPath string) error {
	// Create a new zip file
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer zipFile.Close()

	// Create a new zip writer
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// Walk through the rootPath directory
	err = filepath.Walk(rootPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories, we'll create them implicitly when adding files
		if info.IsDir() {
			return nil
		}

		// Create a relative path for the file in the zip archive
		// This makes sure the zip structure mirrors the directory structure
		relPath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		// Normalize path separators to forward slashes for the zip
		relPath = filepath.ToSlash(relPath)

		// Create a zip file header
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return fmt.Errorf("failed to create header for %s: %w", path, err)
		}
		header.Name = relPath
		header.Method = zip.Deflate // Use compression

		// Create a writer for this file within the zip
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("failed to create zip entry for %s: %w", path, err)
		}

		// Open the source file for reading
		srcFile, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %s: %w", path, err)
		}
		defer srcFile.Close()

		// Copy the source file contents to the zip entry
		_, err = io.Copy(writer, srcFile)
		if err != nil {
			return fmt.Errorf("failed to write %s to zip: %w", path, err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("error walking directory: %w", err)
	}

	return nil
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
			log.Debug("Running cluster create command")

			// Validate user credentials
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to create clusters: " + errMsg)
				return
			}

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

			backendURL := os.Getenv("BACKEND_URL")
			if backendURL == "" {
				backendURL = "https://api.adviser.sh"
			}

			// Get values from flags if provided
			cloud, _ := cmd.Flags().GetString("cloud")
			region, _ := cmd.Flags().GetString("region")
			instanceType, _ := cmd.Flags().GetString("instance-type")
			workDir, _ := cmd.Flags().GetString("workdir")
			setup, _ := cmd.Flags().GetString("setup")

			// Only prompt for values that weren't provided as flags
			fields := []utils.Field{}
			
			if cloud == "" {
				fields = append(fields, utils.Field{
					Key:    "cloud",
					Prompt: "Enter the cloud provider:",
					Validator: func(input string) bool {
						input = strings.ToLower(input)
						return input == "aws" || input == "azure" || input == "gcp"
					},
					Default:     "aws",
					ErrorPrompt: "Please choose between aws, azure, and gcp.",
				})
			}
			
			if region == "" {
				fields = append(fields, utils.Field{
					Key:     "region",
					Prompt:  "Enter the region: ",
					Default: "us-west-2",
				})
			}
			
			if instanceType == "" {
				fields = append(fields, utils.Field{
					Key:     "instanceType",
					Prompt:  "Enter the instance type: ",
					Validator: func(input string) bool {
						input = strings.ToLower(input)
						return ! (strings.Contains(input, ".nano") || strings.Contains(input, ".micro"))
					},
					Default: "t2.medium",
					ErrorPrompt: "Nano and Micro instances are too small to function properly.",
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
				fields = append(fields, utils.Field{
					Key:     "setup",
					Prompt:  "Enter the setup command in your cluster: ",
					Default: "pip install -r requirements.txt",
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
			if strings.Contains(instanceType, ".nano") || strings.Contains(instanceType, ".micro") {
				log.Error(fmt.Sprintf("Nano and Micro instances are too small to function properly. You specified instance type of %v.", instanceType))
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

			clusterCreateInfoJSON, err := json.MarshalIndent(clusterCreateInfo, "", "  ")
			if err != nil {
				log.Error(fmt.Sprintf("Failed to marshal cluster info to JSON: %v", err))
				return
			}
			log.Debug(string(clusterCreateInfoJSON))

			// Create cluster in backend database
			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/clusters", backendURL), bytes.NewBuffer(clusterCreateInfoJSON))
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			req.Header.Set("Content-Type", "application/json")
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating cluster record in database: %v", err))
				return
			}
			defer resp.Body.Close()

			// Extract cluster from response
			var respBody map[string]interface{}
			if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
				log.Error(fmt.Sprintf("Error getting Cluster ID from response: %v", err))

				body, _ := io.ReadAll(resp.Body)
				bodyStr := string(body)
				log.Debug(fmt.Sprintf("Response Body was: %s", bodyStr))
				return
			}
			cluster := respBody["cluster"].(map[string]interface{})
			clusterName := cluster["name"].(string)
			log.Debug(fmt.Sprintf("Cluster name: %v", clusterName))

			// Create cluster using ACP
			var acpRequestBody bytes.Buffer
			writer := multipart.NewWriter(&acpRequestBody)
			// Add form fields
			acpRequestFields := map[string]string{
				"cluster_name":          clusterName,
				"cloud":                 clusterCreateInfo["cloud"],
				"region":                clusterCreateInfo["region"],
				"instance_type":         clusterCreateInfo["instanceType"],
				"work_dir":              clusterCreateInfo["workDir"],
				"setup":                 clusterCreateInfo["setup"],
				"aws_access_key_id":     creds["AWS_ACCESS_KEY_ID"],
				"aws_secret_access_key": creds["AWS_SECRET_ACCESS_KEY"],
				"aws_session_token":     creds["AWS_SESSION_TOKEN"],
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
			if err := createZipFile(zipPath, workDir); err != nil {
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
			req, err = http.NewRequest("POST", fmt.Sprintf("%s/api/v1/cluster/create/", acpURL), &acpRequestBody)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				os.Remove(zipPath)
				return
			}
			req.Header.Set("Content-Type", writer.FormDataContentType())
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			client = &http.Client{}
			resp, err = client.Do(req)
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
			fmt.Println("Streaming response:")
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

			// Validate user credentials
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to delete clusters: " + errMsg)
				return
			}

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
			backendURL := os.Getenv("BACKEND_URL")
			if backendURL == "" {
				backendURL = "https://api.adviser.sh"
			}

			// Get cluster ID from --id flag
			clusterID, err := cmd.Flags().GetString("id")
			if err != nil {
				log.Error(fmt.Sprintf("Error getting cluster ID: %v", err))
				return
			}

			// Delete cluster from backend database
			req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/clusters/%s", backendURL, clusterID), nil)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error deleting cluster: %v", err))
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to delete cluster: status=%d, response=%s",
					resp.StatusCode, string(body)))
				return
			}
			var respBody map[string]interface{}
			if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
				log.Error(fmt.Sprintf("Error parsing response: %v", err))
				return
			}
			cluster := respBody["cluster"].(map[string]interface{})
			deleteClusterBody := DeleteClusterRequest{
				ClusterName: cluster["name"].(string),
				AWSCredentials: AWSCredentials{
					AwsAccessKeyID:     creds["AWS_ACCESS_KEY_ID"],
					AwsSecretAccessKey: creds["AWS_SECRET_ACCESS_KEY"],
					AwsSessionToken:    creds["AWS_SESSION_TOKEN"],
				},
				Cloud: cluster["cloud"].(string),
			}
			deleteClusterBodyJSON, err := json.MarshalIndent(deleteClusterBody, "", "  ")
			if err != nil {
				log.Error(fmt.Sprintf("Error marshalling delete cluster body: %v", err))
				return
			}
			log.Debug(string(deleteClusterBodyJSON))

			// Delete cluster using ACP
			req, err = http.NewRequest("DELETE", fmt.Sprintf("%s/api/v1/cluster/delete/", acpURL), bytes.NewBuffer(deleteClusterBodyJSON))
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			req.Header.Set("Content-Type", "application/json")
			client = &http.Client{}
			resp, err = client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error deleting cluster: %v", err))
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to delete cluster: status=%d, response=%s",
					resp.StatusCode, string(body)))
				return
			}
			log.Info("Cluster deleted successfully on ACP")

			// Mark cluster as deleted in backend database
			status := make(map[string]string)
			status["status"] = "DELETED"
			statusJSON, err := json.Marshal(status)
			if err != nil {
				log.Error(fmt.Sprintf("Error marshalling status: %v", err))
				return
			}
			req, err = http.NewRequest("PATCH", fmt.Sprintf("%s/api/v1/clusters/%s/status", backendURL, clusterID), bytes.NewBuffer(statusJSON))
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			req.Header.Set("Content-Type", "application/json")
			client = &http.Client{}
			resp, err = client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error deleting cluster: %v", err))
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to delete cluster: status=%d, response=%s",
					resp.StatusCode, string(body)))
				return
			}
			log.Info("Cluster deleted successfully on backend")
		},
	}

	// List subcommand - This will use the Adviser Legacy Backend server
	// Use API_SERVER=api.adviser.sh
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List clusters",
		Long:  "List all clusters, optionally including deleted/used ones",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster list command")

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
			listClustersURL := fmt.Sprintf("%s/api/v1/users/clusters", backendURL)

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

			// Get the include-all flag
			includeAll, _ := cmd.Flags().GetBool("include-all")

			// Create a table for output
			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"ID", "CLUSTER NAME", "STATUS", "CLOUD", "INSTANCE_TYPE"})
			table.SetBorder(false)

			// Populate the table
			hasRows := false
			for _, cluster := range clusters {
				// Skip deleted or failed clusters unless include-all flag is set
				status := cluster["status"].(string)
				if !includeAll && (status == "DELETED" || status == "FAILED") {
					continue
				}

				table.Append([]string{
					fmt.Sprintf("%v", cluster["id"]),
					fmt.Sprintf("%v", cluster["name"]),
					status,
					fmt.Sprintf("%v", cluster["cloud"]),
					fmt.Sprintf("%v", cluster["instance_type"]),
				})
				hasRows = true
			}

			// Display the table if there are rows
			if !hasRows {
				log.Info("All clusters are deleted, failed, or otherwise not available. To see them, pass --include-all.")
			} else {
				table.Render()
			}
		},
	}

	// Add flags
	listCmd.Flags().Bool("include-all", false, "Include deleted or unavailable clusters")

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
