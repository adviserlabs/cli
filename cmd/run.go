package cmd

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/pkg/uniqueid"
	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/htmlutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/richstreamer"
	"github.com/adviserlabs/cli/golang/utils/storageutil"
	"github.com/adviserlabs/cli/golang/utils/validation"
	"github.com/adviserlabs/cli/golang/utils/ziputil"
)

// JobExecutionResult represents the result of a job execution attempt
type JobExecutionResult struct {
	Success      bool
	ShouldRetry  bool
	Error        error
	ResponseBody string
}

// executeJobWithCluster attempts to execute a job with the given cluster and parameters
func executeJobWithCluster(clusterID, run, setup, workdir, mount, storageType, storageSizeStr, nodeOSImageID string, stores []string, numNodes int, container bool, containerImageURI, registryUsername, registryPassword, cloud, region, instanceType string) JobExecutionResult {
	log := logger.GetLogger()

	// Create zip file from working directory with unique name to avoid conflicts
	// Use ~/tmp if it exists, otherwise /tmp to avoid including other ZIP files
	var tempDir string
	homeDir, err := os.UserHomeDir()
	if err == nil {
		homeTmpDir := filepath.Join(homeDir, "tmp")
		if f, err := os.Stat(homeTmpDir); err == nil && f.IsDir() {
			tempDir = homeTmpDir
		} else {
			tempDir = "/tmp"
		}
	} else {
		tempDir = "/tmp"
	}

	zipPath := filepath.Join(tempDir, fmt.Sprintf("Adviser-Cloudproxy-User-Workdir-%s.zip", uniqueid.Generate()))
	if err := ziputil.CreateZipFileWithExclusions(zipPath, workdir, []string{}); err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("failed to create zip file: %v", err)}
	}
	defer os.Remove(zipPath) // Ensure cleanup

	// Parse storage size if provided
	var storageSize int64
	if storageSizeStr != "" {
		size, err := storageutil.ParseStorageSize(storageSizeStr)
		if err != nil {
			return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("invalid storage size format: %v", err)}
		}
		storageSize = size
	}

	// Prepare the request
	acpURL := os.Getenv("ACP_URL")
	if acpURL == "" {
		acpURL = "https://acp.prod.adviser.sh"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add form fields
	log.Debug(fmt.Sprintf("Adding form fields - cluster_id: %s, run: %s, setup: %s, mount: %s, storage_type: %s", clusterID, run, setup, mount, storageType))
	if clusterID != "" {
		writer.WriteField("cluster_id", clusterID)
	}
	writer.WriteField("run", run)
	writer.WriteField("setup", setup)
	if mount != "" {
		writer.WriteField("mount", mount)
	}
	writer.WriteField("storage_type", storageType)
	if storageSize > 0 {
		log.Debug(fmt.Sprintf("Adding storage_size: %d bytes", storageSize))
		writer.WriteField("storage_size", fmt.Sprintf("%d", storageSize))
	}
	if nodeOSImageID != "" {
		log.Debug(fmt.Sprintf("Adding nodeos_image_id: %s", nodeOSImageID))
		writer.WriteField("nodeos_image_id", nodeOSImageID)
	}
	if stores != nil {
		log.Debug(fmt.Sprintf("Adding stores: %s", strings.Join(stores, ",")))
		writer.WriteField("stores", strings.Join(stores, ","))
	}
	if numNodes > 0 {
		log.Debug(fmt.Sprintf("Adding num_nodes: %d", numNodes))
		writer.WriteField("num_nodes", fmt.Sprintf("%d", numNodes))
	}
	if container {
		log.Debug("Adding container: true")
		writer.WriteField("container", "true")
	}
	if containerImageURI != "" {
		log.Debug(fmt.Sprintf("Adding container_image_uri: %s", containerImageURI))
		writer.WriteField("container_image_uri", containerImageURI)
	}
	if registryUsername != "" {
		log.Debug(fmt.Sprintf("Adding registry_username: %s", registryUsername))
		writer.WriteField("registry_username", registryUsername)
	}
	if registryPassword != "" {
		log.Debug("Adding registry_password: [REDACTED]")
		writer.WriteField("registry_password", registryPassword)
	}
	if cloud != "" {
		log.Debug(fmt.Sprintf("Adding cloud: %s", cloud))
		writer.WriteField("cloud", cloud)
	}
	if region != "" {
		log.Debug(fmt.Sprintf("Adding region: %s", region))
		writer.WriteField("region", region)
	}
	if instanceType != "" {
		log.Debug(fmt.Sprintf("Adding instance_type: %s", instanceType))
		writer.WriteField("instance_type", instanceType)
	}

	// Add the zip file
	file, err := os.Open(zipPath)
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("failed to open zip file: %v", err)}
	}
	defer file.Close()

	// Get file info for debugging
	fileInfo, err := file.Stat()
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("failed to get zip file info: %v", err)}
	}
	log.Debug(fmt.Sprintf("Zip file %s created successfully, size: %d bytes", zipPath, fileInfo.Size()))

	part, err := writer.CreateFormFile("zip_file", filepath.Base(zipPath))
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("failed to create form file: %v", err)}
	}
	bytesWritten, err := io.Copy(part, file)
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("failed to copy file: %v", err)}
	}
	log.Debug(fmt.Sprintf("Copied %d bytes from zip file to multipart form", bytesWritten))

	err = writer.Close()
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("failed to close multipart writer: %v", err)}
	}

	// Send the request
	requestURL := acpURL + "/api/v1/run/"
	log.Debug(fmt.Sprintf("Sending POST request to: %s", requestURL))
	log.Debug(fmt.Sprintf("Request body size: %d bytes", buf.Len()))
	log.Debug(fmt.Sprintf("Content-Type: %s", writer.FormDataContentType()))

	runReq, err := http.NewRequest("POST", requestURL, &buf)
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("error creating request: %v", err)}
	}
	runReq.Header.Set("Content-Type", writer.FormDataContentType())
	runReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
	requestid.AddToRequest(runReq)

	log.Debug("Request headers and body prepared, sending request...")

	client := &http.Client{}
	runResp, err := client.Do(runReq)
	if err != nil {
		return JobExecutionResult{Success: false, ShouldRetry: false, Error: fmt.Errorf("error sending request: %v", err)}
	}
	defer runResp.Body.Close()

	if runResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(runResp.Body)
		bodyStr := string(body)

		// Check if this is a "Cluster is not ready" error that we can retry
		isClusterNotReady := runResp.StatusCode == http.StatusBadRequest && strings.Contains(bodyStr, "Cluster is not ready")

		return JobExecutionResult{
			Success:      false,
			ShouldRetry:  isClusterNotReady,
			Error:        fmt.Errorf("job execution failed: %s - %s", runResp.Status, htmlutil.FormatResponseBody(body)),
			ResponseBody: bodyStr,
		}
	}

	// Stream response with rich formatting in real-time
	log.Info("Streaming job output:")
	jobResult := richstreamer.StreamRealtime(runResp.Body, clusterID)

	if jobResult.Success {
		log.Debug("AdviserRunner Reports: User Job Success. For now we do not act on this information.")
	} else {
		log.Debug("AdviserRunner Reports: User Job Failure. For now we do not act on this information.")
	}

	return JobExecutionResult{Success: true, ShouldRetry: false, Error: nil}
}

