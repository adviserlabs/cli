package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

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
			//
			// - Find an available cluster or create a new one
			//
			// - Create a job on the cluster; the current request schema for that is as follows:
			//   {
			//     "cluster_id": "239",
			//     "cloud": "aws",
			//     "region": "us-west-2",
			//     "instance_type": "p3.2xlarge",
			//     "run_command": "python train.py",
			//     "work_dir": "/workdir",
			//     "aws_access_key_id": "AKIAXXXXXXXXXX",
			//     "aws_secret_access_key": "XXXXXXXXXXXXXXXX",
			//     "aws_session_token": "XXXXXXXXXXXXXXXX",
			//     "mount": "/data",
			//     "bucket_name": "my-bucket"
			//   }
			//
			// - Execute the job and monitor its progress
			//
			// - Update job status on completion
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
