package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/logger"
)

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

	// ls subcommand
	lsCmd := &cobra.Command{
		Use:   "ls",
		Short: "List jobs",
		Long:  "List all jobs",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running job ls command")
			fmt.Println("[TODO] This command would list all jobs")
			// TODO: This would implement the functionality from commands/job_commands/ls.py
			// - Validate user credentials
			// - Fetch the list of jobs from the backend API
			// - Display the jobs in a formatted table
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
	downloadCmd.Flags().String("id", "", "Job ID to download")
	downloadCmd.Flags().String("output", "", "Output directory for downloaded files")
	_ = downloadCmd.MarkFlagRequired("id")

	// Add all subcommands to the job command
	jobCmd.AddCommand(lsCmd)
	jobCmd.AddCommand(downloadCmd)

	return jobCmd
}