func NewRunCmd() *cobra.Command {
	log := logger.GetLogger()

	runCmd := &cobra.Command{
		Use:   "run [command]",
		Short: "Run a job",
		Long:  "Run a job on an available cluster",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// Get values from flags
			setup, _ := cmd.Flags().GetString("setup")
			workDir, _ := cmd.Flags().GetString("workdir")
			mountDir, _ := cmd.Flags().GetString("mount")
			cloudRaw, _ := cmd.Flags().GetString("cloud")
			// Normalize cloud provider
			cloud := cloudutil.NormalizeCloudProvider(cloudRaw)
			region, _ := cmd.Flags().GetString("region")
			instanceType, _ := cmd.Flags().GetString("instance-type")
			cluster, _ := cmd.Flags().GetString("cluster")
			storageType, _ := cmd.Flags().GetString("storage-type")
			storageSizeStr, _ := cmd.Flags().GetString("storage-size")
			nodeOSImageID, _ := cmd.Flags().GetString("nodeos-image-id")
			stores, _ := cmd.Flags().GetStringSlice("store")
			container, _ := cmd.Flags().GetBool("container")
			containerImageURI, _ := cmd.Flags().GetString("container-image-uri")
			registryUsername, _ := cmd.Flags().GetString("registry-username")
			registryPassword, _ := cmd.Flags().GetString("registry-password")
			numNodes, _ := cmd.Flags().GetInt("num-nodes")

			// Join command args - container execution will be handled by the backend
			commandToRun := strings.Join(args, " ")

			// Set defaults
			if workDir == "" {
				workDir = "."
			}

			// Unlike cluster create, setup should only happen if explicitly requested
			if setup == "" {
				setup = ""
			}

			// Handle cluster selection - if specific cluster ID provided, use it directly
			if cluster != "" {
				// Strip non-numeric characters from before the end of the string
				match := regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(cluster)
				if match == nil || len(match) == 0 {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid cluster ID format: %s", cluster)))
					return
				}

				clusterID := match[0]

				// Check if the resulting string is numeric
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(clusterID) {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid cluster ID: %s", clusterID)))
					return
				}

				log.Info(fmt.Sprintf("Using cluster %s (backend will validate cluster state)", clusterID))

				// Execute job with user-provided cluster (no retry logic)
				result := executeJobWithCluster(clusterID, commandToRun, setup, workDir, mountDir, storageType, storageSizeStr, nodeOSImageID, stores, numNodes, container, containerImageURI, registryUsername, registryPassword, "", "", "")
				if !result.Success {
					log.Error(requestid.FormatError(result.Error.Error()))
				}
				return
			} else {
				if cloud == "" {
					// TODO: ask AIML to suggest a cloud, fallback on this dumb default if timeout in 2s
					cloud = "aws"
					log.Info("Cloud not specified, defaulting to 'AWS'")
				}
				cloud = strings.ToLower(cloud)

				// Set region default if not specified
				if region == "" {
					// TODO: have regionutil use AIML to suggest a region, fallback on this dumb default if timeout in 2s
					region = regionutil.GetDefaultRegion(cloud)
					log.Info(fmt.Sprintf("Region not specified, defaulting to '%s'", region))
				}

				if instanceType == "" {
					instanceType = cloudtypes.GetDefaultInstanceType(cloud)
				}

				// Validate region is valid for the specified cloud provider
				if !regionutil.IsValidRegion(cloud, region) {
					validRegions := regionutil.GetValidRegionsString(cloud)
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid region '%s' for %s. Valid regions are: %s", region, cloud, validRegions)))
					return
				}

				// Check for tiny instances that have insufficient resources
				if cloudtypes.IsInstanceTypeTooSmall(cloud, instanceType) {
					log.Error(requestid.FormatError(fmt.Sprintf("Small instances have insufficient resources to function properly. You specified instance type of %v for %v.", instanceType, cloud)))
					return
				}
			}

			// Validate setup command for common issues
			validation.ValidateSetupCommand(setup)

			// Handle storage parameters
			if storageType != "" {
				log.Debug(fmt.Sprintf("Storage-Type of %s generated per node.", storageType))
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

			result := executeJobWithCluster("", commandToRun, setup, workDir, mountDir, storageType, storageSizeStr, nodeOSImageID, stores, numNodes, container, containerImageURI, registryUsername, registryPassword, cloud, region, instanceType)
			if !result.Success {
				log.Error(requestid.FormatError(result.Error.Error()))
			} else {
				log.Info("Job completed successfully")
			}
		},
	}

	// Add flags
	runCmd.Flags().String("setup", "", "Setup command to run on the cluster before the main command")
	runCmd.Flags().String("workdir", "", "Working directory for the task")
	runCmd.Flags().String("mount", "", "Directory to mount for output of your job")
	runCmd.Flags().String("cloud", "", "Cloud provider (AWS, GCP, Azure)")
	runCmd.Flags().String("region", "", "Region to use for cloud provider")
	runCmd.Flags().String("instance-type", "", "Instance type to use if creating a cluster")
	runCmd.Flags().String("cluster", "", "Cluster ID of already-running cluster; without this a cluster will be chosen, or created")
	runCmd.Flags().String("storage-type", "", "Type of storage to provision")
	runCmd.Flags().String("storage-size", "", "Size of storage to provision (e.g. '1TB', '500GB', '1MiB')")
	runCmd.Flags().String("nodeos-image-id", "", "OS image ID for the instance (mainly for AWS)")
	runCmd.Flags().StringSlice("store", nil, "Adviser Stores or Azure Blob Storage URLs")
	runCmd.Flags().Bool("container", false, "Wrap the command in a Docker container")
	runCmd.Flags().String("container-image-uri", "", "Container image URI (e.g. 'docker.io/library/ubuntu:20.04', 'ghcr.io/owner/repo:latest')")
	runCmd.Flags().String("registry-username", "", "Container registry username")
	runCmd.Flags().String("registry-password", "", "Container registry password")
	runCmd.Flags().Int("num-nodes", 1, "Number of nodes to provision")

	return runCmd
}
