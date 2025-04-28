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

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
)

func NewRunCmd() *cobra.Command {
	log := logger.GetLogger()

	runCmd := &cobra.Command{
		Use:   "run [command]",
		Short: "Run a job",
		Long:  "Run a job on an available cluster",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running run command")
			fmt.Println("[TODO] This command would run a job with the command: " + args[0])
			// TODO: This would implement the functionality from commands/run.py
			// - Validate user credentials
			// - Find an available cluster or create a new one
			// - Create a job on the cluster
			// - Execute the job and monitor its progress
			// - Update job status on completion
			log.Debug("Running cluster create command")

			// Validate user credentials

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
			// setup, _ := cmd.Flags().GetString("setup")
			runCommand := args[0]
			// workDir, _ := cmd.Flags().GetString("workdir")
			// mount, _ := cmd.Flags().GetString("mount")
			// cloud, _ := cmd.Flags().GetString("cloud")
			// instanceType, _ := cmd.Flags().GetString("instance-type")
			// region, _ := cmd.Flags().GetString("region")
			cluster, _ := cmd.Flags().GetString("cluster")
			// clean, _ := cmd.Flags().GetBool("clean")
			// forceCreate, _ := cmd.Flags().GetBool("force-create")

			// Only prompt for values that weren't provided as flags
			fields := []utils.Field{}

			// if setup == "" {
			// 	fields = append(fields, utils.Field{
			// 		Key:     "setup",
			// 		Prompt:  "Enter the setup command in your cluster: ",
			// 		Default: "pip install -r requirements.txt",
			// 	})
			// }

			// if workDir == "" {
			// 	fields = append(fields, utils.Field{
			// 		Key:     "workdir",
			// 		Prompt:  "Enter the working directory of your project: ",
			// 		Default: ".",
			// 	})
			// }

			// if mount == "" {
			// 	fields = append(fields, utils.Field{
			// 		Key:     "mount",
			// 		Prompt:  "Enter the directory to mount for output of your job (This is where the output like images and data of your job will be stored): ",
			// 		Default: "output/",
			// 	})
			// }

			// if cloud == "" {
			// 	fields = append(fields, utils.Field{
			// 		Key:    "cloud",
			// 		Prompt: "Enter the cloud provider:",
			// 		Validator: func(input string) bool {
			// 			input = strings.ToLower(input)
			// 			return input == "aws" || input == "azure" || input == "gcp"
			// 		},
			// 		Default:     "aws",
			// 		ErrorPrompt: "Please choose between aws, azure, and gcp.",
			// 	})
			// }

			// if instanceType == "" {
			// 	fields = append(fields, utils.Field{
			// 		Key:     "instance-type",
			// 		Prompt:  "Enter the instance type to use: ",
			// 		Default: "t2.medium",
			// 	})
			// }

			// if region == "" {
			// 	fields = append(fields, utils.Field{
			// 		Key:     "region",
			// 		Prompt:  "Enter the region to use: ",
			// 		Default: "us-east-1",
			// 	})
			// }

			if cluster == "" {
				fields = append(fields, utils.Field{
					Key:    "cluster_id",
					Prompt: "Enter the cluster ID to use: ",
					Validator: func(input string) bool {
						return len(input) > 0
					},
					ErrorPrompt: "Cluster ID is required",
				})
			}

			jobCreateInfo := make(map[string]string)
			if len(fields) > 0 {
				jobCreateInfo = utils.CollectInputFields(fields)
			}

			// if setup != "" {
			// 	jobCreateInfo["setup"] = setup
			// }
			if runCommand != "" {
				jobCreateInfo["run"] = runCommand
			}
			// if workDir != "" {
			// 	jobCreateInfo["workDir"] = workDir
			// }
			// if mount != "" {
			// 	jobCreateInfo["mount"] = mount
			// }
			// if cloud != "" {
			// 	jobCreateInfo["cloud"] = cloud
			// }
			// if region != "" {
			// 	jobCreateInfo["region"] = region
			// }
			// if instanceType != "" {
			// 	jobCreateInfo["instanceType"] = instanceType
			// }

			jobCreateInfoJSON, err := json.MarshalIndent(jobCreateInfo, "", "  ")
			if err != nil {
				log.Error(fmt.Sprintf("Failed to marshal job info to JSON: %v", err))
				return
			}
			log.Debug(string(jobCreateInfoJSON))

			var jobCreationRequestBody bytes.Buffer
			writer := multipart.NewWriter(&jobCreationRequestBody)
			for key, value := range jobCreateInfo {
				if err := writer.WriteField(key, value); err != nil {
					log.Error(fmt.Sprintf("Error writing field %s: %v", key, err))
					return
				}
			}

			// Create request
			req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/job/run/", acpURL), &jobCreationRequestBody)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Content-Type", writer.FormDataContentType())
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error sending request: %v", err))
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("Non-OK response: %s\n%s\n", resp.Status, string(body))
				return
			}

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

	// Add flags
	runCmd.Flags().String("setup", "", "Setup command to run on the cluster before the main command")
	runCmd.Flags().String("workdir", "", "Working directory for the task")
	runCmd.Flags().String("mount", "", "Directory to mount for output of your job")
	runCmd.Flags().String("cloud", "", "Cloud provider (AWS, GCP, Azure)")
	runCmd.Flags().String("instance_type", "", "Instance type to use if creating a cluster")
	runCmd.Flags().String("region", "", "Region to use if creating a cluster")
	runCmd.Flags().String("cluster", "", "Cluster ID of already-running cluster")
	runCmd.Flags().BoolP("clean", "c", false, "Clean up (shut down) whichever cluster we use when job finishes")
	runCmd.Flags().BoolP("force-create", "f", false, "If existing clusters are all already in-use, create a new cluster")

	return runCmd
}
