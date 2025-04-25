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

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/ziputil"
)

func NewRunCmd() *cobra.Command {
	log := logger.GetLogger()

	runCmd := &cobra.Command{
		Use:   "run [command]",
		Short: "Run a job",
		Long:  "Run a job on an available cluster",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// Validate credentials
			log.Debug("Validating credentials")
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to run a job: " + errMsg)
				return
			}

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}

			// Set AWS environment variables
			os.Setenv("AWS_ACCESS_KEY_ID", creds["AWS_ACCESS_KEY_ID"])
			os.Setenv("AWS_SECRET_ACCESS_KEY", creds["AWS_SECRET_ACCESS_KEY"])
			os.Setenv("AWS_SESSION_TOKEN", creds["AWS_SESSION_TOKEN"])

			// Get values from flags
			setup, _ := cmd.Flags().GetString("setup")
			workDir, _ := cmd.Flags().GetString("workdir")
			mountDir, _ := cmd.Flags().GetString("mount")
			cloud, _ := cmd.Flags().GetString("cloud")
			instanceType, _ := cmd.Flags().GetString("instance_type")
			forceCreate, _ := cmd.Flags().GetBool("force-create")
			clean, _ := cmd.Flags().GetBool("clean")
			cluster, _ := cmd.Flags().GetString("cluster")

			if cluster != "" {
				// Strip non-numeric characters from before the end of the string
				cluster = regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(cluster)[0]

				// Check if the resulting string is numeric
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(cluster) {
					log.Error(fmt.Sprintf("Invalid cluster ID: %s", cluster))
					return
				}

				log.Debug(fmt.Sprintf("Using ClusterID=%s", cluster))
			}

			// Set defaults
			if workDir == "" {
				workDir = "."
			}
			if mountDir == "" {
				mountDir = "output"
				log.Info("Mount directory not specified. Defaulting to 'output'. Please make sure the job output is saved in this directory.")
			}
			if cloud == "" {
				cloud = "aws"
			}
			cloud = strings.ToLower(cloud)

			// Check if setup command is specified, otherwise use default
			if setup == "" {
				if _, err := os.Stat(filepath.Join(workDir, "requirements.txt")); err == nil {
					setup = "pip install -r requirements.txt"
				} else {
					setup = "echo SetupNone"
				}
			}

			// Check if mount directory exists in workdir and is empty
			if !dirutil.IsValidDirectory(workDir, mountDir) {
				// Create a new directory in workdir named mount
				err = os.MkdirAll(filepath.Join(workDir, mountDir), os.ModePerm)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to create mount directory: %v", err))
					return
				}
			}

			// Check if the mount directory is empty
			isEmpty, err := dirutil.IsDirEmpty(filepath.Join(workDir, mountDir))
			if err != nil {
				log.Error(fmt.Sprintf("Failed to read mount directory: %v", err))
				return
			}
			if !isEmpty {
				log.Error(fmt.Sprintf("%s is not empty. Please set a valid output directory using the --mount flag.", mountDir))
				return
			}

			// Set API URLs TODO: should only need ACP after logic migrated there
			backendURL := os.Getenv("BACKEND_URL")
			if backendURL == "" {
				backendURL = "https://api.adviser.sh"
			}
			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.adviser.sh"
			}

			// Handle Azure cloud provider
			if cloud == "azure" {
				// Get Azure credentials
				azureReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/get-azure-credential", backendURL), nil)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to create Azure credentials request: %v", err))
					return
				}

				azureReq.Header.Add("Authorization", "Bearer "+creds["accessToken"])

				client := &http.Client{}
				azureResp, err := client.Do(azureReq)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to get Azure credentials: %v", err))
					return
				}
				defer azureResp.Body.Close()

				if azureResp.StatusCode != http.StatusOK {
					log.Error("Failed to get Azure credentials from the backend")
					if azureResp.StatusCode == http.StatusUnauthorized {
						log.Error("Please log in again")
					}
					return
				}

				azureBody, err := io.ReadAll(azureResp.Body)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to read Azure credentials response: %v", err))
					return
				}

				var azureCred map[string]interface{}
				err = json.Unmarshal(azureBody, &azureCred)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to parse Azure credentials: %v", err))
					return
				}

				// Set Azure environment variables
				os.Setenv("AZURE_TENANT_ID", fmt.Sprintf("%v", azureCred["azureTenantId"]))
				os.Setenv("AZURE_CLIENT_ID", fmt.Sprintf("%v", azureCred["azureClientId"]))
				os.Setenv("AZURE_CLIENT_SECRET", fmt.Sprintf("%v", azureCred["azureClientSecret"]))
				os.Setenv("AZURE_SUBSCRIPTION_ID", fmt.Sprintf("%v", azureCred["azureSubscriptionId"]))
			}

			// Determine bucket name prefix
			var bucketNamePrefix string
			if cloud == "azure" {
				bucketNamePrefix = fmt.Sprintf("adviser-%s", strings.ToLower(os.Getenv("AZURE_CLIENT_ID")))
			} else {
				bucketNamePrefix = fmt.Sprintf("adviser-%s", strings.ToLower(creds["AWS_ACCESS_KEY_ID"]))
			}

			// Handle cluster selection/creation
			var clusterInfo map[string]interface{}

			if cluster != "" {
				// Check if specified cluster exists
				clusterReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/clusters/%s", backendURL, cluster), nil)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to create request: %v", err))
					return
				}

				clusterReq.Header.Add("Authorization", "Bearer "+creds["accessToken"])

				client := &http.Client{}
				clusterResp, err := client.Do(clusterReq)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to get cluster details: %v", err))
					return
				}
				defer clusterResp.Body.Close()

				if clusterResp.StatusCode != http.StatusOK {
					log.Error(fmt.Sprintf("Cluster with id %s does not exist", cluster))
					return
				}

				var clusterResponse map[string]interface{}
				if err := json.NewDecoder(clusterResp.Body).Decode(&clusterResponse); err != nil {
					log.Error(fmt.Sprintf("Failed to parse cluster response: %v", err))
					return
				}

				clusterInfo = clusterResponse["cluster"].(map[string]interface{})

				// Check cluster status
				clusterStatus := clusterInfo["status"].(string)
				if clusterStatus == "INUSE" {
					log.Error(fmt.Sprintf("Cluster with id %s is already in use", cluster))
					return
				} else if clusterStatus == "DELETED" {
					log.Error(fmt.Sprintf("Cluster with id %s has been deleted", cluster))
					return
				} else if clusterStatus == "PENDING" {
					log.Error(fmt.Sprintf("Cluster with id %s is still pending. Please wait for it to be ready.", cluster))
					return
				}
			} else {
				// Find or create a suitable cluster
				log.Info("No cluster ID given, checking for existing, or creating new.")

				// Query for available clusters
				clustersReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/clusters", backendURL), nil)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to create request: %v", err))
					return
				}

				clustersReq.Header.Add("Authorization", "Bearer "+creds["accessToken"])

				client := &http.Client{}
				clustersResp, err := client.Do(clustersReq)
				if err != nil {
					log.Error(fmt.Sprintf("Failed to get clusters: %v", err))
					return
				}
				defer clustersResp.Body.Close()

				if clustersResp.StatusCode != http.StatusOK {
					errMsg := "Failed to retrieve a list of clusters"
					log.Error(fmt.Sprintf("%s. Either pass an ID manually, or try again momentarily.", errMsg))
					return
				}

				var clusters []map[string]interface{}
				if err := json.NewDecoder(clustersResp.Body).Decode(&clusters); err != nil {
					log.Error(fmt.Sprintf("Failed to parse clusters response: %v", err))
					return
				}

				if len(clusters) == 0 {
					// TODO: Create new cluster, but ACP will probably do this for us
					log.Warning("There are no clusters, building a new one automatically not yet implemented!")
					return
				}

				// Look for an available cluster
				readyClusterFound := false
				for _, c := range clusters {
					if c["status"].(string) == "READY" {
						clusterInfo = c
						readyClusterFound = true
						log.Info("There are existing clusters, and one is ready/available. We are going to use it.")
						break
					}
				}

				if !readyClusterFound {
					log.Info("There are existing clusters, but none ready/available.")
					if forceCreate {
						// TODO: Create new cluster, but ACP will probably do this for us
						log.Warning("Creating a new cluster when --force-create was passed not yet implemented.")
						log.Warning("Use cluster list to list clusters to choose from, or cluster create to make a new one.")
					}
					return
				}
			}

			// TODO: migrate this to ACP, mark the cluster as INUSE
			clusterId := fmt.Sprintf("%v", clusterInfo["id"])
			reqBody := bytes.NewBuffer([]byte(`{"status":"INUSE"}`))
			statusReq, err := http.NewRequest("PATCH",
				fmt.Sprintf("%s/api/v1/clusters/%s/status", backendURL, clusterId),
				reqBody)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create request: %v", err))
				return
			}

			statusReq.Header.Add("Authorization", "Bearer "+creds["accessToken"])
			statusReq.Header.Add("Content-Type", "application/json")

			client := &http.Client{}
			statusResp, err := client.Do(statusReq)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to mark cluster as INUSE: %v", err))
				return
			}
			defer statusResp.Body.Close()

			if statusResp.StatusCode != http.StatusOK {
				log.Error(fmt.Sprintf("Failed to mark cluster with id %s as INUSE", clusterId))
				return
			}

			// Combine args into a single run command
			runCommand := strings.Join(args, " ")

			// Create job
			jobData := map[string]interface{}{
				"setup":     setup,
				"run":       runCommand,
				"workDir":   workDir,
				"mount":     mountDir,
				"cloud":     cloud,
				"clusterId": clusterId,
			}

			jobJSON, err := json.Marshal(jobData)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to marshal job data: %v", err))
				return
			}

			jobReq, err := http.NewRequest("POST",
				fmt.Sprintf("%s/api/v1/jobs", backendURL),
				bytes.NewBuffer(jobJSON))
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create request: %v", err))
				return
			}

			jobReq.Header.Add("Authorization", "Bearer "+creds["accessToken"])
			jobReq.Header.Add("Content-Type", "application/json")

			jobResp, err := client.Do(jobReq)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create job: %v", err))
				return
			}
			defer jobResp.Body.Close()

			if jobResp.StatusCode != http.StatusOK {
				log.Error("Failed to create job")
				if jobResp.StatusCode == http.StatusUnauthorized {
					log.Error("Please log in to create a job.")
				}
				return
			}

			var createdJob map[string]interface{}
			if err := json.NewDecoder(jobResp.Body).Decode(&createdJob); err != nil {
				log.Error(fmt.Sprintf("Failed to parse job response: %v", err))
				return
			}

			jobInfo := createdJob["job"].(map[string]interface{})
			jobId := fmt.Sprintf("%v", jobInfo["id"])
			clusterName := fmt.Sprintf("%v", clusterInfo["name"])
			bucketName := fmt.Sprintf("%s-c%s-j%s", bucketNamePrefix, clusterId, jobId)

			log.Debug(fmt.Sprintf("Job created: %v", createdJob))
			log.Info(fmt.Sprintf("Successfully created job with id %s", jobId))

			// Set default instance type if not specified
			if instanceType == "" {
				if cloud == "aws" {
					instanceType = "t2.medium"
				} else if cloud == "azure" {
					instanceType = "Standard_D2s_v3"
				}
			}

			// Create zip file in CWD for upload to ACP
			zipPath := "Adviser-Cloudproxy-User-Workdir.zip"
			if err := ziputil.CreateZipFile(zipPath, workDir); err != nil {
				log.Error(fmt.Sprintf("Failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err))
				os.Remove(zipPath)
				return
			}

			// Prepare job execution request
			var acpRequestBody bytes.Buffer
			writer := multipart.NewWriter(&acpRequestBody)

			// Add form fields
			region := "us-west-2"
			if cloud == "azure" {
				region = "eastus"
			}

			acpRequestFields := map[string]string{
				"cloud":         cloud,
				"region":        region,
				"instance_type": instanceType,
				"work_dir":      workDir,
				"setup":         setup,
				"run":           runCommand,
				"mount":         mountDir,
				"job_id":        jobId,
				"cluster_id":    clusterId,
				"cluster_name":  clusterName,
				"bucket_name":   bucketName,
			}

			for key, value := range acpRequestFields {
				if err := writer.WriteField(key, value); err != nil {
					log.Error(fmt.Sprintf("Error writing field %s: %v", key, err))
					os.Remove(zipPath)
					return
				}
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

			// Create request to execute job
			runReq, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/job/run/", acpURL), &acpRequestBody)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				os.Remove(zipPath)
				return
			}

			runReq.Header.Set("Content-Type", writer.FormDataContentType())
			runReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))

			runResp, err := client.Do(runReq)
			if err != nil {
				log.Error(fmt.Sprintf("Error sending request: %v", err))
				os.Remove(zipPath)
				return
			}
			defer runResp.Body.Close()

			if runResp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(runResp.Body)
				fmt.Printf("Non-OK response: %s\n%s\n", runResp.Status, string(body))
				os.Remove(zipPath)
				return
			}

			// Delete the created zip file
			os.Remove(zipPath)

			// Stream response line by line
			fmt.Println("Streaming job output:")
			reader := bufio.NewReader(runResp.Body)
			for {
				line, err := reader.ReadString('\n')
				if err != nil {
					if err == io.EOF {
						break
					}
					log.Error("Job execution failed! Contact Adviser Support.")
					log.Error(fmt.Sprintf("Failure Detail: %v\n", err))
					break
				}

				fmt.Print(line)
			}

			// Refresh access token TODO: why?
			refreshReq, err := http.NewRequest("POST",
				fmt.Sprintf("%s/api/v1/refresh-token", backendURL),
				bytes.NewBuffer([]byte(fmt.Sprintf(`{"refreshToken":"%s"}`, creds["refreshToken"]))))
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create refresh token request: %v", err))
				return
			}

			refreshReq.Header.Add("Content-Type", "application/json")

			refreshResp, err := client.Do(refreshReq)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to refresh token: %v", err))
				return
			}
			defer refreshResp.Body.Close()

			if refreshResp.StatusCode != http.StatusOK {
				log.Error("Failed to refresh token")
				return
			}

			var newCreds map[string]interface{}
			if err := json.NewDecoder(refreshResp.Body).Decode(&newCreds); err != nil {
				log.Error(fmt.Sprintf("Failed to parse refresh token response: %v", err))
				return
			}

			// Save new credentials
			if err := credentials.SaveCredentials(newCreds["accessToken"].(string), "accessToken"); err != nil {
				log.Error(fmt.Sprintf("Failed to save new access token: %v", err))
				return
			}

			if err := credentials.SaveCredentials(newCreds["refreshToken"].(string), "refreshToken"); err != nil {
				log.Error(fmt.Sprintf("Failed to save new refresh token: %v", err))
				return
			}

			// Update job status to COMPLETED
			updateJobReq, err := http.NewRequest("PATCH",
				fmt.Sprintf("%s/api/v1/jobs/%s/status", backendURL, jobId),
				bytes.NewBuffer([]byte(`{"status":"COMPLETED"}`)))
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create update job request: %v", err))
				return
			}

			updateJobReq.Header.Add("Authorization", fmt.Sprintf("Bearer %s", newCreds["accessToken"].(string)))
			updateJobReq.Header.Add("Content-Type", "application/json")

			updateJobResp, err := client.Do(updateJobReq)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to update job status: %v", err))
				return
			}
			defer updateJobResp.Body.Close()

			// Update cluster status to READY
			updateClusterReq, err := http.NewRequest("PATCH",
				fmt.Sprintf("%s/api/v1/clusters/%s/status", backendURL, clusterId),
				bytes.NewBuffer([]byte(`{"status":"READY"}`)))
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create update cluster request: %v", err))
				return
			}

			updateClusterReq.Header.Add("Authorization", fmt.Sprintf("Bearer %s", newCreds["accessToken"].(string)))
			updateClusterReq.Header.Add("Content-Type", "application/json")

			updateClusterResp, err := client.Do(updateClusterReq)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to update cluster status: %v", err))
				return
			}
			defer updateClusterResp.Body.Close()

			// Clean up cluster if requested
			if clean {
				log.Info(fmt.Sprintf("Job completed successfully, and --clean argument passed. Shutting down the cluster %s.", clusterName))

				deleteReq, err := http.NewRequest("DELETE", fmt.Sprintf("%s/api/v1/cluster/delete/%s/", acpURL, clusterId), nil)
				if err != nil {
					log.Error(fmt.Sprintf("Error creating delete request: %v", err))
					return
				}

				deleteReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", newCreds["accessToken"].(string)))
				deleteReq.Header.Set("Content-Type", "application/json")

				deleteResp, err := client.Do(deleteReq)
				if err != nil {
					log.Error(fmt.Sprintf("Error deleting cluster: %v", err))
					return
				}
				defer deleteResp.Body.Close()

				if deleteResp.StatusCode != http.StatusOK {
					log.Error("Cluster could not be cleaned/deleted.")
					return
				}

				log.Info("Cluster deleted successfully")
			} else {
				log.Info(fmt.Sprintf("Cluster %s has been left running, since no --clean flag was passed. You can manually delete it with 'adviser cluster delete'", clusterName))
			}
		},
	}

	// Add flags
	runCmd.Flags().String("setup", "", "Setup command to run on the cluster before the main command")
	runCmd.Flags().String("workdir", "", "Working directory for the task")
	runCmd.Flags().String("mount", "", "Directory to mount for output of your job")
	runCmd.Flags().String("cloud", "", "Cloud provider (AWS, GCP, Azure)")
	runCmd.Flags().String("instance_type", "", "Instance type to use if creating a cluster")
	runCmd.Flags().String("cluster", "", "Cluster ID of already-running cluster; without this a cluster will be chosen, or created if force-create was passed")
	runCmd.Flags().BoolP("clean", "c", false, "Clean up (shut down) the cluster when job finishes")
	runCmd.Flags().BoolP("force-create", "f", false, "If existing clusters are all already in-use, create a new cluster")

	return runCmd
}

