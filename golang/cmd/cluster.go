package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/logger"
)

func NewClusterCmd() *cobra.Command {
	log := logger.GetLogger()

	clusterCmd := &cobra.Command{
		Use:   "cluster",
		Short: "Commands related to clusters",
		Long:  "Commands for creating, listing, and deleting clusters",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	// Create subcommand - This will use the Adviser CloudProxy (ACP) server
	// Use API_SERVER=acp.adviser.sh
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a cluster",
		Long:  "Create a new cluster by ID",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster create command")
			fmt.Println("[TODO] This command would create a new cluster")
			// TODO: This would implement the functionality from commands/cluster_commands/create.py
			// - Validate user credentials
			// - Create a new cluster on the specified cloud provider
			// - Register the cluster with the backend API
		},
	}

	// List subcommand - This will use the Adviser Legacy Backend server
	// Use API_SERVER=api.adviser.sh
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List clusters",
		Long:  "List all clusters, optionally including deleted/used ones",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster list command")
			fmt.Println("[TODO] This command would list all clusters")
			// TODO: This would implement the functionality from commands/cluster_commands/list.py
			// - Validate user credentials
			// - Fetch the list of clusters from the backend API
			// - Display the clusters in a formatted table
		},
	}

	// Delete subcommand - This will use the Adviser CloudProxy (ACP) server
	// Use API_SERVER=acp.adviser.sh
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a cluster",
		Long:  "Delete a cluster by ID",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster delete command")
			fmt.Println("[TODO] This command would delete a cluster")
			// TODO: This would implement the functionality from commands/cluster_commands/delete.py
			// - Validate user credentials
			// - Delete the cluster through the cloud provider API
			// - Update the cluster status in the backend API
		},
	}

	// Add flags
	deleteCmd.Flags().String("id", "", "Cluster ID to delete")
	_ = deleteCmd.MarkFlagRequired("id")

	// Add all subcommands to the cluster command
	clusterCmd.AddCommand(createCmd)
	clusterCmd.AddCommand(listCmd)
	clusterCmd.AddCommand(deleteCmd)

	return clusterCmd
}
