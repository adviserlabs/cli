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
	"strings"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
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
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}

			// Get values from flags
			setup, _ := cmd.Flags().GetString("setup")
			workDir, _ := cmd.Flags().GetString("workdir")
			mountDir, _ := cmd.Flags().GetString("mount")
			cloud, _ := cmd.Flags().GetString("cloud")
			region, _ := cmd.Flags().GetString("region")
			instanceType, _ := cmd.Flags().GetString("instance-type")
			forceCreate, _ := cmd.Flags().GetBool("force-create")
			clean, _ := cmd.Flags().GetBool("clean")
			cluster, _ := cmd.Flags().GetString("cluster")

			if !forceCreate && cluster == "" {
				log.Error("Please specify a cluster ID using the --cluster flag or use --force-create to create a new cluster.")
				return
			}

			if cluster != "" {
				// Strip non-numeric characters from before the end of the string
				cluster = regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(cluster)[0]

				// Check if the resulting string is numeric
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(cluster) {
					log.Error(fmt.Sprintf("Invalid cluster ID: %s", cluster))
					return
				}

				region = "FromAdviserDB"

				log.Debug(fmt.Sprintf("Using ClusterID=%s and Will Collect Region from AdviserDB", cluster))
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

			// Unlike cluster create, setup should only happen if explicitly requested
			if setup == "" {
				setup = "echo 'NoSetupAtRun'"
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

	return runCmd
}
