package cluster

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/timeutil"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List clusters",
		Long:  "List all clusters, optionally including deleted/used ones, with filtering options",
		Run:   list,
	}

	cmd.Flags().String("status", "", "Filter clusters by status (comma-separated list for multiple statuses, eg 'ready,down', or 'all' to show all statuses)")
	cmd.Flags().String("instance-type", "", "Filter clusters by instance type (substring match)")
	cmd.Flags().Int("instance-count", 0, "Filter clusters by minimum instance count")
	cmd.Flags().String("region", "", "Filter clusters by region (substring match)")
	cmd.Flags().String("cloud", "", "Filter clusters by cloud provider (substring match)")
	cmd.Flags().String("output", "table", "Output format: table, json, or csv (default: table)")
	cmd.Flags().Bool("org", false, "List all clusters in your organization instead of just your own")

	return cmd
}

func list(cmd *cobra.Command, args []string) {
	log := logger.GetLogger()

	// Get the flags
	instanceType, _ := cmd.Flags().GetString("instance-type")
	instanceCount, _ := cmd.Flags().GetInt("instance-count")
	region, _ := cmd.Flags().GetString("region")
	cloudRaw, _ := cmd.Flags().GetString("cloud")
	outputFormat, _ := cmd.Flags().GetString("output")
	organizationWide, _ := cmd.Flags().GetBool("org")

	// Only normalize cloud provider if explicitly provided
	var cloudProvider string
	if cloudRaw != "" {
		cloudProvider = cloudutil.NormalizeCloudProvider(cloudRaw)
	}

	statusFilter, _ := cmd.Flags().GetString("status")

	// Parse status filter into a slice if provided
	var statusFilters []string
	var showingDefaultFilter bool
	var showingAllStatuses bool
	if statusFilter != "" {
		// Check for special "all" value
		if strings.ToLower(statusFilter) == "all" || strings.ToLower(statusFilter) == "any" {
			// Show all statuses including deleted
			statusFilters = []string{}
			showingAllStatuses = true
		} else {
			statusFilters = strings.Split(statusFilter, ",")
			// Trim spaces from each status
			for i := range statusFilters {
				statusFilters[i] = strings.TrimSpace(statusFilters[i])
			}
		}
	} else {
		// Default to showing all clusters except DELETED
		statusFilters = []string{} // Empty means show all except excluded ones
		showingDefaultFilter = true
	}

	filter := clusterutil.ClusterFilter{
		StatusFilters:      statusFilters,
		InstanceType:       instanceType,
		InstanceCount:      instanceCount,
		Region:             region,
		CloudProvider:      cloudProvider,
		OutputFormat:       outputFormat,
		ShowingAllStatuses: showingAllStatuses,
		OrganizationWide:   organizationWide,
	}

	// Get filtered clusters
	clusters, err := clusterutil.ListClusters(filter)
	if err != nil {
		log.Error(requestid.FormatError(err.Error()))
		return
	}

	// If no clusters returned and not using --org flag, try organization-wide listing
	if len(clusters) == 0 && !organizationWide {
		log.Warning(requestid.FormatWarning("You do not have any clusters. Listing all clusters in your organization."))

		// Retry with organization-wide flag
		filter.OrganizationWide = true
		clusters, err = clusterutil.ListClusters(filter)
		if err != nil {
			log.Error(requestid.FormatError(err.Error()))
			return
		}
	}

	// Render the output in the requested format
	renderClusterOutput(clusters, outputFormat, showingDefaultFilter)
}

// renderClusterOutput renders the clusters list in the specified format
func renderClusterOutput(clusters []map[string]interface{}, format string, showingDefaultFilter bool) {
	log := logger.GetLogger()

	if len(clusters) == 0 {
		if showingDefaultFilter {
			log.Info("No clusters found (excluding DELETED clusters). To see all including deleted, pass --status=all.")
		} else {
			log.Info("No clusters matched your filter criteria. Try modifying your filters or pass --status=all to see all clusters.")
		}
		return
	}

	switch strings.ToLower(format) {
	case "json":
		// Convert to JSON and print
		jsonOutput, err := json.MarshalIndent(clusters, "", "  ")
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Error converting to JSON: %v", err)))
			return
		}
		fmt.Println(string(jsonOutput))

	case "csv":
		// Print as CSV
		fmt.Println("ID,CLUSTER NAME,SHORT NAME,STATUS,CLOUD,INSTANCE_TYPE,NODES,REGION,UPTIME")
		for _, cluster := range clusters {
			// Get values with safe fallbacks
			regionVal := "N/A"
			if val, exists := cluster["region"]; exists {
				regionVal = fmt.Sprintf("%v", val)
			}

			instanceCountVal := "N/A"
			if val, exists := cluster["instance_count"]; exists {
				instanceCountVal = fmt.Sprintf("%v", val)
			}

			shortNameVal := "None"
			if val, exists := cluster["short_name"]; exists && val != nil && fmt.Sprintf("%v", val) != "" {
				shortNameVal = fmt.Sprintf("%v", val)
			}

			// Calculate uptime
			uptimeVal := timeutil.CalculateDuration(cluster["created_at"], cluster["deleted_at"])

			fmt.Printf("%v,%v,%v,%v,%v,%v,%v,%v,%v\n",
				cluster["id"],
				cluster["name"],
				shortNameVal,
				cluster["status"],
				cluster["cloud"],
				cluster["instance_type"],
				instanceCountVal,
				regionVal,
				uptimeVal)
		}

	default: // "table" or any other unrecognized format
		// Create a table for output
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"ID", "CLUSTER NAME", "SHORT NAME", "STATUS", "CLOUD", "INSTANCE_TYPE", "NODES", "REGION", "UPTIME"})
		table.SetBorder(false)
		table.SetCenterSeparator("---")
		table.SetColumnSeparator(" | ")
		table.SetHeaderLine(true)
		table.SetRowLine(false)

		// Populate the table with filtered results
		for _, cluster := range clusters {
			// Get values with safe fallbacks for table display
			regionVal := "N/A"
			if val, exists := cluster["region"]; exists {
				regionVal = fmt.Sprintf("%v", val)
			}

			instanceCountVal := "N/A"
			if val, exists := cluster["instance_count"]; exists {
				instanceCountVal = fmt.Sprintf("%v", val)
			}

			shortNameVal := "None"
			if val, exists := cluster["short_name"]; exists && val != nil && fmt.Sprintf("%v", val) != "" {
				shortNameVal = fmt.Sprintf("%v", val)
			}

			// Calculate uptime
			uptimeVal := timeutil.CalculateDuration(cluster["created_at"], cluster["deleted_at"])

			table.Append([]string{
				fmt.Sprintf("%v", cluster["id"]),
				fmt.Sprintf("%v", cluster["name"]),
				shortNameVal,
				fmt.Sprintf("%v", cluster["status"]),
				fmt.Sprintf("%v", cluster["cloud"]),
				fmt.Sprintf("%v", cluster["instance_type"]),
				instanceCountVal,
				regionVal,
				uptimeVal,
			})
		}

		// Show info message about default filtering if applicable
		if showingDefaultFilter {
			log.Info("No cluster statuses specified: all clusters shown except DELETED. Pass --status=all to see any/all statuses.\n")
		}

		table.Render()
	}
}
