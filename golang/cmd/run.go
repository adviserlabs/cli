package cmd

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
	"github.com/adviserlabs/cli/golang/utils/ziputil"
)

// parseStorageSize converts a human-readable storage size string to bytes
func parseStorageSize(sizeStr string) (int64, error) {
	// Remove any spaces
	sizeStr = strings.ReplaceAll(sizeStr, " ", "")

	// Define regex patterns for different formats
	decimalPattern := regexp.MustCompile(`^(\d+(?:\.\d+)?)(B|KB|MB|GB|TB|PB)?$`)
	binaryPattern := regexp.MustCompile(`^(\d+(?:\.\d+)?)(KiB|MiB|GiB|TiB|PiB)?$`)
	wordPattern := regexp.MustCompile(`^(\d+(?:\.\d+)?)(bytes?|kilobytes?|megabytes?|gigabytes?|terabytes?|petabytes?)$`)

	var value float64
	var unit string
	var err error
	var matches []string

	if matches = decimalPattern.FindStringSubmatch(sizeStr); len(matches) > 0 {
		value, err = strconv.ParseFloat(matches[1], 64)
		unit = matches[2]
		if unit == "" {
			unit = "B" // Default to bytes if no unit is specified
		}
	} else if matches = binaryPattern.FindStringSubmatch(sizeStr); len(matches) > 0 {
		value, err = strconv.ParseFloat(matches[1], 64)
		unit = matches[2]
	} else if matches = wordPattern.FindStringSubmatch(sizeStr); len(matches) > 0 {
		value, err = strconv.ParseFloat(matches[1], 64)
		unit = matches[2]
	} else {
		return 0, fmt.Errorf("invalid storage size format: %s", sizeStr)
	}

	if err != nil {
		return 0, err
	}

	// Convert to bytes based on unit
	switch strings.ToLower(unit) {
	case "", "b", "byte", "bytes":
		return int64(value), nil
	case "k", "kb", "kilobyte", "kilobytes":
		return int64(value * 1000), nil
	case "kib":
		return int64(value * 1024), nil
	case "m", "mb", "megabyte", "megabytes":
		return int64(value * 1000 * 1000), nil
	case "mib":
		return int64(value * 1024 * 1024), nil
	case "g", "gb", "gigabyte", "gigabytes":
		return int64(value * 1000 * 1000 * 1000), nil
	case "gib":
		return int64(value * 1024 * 1024 * 1024), nil
	case "t", "tb", "terabyte", "terabytes":
		return int64(value * 1000 * 1000 * 1000 * 1000), nil
	case "tib":
		return int64(value * 1024 * 1024 * 1024 * 1024), nil
	case "p", "pb", "petabyte", "petabytes":
		return int64(value * 1000 * 1000 * 1000 * 1000 * 1000), nil
	case "pib":
		return int64(value * 1024 * 1024 * 1024 * 1024 * 1024), nil
	default:
		return 0, fmt.Errorf("unknown storage unit: %s", unit)
	}
}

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
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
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
			forceCreate, _ := cmd.Flags().GetBool("force-create")
			clean, _ := cmd.Flags().GetBool("clean")
			cluster, _ := cmd.Flags().GetString("cluster")
			storageType, _ := cmd.Flags().GetString("storage-type")
			storageSizeStr, _ := cmd.Flags().GetString("storage-size")

			// TODO: implement these Desired behaviours:
			//
			// We want --cloud/--region/--instance-type/--instance-count to do
			// filtering exactly as in the 'cluster list' code (in fact, probably
			// should call out to it to have it do the work, but with a special
			// option to return the results in a JSON to use here)
			//
			// Run the task on the first READY cluster that matches the filtering
			// criteria.
			//
			// If --force-create passed and no cluster is found, create a cluster
			// with the required parameters. But if cluster is found, use it,
			// don't create a cluster! Log an info saying that a cluster was
			// found, so no need to force-create one.
			//
			// If not --force-create and no READY cluster is found that matches
			// the given types, abort with error and let them know about
			// --force-create.
			//
			// If they pass --cluster then use that cluster but follow logic from
			// above as though only a single cluster was located. If it's READY,
			// use it, if not, abort telling them to use force-create, and if
			// force-create passed, ignore if cluster is READY or create new
			// cluster if cluster is not READY.

			if cluster != "" {
				// Strip non-numeric characters from before the end of the string
				cluster = regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(cluster)[0]

				// Check if the resulting string is numeric
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(cluster) {
					log.Error(fmt.Sprintf("Invalid cluster ID: %s", cluster))
					return
				}

				log.Debug(fmt.Sprintf("Using ClusterID=%s and Will Collect Region from AdviserDB", cluster))
			}

			// Set defaults
			if workDir == "" {
				workDir = "."
			}

			if mountDir == "" {
				mountDir = "output"
				log.Info("Mount directory not specified, defaulting to 'output'. Please make sure the job output is saved in this directory.")
			}

			if cloud == "" {
				cloud = "aws"
				log.Info("Cloud not specified, defaulting to 'AWS'")
			}
			cloud = strings.ToLower(cloud)

			// Unlike cluster create, setup should only happen if explicitly requested
			if setup == "" {
				setup = "echo 'NO-OP'"
			}

			// Check if mount directory exists in workdir and is empty
			if mountDir != "" && !dirutil.IsValidDirectory(workDir, mountDir) {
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
				log.Error(fmt.Sprintf("Failed to read mount directory locally: %v", err))
				return
			}
			if !isEmpty {
				log.Error(fmt.Sprintf("%s is not empty. Please set a valid output directory using the --mount flag.", mountDir))
				return
			}

			// Handle storage parameters
			if storageType != "" {
				log.Debug(fmt.Sprintf("Storage-Type of %s generated per node.", storageType))
			}

			if storageSizeStr != "" {
				storageBytes, err := parseStorageSize(storageSizeStr)
				if err != nil {
					log.Error(fmt.Sprintf("Invalid storage size format: %v", err))
					return
				}
				log.Debug(fmt.Sprintf("Storage-Size of %d bytes should be allocated per node.", storageBytes))
			}

			acpURL := os.Getenv("ACP_URL")
			if acpURL == "" {
				acpURL = "https://acp.adviser.sh"
			}

			// Combine args into a single run command
			runCommand := strings.Join(args, " ")

			// Set default instance type if not specified
			if instanceType == "" {
				instanceType = cloudtypes.GetDefaultInstanceType(cloud)
			}

			// Create zip file in CWD for upload to ACP
			zipPath := "Adviser-Cloudproxy-User-Workdir.zip"
			if err := ziputil.CreateZipFile(zipPath, workDir); err != nil {
				log.Error(fmt.Sprintf("Failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err))
				os.Remove(zipPath)
				return
			} else {
				log.Debug(fmt.Sprintf("Created zipFile=%v for workDir=%v", zipPath, workDir))
			}

			// Prepare job execution request
			var acpRequestBody bytes.Buffer
			writer := multipart.NewWriter(&acpRequestBody)

			// Add form fields
			// Use region from flag or prompt if it's not provided
			if region == "" {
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

			var acpRequestFields map[string]string

			if forceCreate {
				acpRequestFields = map[string]string{
					"cloud":         cloud,
					"region":        region,
					"instance_type": instanceType,
					"work_dir":      workDir,
					"setup":         setup,
					"run":           runCommand,
					"mount":         mountDir,
					"clean":         fmt.Sprintf("%v", clean),
					"force_create":  fmt.Sprintf("%v", forceCreate),
				}
			} else {
				acpRequestFields = map[string]string{
					"cluster_id":   cluster,
					"work_dir":     workDir,
					"setup":        setup,
					"run":          runCommand,
					"mount":        mountDir,
					"clean":        "false", // Putting a false here since Skypilot doesn't allow cleanup during run
					"force_create": fmt.Sprintf("%v", forceCreate),
				}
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

			client := &http.Client{}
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
			log.Info("Streaming job output:")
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

			// Clean up cluster if requested
			if !clean {
				log.Info("Cluster has been left running, since no --clean flag was passed. You can manually delete it with 'adviser cluster delete'")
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
	runCmd.Flags().String("cluster", "", "Cluster ID of already-running cluster; without this a cluster will be chosen, or created if force-create was passed")
	runCmd.Flags().BoolP("clean", "c", false, "Clean up (shut down) the cluster when job finishes")
	runCmd.Flags().BoolP("force-create", "f", false, "If existing clusters are all already in-use, create a new cluster")
	runCmd.Flags().String("storage-type", "", "Type of storage to provision")
	runCmd.Flags().String("storage-size", "", "Size of storage to provision (e.g. '1TB', '500GB', '1MiB')")

	return runCmd
}