// Helper function to create a new cluster
func createNewCluster(cloud, workDir, setup, instanceType string, creds map[string]string, acpURL string, log logger.Logger) error {
	// Create cluster request
	var acpRequestBody bytes.Buffer
	writer := multipart.NewWriter(&acpRequestBody)

	// Default region based on cloud provider
	region := "us-west-2"
	if cloud == "azure" {
		region = "eastus"
	}

	// Default instance type based on cloud provider
	if instanceType == "" {
		if cloud == "aws" {
			instanceType = "t2.medium"
		} else if cloud == "azure" {
			instanceType = "Standard_D2s_v3"
		}
	}

	// Add form fields
	acpRequestFields := map[string]string{
		"cloud":         cloud,
		"region":        region,
		"instance_type": instanceType,
		"work_dir":      workDir,
		"setup":         setup,
	}

	for key, value := range acpRequestFields {
		if err := writer.WriteField(key, value); err != nil {
			return fmt.Errorf("error writing field %s: %v", key, err)
		}
	}

	// Create zip file in CWD for upload to ACP
	zipPath := "Adviser-Cloudproxy-User-Workdir.zip"
	if err := ziputil.CreateZipFile(zipPath, workDir); err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err)
	}

	// Add zip file
	zipFile, err := os.Open(zipPath)
	if err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("error opening zip file: %v", err)
	}
	defer zipFile.Close()
	part, err := writer.CreateFormFile("zip_file", zipPath)
	if err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("error creating form file: %v", err)
	}
	_, err = io.Copy(part, zipFile)
	if err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("error copying zip file: %v", err)
	}
	writer.Close()

	// Create request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/cluster/create/", acpURL), &acpRequestBody)
	if err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		os.Remove(zipPath)
		return fmt.Errorf("non-OK response: %s\n%s", resp.Status, string(body))
	}

	// Delete the created zip file
	os.Remove(zipPath)

	// Stream response line by line
	fmt.Println("Creating cluster:")
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("cluster creation failed: %v", err)
		}

		fmt.Print(line)
	}

	return nil
}
