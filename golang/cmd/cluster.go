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

	// Create subcommand - This will use the Adviser CloudProxy (ACP) server at ACP_URL=acp.adviser.sh
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a cluster",
		Long:  "Create a new cluster by ID",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster create command")

			// Validate user credentials
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to create clusters: " + errMsg)
				return
			}

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}
			accessToken := creds["accessToken"]
			log.Debug(accessToken)

			// API endpoint to create clusters
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.adviser.sh"
			}
			fmt.Printf("[TODO] This command would create a new cluster using %s", backendURL)
			// TODO: This would implement the functionality from commands/cluster_commands/create.py
			// - Validate user credentials
			// - Create a new cluster on the specified cloud provider
			// - Register the cluster with the backend API
		},
	}

	// Delete subcommand - This will use the Adviser CloudProxy (ACP) server at ACP_URL=acp.adviser.sh
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a cluster",
		Long:  "Delete a cluster by ID",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cluster delete command")

			// Validate user credentials
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to delete clusters: " + errMsg)
				return
			}

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}
			accessToken := creds["accessToken"]
			log.Debug(accessToken)

			// API endpoint to delete clusters
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.adviser.sh"
			}
			fmt.Printf("[TODO] This command would delete a cluster using %s", backendURL)
			// TODO: This would implement the functionality from commands/cluster_commands/delete.py
			// - Validate user credentials
			// - Delete the cluster through the cloud provider API
			// - Update the cluster status in the backend API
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

			// Validate user credentials
			isValid, errMsg := credentials.ValidateCredentials()
			if !isValid {
				log.Error("Please log in to list clusters: " + errMsg)
				return
			}

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to load credentials: %v", err))
				return
			}
			accessToken := creds["accessToken"]

			// API endpoint to list clusters
			backendURL := os.Getenv("BACKEND_URL")
			if backendURL == "" {
				backendURL = "https://api.adviser.sh"
			}
			listClustersURL := fmt.Sprintf("%s/api/v1/users/clusters", backendURL)

			// Fetch the clusters from backend
			client := &http.Client{}
			req, err := http.NewRequest("GET", listClustersURL, nil)
			if err != nil {
				log.Error(fmt.Sprintf("Error creating request: %v", err))
				return
			}
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

			resp, err := client.Do(req)
			if err != nil {
				log.Error(fmt.Sprintf("Error fetching clusters: %v", err))
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(fmt.Sprintf("Failed to retrieve clusters: status=%d, response=%s",
					resp.StatusCode, string(body)))
				return
			}

			// Parse the response
			var clusters []map[string]interface{}
			if err := json.NewDecoder(resp.Body).Decode(&clusters); err != nil {
				log.Error(fmt.Sprintf("Error parsing response: %v", err))
				return
			}

			// Check if there are clusters
			if len(clusters) == 0 {
				log.Info("No clusters found.")
				return
			}

			// Get the include-all flag
			includeAll, _ := cmd.Flags().GetBool("include-all")

			// Create a table for output
			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"ID", "CLUSTER NAME", "STATUS", "CLOUD", "INSTANCE_TYPE"})
			table.SetBorder(false)

			// Populate the table
			hasRows := false
			for _, cluster := range clusters {
				// Skip deleted or failed clusters unless include-all flag is set
				status := cluster["status"].(string)
				if !includeAll && (status == "DELETED" || status == "FAILED") {
					continue
				}

				table.Append([]string{
					fmt.Sprintf("%v", cluster["id"]),
					fmt.Sprintf("%v", cluster["name"]),
					status,
					fmt.Sprintf("%v", cluster["cloud"]),
					fmt.Sprintf("%v", cluster["instance_type"]),
				})
				hasRows = true
			}

			// Display the table if there are rows
			if !hasRows {
				log.Info("All clusters are deleted, failed, or otherwise not available. To see them, pass --include-all argument.")
			} else {
				table.Render()
			}
		},
	}

	// Add flags
	listCmd.Flags().Bool("include-all", false, "Include deleted or unavailable clusters")

	// Add flags
	deleteCmd.Flags().String("id", "", "Cluster ID to delete")
	_ = deleteCmd.MarkFlagRequired("id")

	// Add all subcommands to the cluster command
	clusterCmd.AddCommand(createCmd)
	clusterCmd.AddCommand(listCmd)
	clusterCmd.AddCommand(deleteCmd)

	return clusterCmd
}
