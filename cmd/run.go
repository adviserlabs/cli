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

	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
	"github.com/adviserlabs/cli/golang/utils/htmlutil"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/richstreamer"
	"github.com/adviserlabs/cli/golang/utils/storageutil"
	"github.com/adviserlabs/cli/golang/utils/validation"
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
			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to load credentials: %v", err)))
				return
			}

			// Get values from flags
			setup, _ := cmd.Flags().GetString("setup")
			workDir, _ := cmd.Flags().GetString("workdir")
			mountDir, _ := cmd.Flags().GetString("mount")
			cloudRaw, _ := cmd.Flags().GetString("cloud")
			// Normalize cloud provider
			cloud := cloudutil.NormalizeCloudProvider(cloudRaw)
			region, _ := cmd.Flags().GetString("region")
			instanceType, _ := cmd.Flags().GetString("instance-type")
			cluster, _ := cmd.Flags().GetString("id")
			storageType, _ := cmd.Flags().GetString("storage-type")
			storageSizeStr, _ := cmd.Flags().GetString("storage-size")
			imageID, _ := cmd.Flags().GetString("image-id")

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
			} else {
				// No specific cluster ID provided, search for a matching READY cluster
				log.Debug("Searching for a suitable READY cluster")

				// Use the cluster list functionality to find matching clusters
				filter := ClusterFilter{
					StatusFilters: []string{"ready"},
					InstanceType:  instanceType,
					Region:        region,
					CloudProvider: cloud,
				}

				clusters, err := ListClusters(filter)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to list clusters: %v", err)))
					return
				}

				// Pick the first matching cluster if any
				if len(clusters) > 0 {
					// TODO: pick a cluster at random, or least-recently-used, or something better than [0]
					selectedCluster = clusters[0]
					clusterID = fmt.Sprintf("%v", selectedCluster["id"])
					log.Info(fmt.Sprintf("Found matching READY cluster with ID %s", clusterID))
				} else {
					log.Debug("No matching READY clusters found, will create a new cluster")
				}
			}

			// Only validate cloud/region/instance-type when no cluster ID is specified
			if clusterID == "" {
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
			if !dirutil.IsValidDirectory(workDir, mountDir) {
				log.Info(fmt.Sprintf("Creating output directory: %s", outputPath))
				err = os.MkdirAll(outputPath, os.ModePerm)
				if err != nil {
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

			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.prod.adviser.sh"
			}

			// Combine args into a single run command
			runCommand := strings.Join(args, " ")

			// Create zip file in CWD for upload to ACP, excluding the mount directory
			zipPath := "Adviser-Cloudproxy-User-Workdir.zip"
			exclusions := []string{mountDir} // Exclude the output directory from the zip
			if err := ziputil.CreateZipFileWithExclusions(zipPath, workDir, exclusions); err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err)))
				os.Remove(zipPath)
				return
			} else {
				log.Debug(fmt.Sprintf("Created zipFile=%v for workDir=%v (excluding %s)", zipPath, workDir, mountDir))
			}

			// Prepare job execution request
			var acpRequestBody bytes.Buffer
			writer := multipart.NewWriter(&acpRequestBody)

			// Only prompt for region when no cluster ID is specified
			if clusterID == "" && region == "" {
				// If cloud is set, prompt with appropriate default
				if cloud != "" {
					fields := []utils.Field{
						{
							Key:     "region",
							Prompt:  fmt.Sprintf("Enter the region for %s:", cloud),
							Default: regionutil.GetDefaultRegion(cloud),
						},
					}
					regionInfo := utils.CollectInputFields(fields)
					region = regionInfo["region"]
				} else {
					// Default to appropriate region based on cloud
					region = regionutil.GetDefaultRegion(cloud)
				}
			}

			// Prepare request fields for backend
			acpRequestFields := map[string]string{
				"work_dir": workDir,
				"setup":    setup,
				"run":      runCommand,
				"mount":    mountDir,
			}

			// Add cluster ID if specified (backend handles cluster selection)
			if clusterID != "" {
				acpRequestFields["cluster_id"] = clusterID
			} else {
				// No cluster ID - provide cloud/region/instance-type for potential cluster creation
				if cloud != "" {
					acpRequestFields["cloud"] = cloud
				}
				if region != "" {
					acpRequestFields["region"] = region
				}
				if instanceType != "" {
					acpRequestFields["instance_type"] = instanceType
				}
			}

			// Add storage parameters if provided
			if storageType != "" {
				acpRequestFields["storage_type"] = storageType
			}
			if storageSizeStr != "" {
				acpRequestFields["storage_size_gib"] = fmt.Sprintf("%d", storageSizeGiB)
			}
			// Add image ID if provided
			if imageID != "" {
				acpRequestFields["image_id"] = imageID
			}

			for key, value := range acpRequestFields {
				if err := writer.WriteField(key, value); err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Error writing field %s: %v", key, err)))
					os.Remove(zipPath)
					return
				}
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

			// Create request to execute job
			runReq, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/job/run/", acpURL), &acpRequestBody)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error creating request: %v", err)))
				os.Remove(zipPath)
				return
			}

			runReq.Header.Set("Content-Type", writer.FormDataContentType())
			runReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			requestid.AddToRequest(runReq)

			client := &http.Client{}
			runResp, err := client.Do(runReq)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error sending request: %v", err)))
				os.Remove(zipPath)
				return
			}
			defer runResp.Body.Close()

			if runResp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(runResp.Body)
				log.Error(requestid.FormatError(fmt.Sprintf("Job execution failed: %s - %s", runResp.Status, htmlutil.FormatResponseBody(body))))
				os.Remove(zipPath)
				return
			}

			// Delete the created zip file
			os.Remove(zipPath)

			// Stream response with rich formatting in real-time
			log.Info("Streaming job output:")
			jobResult := richstreamer.StreamRealtimeWithProgress(runResp.Body, clusterID)

			if jobResult.Success {
				log.Debug("Job probably succeeded as inferred from job output. For now we do not act on this information.")
			} else {
				log.Debug("Job probably failed as inferred from job output. For now we do not act on this information.")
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
	runCmd.Flags().String("id", "", "Cluster ID of already-running cluster; without this a cluster will be chosen, or created")
	runCmd.Flags().String("storage-type", "", "Type of storage to provision")
	runCmd.Flags().String("storage-size", "", "Size of storage to provision (e.g. '1TB', '500GB', '1MiB')")
	runCmd.Flags().String("image-id", "", "OS image ID for the instance (mainly for AWS)")

	return runCmd
}
