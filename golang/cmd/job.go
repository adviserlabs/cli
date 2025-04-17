package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/logger"
)

type Job struct {
	ID        int `json:"id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func NewJobCmd() *cobra.Command {
	log := logger.GetLogger()

	jobCmd := &cobra.Command{
		Use:   "job",
		Short: "Commands related to jobs",
		Long:  "Commands for listing and downloading jobs",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	// list subcommand (renamed from "ls" to "list")
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List jobs",
		Long:  "List all jobs",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running job list command")

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials:", err))
				return
			}
			if creds == nil || creds["accessToken"] == "" {
				log.Error("Please log in to list jobs")
				return
			}

			// Get backend URL from environment or use default
			backendURL := os.Getenv("BACKEND_URL")
			if backendURL == "" {
				backendURL = "https://api.adviser.sh"
			}

			// Create request
			req, err := http.NewRequest("GET", backendURL+"/api/v1/users/jobs", nil)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to create request:", err))
				return
			}

			// Add authorization header
			req.Header.Add("Authorization", "Bearer "+creds["accessToken"])

			// Send request
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to list jobs:", err))
				return
			}
			defer resp.Body.Close()

			// Check status code
			if resp.StatusCode != http.StatusOK {
				log.Error("Failed to list jobs")
				if resp.StatusCode == http.StatusUnauthorized {
					log.Error("Please log in to list jobs")
				}
				return
			}

			// Read and parse response
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to read response:", err))
				return
			}

			var jobs []Job
			err = json.Unmarshal(body, &jobs)
			if err != nil {
				log.Error(fmt.Sprintf("Failed to parse response:", err))
				return
			}

			// Display jobs, include all if --include-all
			includeAll, _ := cmd.Flags().GetBool("include-all")

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"Job ID", "Status", "Created At"})
			table.SetBorder(false)

			// Populate the table
			hasRows := false
			for _, job := range jobs {
				if !includeAll && (job.Status == "COMPLETED" || job.Status == "FAILED") {
					continue
				}
				table.Append([]string{
					fmt.Sprintf("%v", job.ID),
					fmt.Sprintf("%v", job.Status),
					fmt.Sprintf("%v", job.CreatedAt),
				})
				hasRows = true
			}

			// Display the table if there are rows
			if !hasRows {
				log.Info("You have no jobs outstanding. To see all, including failed and completed, pass --include-all.")
			} else {
				log.Info("These are the current jobs:")
				table.Render()
			}

		},
	}

	// download subcommand
	downloadCmd := &cobra.Command{
		Use:   "download",
		Short: "Download job results",
		Long:  "Download results from a completed job",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running job download command")
			fmt.Println("[TODO] This command would download job results")
			// TODO: This would implement the functionality from commands/job_commands/download.py
			// - Validate user credentials
			// - Check if the job exists and is completed
			// - Download the job results from the cloud storage
			// - Save the results to the local filesystem
		},
	}

	// Add flags
	listCmd.Flags().Bool("include-all", false, "Include completed or failed jobs")
	downloadCmd.Flags().String("id", "", "Job ID to download")
	downloadCmd.Flags().String("output", "", "Output directory for downloaded files")
	_ = downloadCmd.MarkFlagRequired("id")

	// Add all subcommands to the job command
	jobCmd.AddCommand(listCmd)
	jobCmd.AddCommand(downloadCmd)

	return jobCmd
}
