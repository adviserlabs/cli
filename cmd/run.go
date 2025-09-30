package cmd

import (
	"bytes"
	"fmt"
	"io"
	mathrand "math/rand"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/pkg/uniqueid"
	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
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
func executeJobWithCluster(clusterID, run, setup, workDir, mountDir, storageType, storageSizeStr, nodeOSImageID string, stores []string, numNodes int, container bool, containerImageID, registryServer, registryUsername, registryPassword string) JobExecutionResult {
	log := logger.GetLogger()

	// Create zip file from working directory with unique name to avoid conflicts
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

	zipPath := filepath.Join(tempDir, fmt.Sprintf("Adviser-Cloudproxy-User-Workdir-%s.zip", uniqueid.Generate()))
	exclusions := []string{mountDir} // Exclude the output directory from the zip
	if err := ziputil.CreateZipFileWithExclusions(zipPath, workDir, exclusions); err != nil {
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
	log.Debug(fmt.Sprintf("Adding form fields - cluster_id: %s, run: %s, setup: %s, mount: %s, storage_type: %s", clusterID, run, setup, mountDir, storageType))
	writer.WriteField("cluster_id", clusterID)
	writer.WriteField("run", run)
	writer.WriteField("setup", setup)
	writer.WriteField("mount", mountDir)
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
	if containerImageID != "" {
		log.Debug(fmt.Sprintf("Adding container_image_id: %s", containerImageID))
		writer.WriteField("container_image_id", containerImageID)
	}
	if registryServer != "" {
		log.Debug(fmt.Sprintf("Adding registry_server: %s", registryServer))
		writer.WriteField("registry_server", registryServer)
	}
	if registryUsername != "" {
		log.Debug(fmt.Sprintf("Adding registry_username: %s", registryUsername))
		writer.WriteField("registry_username", registryUsername)
	}
	if registryPassword != "" {
		log.Debug("Adding registry_password: [REDACTED]")
		writer.WriteField("registry_password", registryPassword)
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
	requestURL := acpURL + "/api/v1/job/run/"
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
			containerImageID, _ := cmd.Flags().GetString("container-image-id")
			registryServer, _ := cmd.Flags().GetString("registry-server")
			registryUsername, _ := cmd.Flags().GetString("registry-username")
			registryPassword, _ := cmd.Flags().GetString("registry-password")
			numNodes, _ := cmd.Flags().GetInt("num-nodes")

			// Join command args - container execution will be handled by the backend
			commandToRun := strings.Join(args, " ")

			// Set defaults
			if workDir == "" {
				workDir = "."
			}

			if mountDir == "" {
				mountDir = "output"
				log.Info("Mount directory not specified, defaulting to 'output'. Please make sure the job output is saved in this directory.")
			}

			// Unlike cluster create, setup should only happen if explicitly requested
			if setup == "" {
				setup = ""
			}

			// We need to find or create an appropriate cluster
			var selectedCluster map[string]interface{}
			var clusterID string

			// Handle cluster selection - if specific cluster ID provided, use it directly
			if cluster != "" {
				// Strip non-numeric characters from before the end of the string
				match := regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(cluster)
				if match == nil || len(match) == 0 {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid cluster ID format: %s", cluster)))
					return
				}

				cluster = match[0]

				// Check if the resulting string is numeric
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(cluster) {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid cluster ID: %s", cluster)))
					return
				}

				clusterID = cluster

				// Warn if user provided conflicting flags that will be ignored
				var ignoredFlags []string
				if cloudRaw != "" {
					ignoredFlags = append(ignoredFlags, "--cloud")
				}
				if region != "" {
					ignoredFlags = append(ignoredFlags, "--region")
				}
				if instanceType != "" {
					ignoredFlags = append(ignoredFlags, "--instance-type")
				}

				if len(ignoredFlags) > 0 {
					log.Warning(requestid.FormatWarning(fmt.Sprintf("Cluster ID specified - ignoring flags: %s", strings.Join(ignoredFlags, ", "))))
				}

				log.Info(fmt.Sprintf("Using cluster %s (backend will validate cluster state)", clusterID))

				// Execute job with user-provided cluster (no retry logic)
				result := executeJobWithCluster(clusterID, commandToRun, setup, workDir, mountDir, storageType, storageSizeStr, nodeOSImageID, stores, numNodes, container, containerImageID, registryServer, registryUsername, registryPassword)
				if !result.Success {
					log.Error(requestid.FormatError(result.Error.Error()))
				}
				return
			} else {
				// No specific cluster ID provided, search for a matching READY cluster with retry logic
				log.Debug("Searching for a suitable READY cluster")

				maxRetries := 5
				var excludedClusterIDs []string
				var jobExecutionSucceeded bool

				// Seed random number generator for cluster selection
				mathrand.Seed(time.Now().UnixNano())

				for attempt := 1; attempt <= maxRetries; attempt++ {
					// Use the cluster list functionality to find matching clusters
					filter := clusterutil.ClusterFilter{
						StatusFilters: []string{"ready"},
						InstanceType:  instanceType,
						NumNodes:      numNodes,
						Region:        region,
						CloudProvider: cloud,
						Stores:        stores,
					}

					allClusters, err := clusterutil.ListClusters(filter)
					if err != nil {
						log.Error(requestid.FormatError(fmt.Sprintf("Failed to list clusters: %v", err)))
						return
					}

					// Filter out excluded cluster IDs
					var availableClusters []map[string]interface{}
					for _, cluster := range allClusters {
						clusterIDStr := fmt.Sprintf("%v", cluster["id"])
						isExcluded := false
						for _, excludedID := range excludedClusterIDs {
							if clusterIDStr == excludedID {
								isExcluded = true
								break
							}
						}
						if !isExcluded {
							availableClusters = append(availableClusters, cluster)
						}
					}

					// Pick a random available cluster to distribute load
					if len(availableClusters) > 0 {
						randomIndex := mathrand.Intn(len(availableClusters))
						selectedCluster = availableClusters[randomIndex]
						clusterID = fmt.Sprintf("%v", selectedCluster["id"])
						log.Debug(fmt.Sprintf("Selected cluster %s (index %d of %d available clusters)", clusterID, randomIndex, len(availableClusters)))

						log.Info(fmt.Sprintf("Found matching READY cluster with ID %s", clusterID))

						// Skip the rest of the setup logic and jump straight to job execution
						// We'll call the job execution function directly here
						result := executeJobWithCluster(clusterID, commandToRun, setup, workDir, mountDir, storageType, storageSizeStr, nodeOSImageID, stores, numNodes, container, containerImageID, registryServer, registryUsername, registryPassword)

						if result.Success {
							jobExecutionSucceeded = true
							return // Job succeeded, we're done
						} else if result.ShouldRetry && attempt < maxRetries {
							// Add this cluster to the exclusion list and retry
							excludedClusterIDs = append(excludedClusterIDs, clusterID)
							log.Info("Another user got the cluster first. Trying again to find a READY cluster.")
							continue // Try again with a different cluster
						} else {
							// Either non-retryable error or we've exhausted retries
							log.Error(requestid.FormatError(result.Error.Error()))
							return
						}
					} else {
						if len(excludedClusterIDs) > 0 {
							log.Debug(fmt.Sprintf("No more suitable READY clusters available after excluding %d failed clusters", len(excludedClusterIDs)))
						} else {
							log.Debug("No matching READY clusters found, will create a new cluster")
						}
						break
					}
				}

				// If we get here and haven't succeeded, either no clusters were found or all retries exhausted
				if !jobExecutionSucceeded && len(excludedClusterIDs) > 0 {
					log.Error(requestid.FormatError("All available clusters became unavailable. Please try again later or create a new cluster."))
					return
				}
				// If no clusters found initially, fall through to cluster creation logic
			}

			// Only validate cloud/region/instance-type when no cluster ID is specified
			if clusterID == "" {
				log.Debug("No cluster ID specified")
				// Set cloud and instance type defaults if still not specified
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

			// Create output directory if it doesn't exist
			outputPath := filepath.Join(workDir, mountDir)
			if !dirutil.IsValidDirectory(outputPath) {
				log.Info(fmt.Sprintf("Creating output directory: %s", outputPath))
				if err := os.MkdirAll(outputPath, os.ModePerm); err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create output directory: %v", err)))
					return
				}
			}

			// Check if the output directory is empty
			isEmpty, err := dirutil.IsDirEmpty(outputPath)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to read output directory: %v", err)))
				return
			}
			if !isEmpty {
				log.Error(requestid.FormatError(fmt.Sprintf("Output directory '%s' on local workstation is not empty. Please set a different output directory using the --mount flag or clear the existing directory.", outputPath)))
				return
			}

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

			// No suitable clusters found, create a new one and then execute the job
			log.Info("No suitable clusters found, creating a new cluster...")

			clusterID, err = clusterutil.CreateCluster(cloud, region, instanceType, workDir, setup, storageSizeStr, nodeOSImageID, "", stores, numNodes)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create cluster: %v", err)))
				return
			}

			log.Info(fmt.Sprintf("Cluster created successfully with ID: %s, now executing job...", clusterID))

			// Execute job on the newly created cluster
			result := executeJobWithCluster(clusterID, commandToRun, setup, workDir, mountDir, storageType, storageSizeStr, imageID, stores, numNodes, container, containerImageID, registryServer, registryUsername, registryPassword)
			if !result.Success {
				log.Error(requestid.FormatError(result.Error.Error()))
			} else {
				log.Info("Job completed successfully")
			}

			// Clean up the created cluster regardless of job outcome
			log.Info("Cleaning up the created cluster whose lifecycle was only for this run...")
			if deleteErr := clusterutil.DeleteCluster(clusterID); deleteErr != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to delete cluster: %v", deleteErr)))
			} else {
				log.Info("Cluster cleanup completed successfully.")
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
	runCmd.Flags().String("container-image-id", "", "Container image ID (e.g. 'docker:ubuntu:20.04')")
	runCmd.Flags().String("registry-server", "", "Container registry server URL")
	runCmd.Flags().String("registry-username", "", "Container registry username")
	runCmd.Flags().String("registry-password", "", "Container registry password")
	runCmd.Flags().Int("num-nodes", 1, "Number of nodes to provision")

	return runCmd
}
