package job

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/timeutil"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all jobs",
		Args:  cobra.NoArgs,
		Run:   list,
	}

	cmd.Flags().String("status", "", "Filter jobs by status ('all' or 'any' to show all statuses)")
	cmd.Flags().String("cluster", "", "Filter jobs by cluster name (substring match)")
	cmd.Flags().String("region", "", "Filter jobs by region (substring match)")
	cmd.Flags().Bool("timestamps", false, "Show raw timestamps instead of relative time")
	cmd.Flags().StringP("timezone", "z", "", "Timezone offset for timestamps (e.g., '+02:30', '-06:00'). Defaults to local timezone if flag is used without value")
	cmd.Flags().String("since", "", "Show jobs from this far back (e.g., '8h30m', '1d16h', '2 days 18 hours'). Defaults to 24h if not specified")
	// Make timezone flag optional by allowing it to be called without a value (defaults to local)
	cmd.Flags().Lookup("timezone").NoOptDefVal = "local"

	return cmd
}

func list(cmd *cobra.Command, args []string) {
	log := logger.GetLogger()

	// Get backend URL from environment or use default
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Get the since filter flag value
	sinceFilter, _ := cmd.Flags().GetString("since")

	// Parse the since duration and calculate cutoff time first
	sinceDuration, err := parseSinceTimeString(sinceFilter)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Invalid --since format: %v", err)))
		return
	}

	// Calculate the cutoff time and format as UTC timestamp
	cutoffTime := time.Now().UTC().Add(-sinceDuration)
	sinceTimestamp := cutoffTime.Format("2006-01-02T15:04:05.000Z")

	// Create request
	req, err := http.NewRequest("GET", backendURL+"/api/v1/users/jobs/", nil)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to create request: %v", err)))
		return
	}

	// Add since parameter to the API call
	q := req.URL.Query()
	q.Add("since", sinceTimestamp)
	req.URL.RawQuery = q.Encode()

	log.Debug(fmt.Sprintf("API request with since parameter: %s (translated to %s)", sinceFilter, sinceTimestamp))

	// Add authorization header
	req.Header.Add("Authorization", "Bearer "+config.GetString(config.AccessToken))
	requestid.AddToRequest(req)

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to list jobs: %v", err)))
		return
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		log.Error(requestid.FormatError("Failed to list jobs. You may need to login again."))
		return
	}

	// Read and parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to read response: %v", err)))
		return
	}

	var jobs []Job
	err = json.Unmarshal(body, &jobs)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse response: %v", err)))
		return
	}

	// Display jobs, filter by status and other criteria
	statusFilter, _ := cmd.Flags().GetString("status")
	clusterFilter, _ := cmd.Flags().GetString("cluster")
	regionFilter, _ := cmd.Flags().GetString("region")
	useTimestamps, _ := cmd.Flags().GetBool("timestamps")
	timezoneOffset, _ := cmd.Flags().GetString("timezone")

	// If timezone flag was used without a value, it gets "local" from NoOptDefVal
	if timezoneOffset == "local" {
		timezoneOffset = ""
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Job ID", "Status", "Region", "Cluster", "Created At", "Duration"})
	table.SetBorder(false)
	table.SetCenterSeparator("---")
	table.SetColumnSeparator(" | ")
	table.SetHeaderLine(true)
	table.SetRowLine(false)

	// Determine which jobs to show based on status filter
	var showAllJobs bool
	var statusFilterActive bool
	if statusFilter != "" {
		statusFilterActive = true
		showAllJobs = (strings.ToLower(statusFilter) == "all" || strings.ToLower(statusFilter) == "any")
	} else {
		// Default: show all jobs when no status filter is provided
		showAllJobs = true
		statusFilterActive = false
	}

	// Populate the table
	hasRows := false
	for _, job := range jobs {
		// Apply status filtering if a specific status filter is provided
		if statusFilterActive && !showAllJobs {
			if !strings.Contains(strings.ToLower(job.Status), strings.ToLower(statusFilter)) {
				continue
			}
		}

		// Apply cluster name filtering
		if clusterFilter != "" {
			if !strings.Contains(strings.ToLower(job.ClusterName), strings.ToLower(clusterFilter)) {
				continue
			}
		}

		// Apply region filtering
		if regionFilter != "" {
			if !strings.Contains(strings.ToLower(job.Region), strings.ToLower(regionFilter)) {
				continue
			}
		}

		// Calculate job duration
		duration := timeutil.CalculateDuration(job.CreatedAt, job.CompletedAt)

		table.Append([]string{
			fmt.Sprintf("%v", job.ID),
			fmt.Sprintf("%v", job.Status),
			fmt.Sprintf("%v", job.Region),
			fmt.Sprintf("%v", job.ClusterName),
			formatTimestamp(job.CreatedAt, !useTimestamps, timezoneOffset),
			duration,
		})
		hasRows = true
	}

	// Display the table if there are rows
	if !hasRows {
		if statusFilterActive {
			log.Info("No jobs matched your filter criteria.")
		} else {
			log.Info("No jobs found.")
		}
	} else {
		// Build descriptive message based on filters
		var filterParts []string

		if statusFilterActive && !showAllJobs {
			filterParts = append(filterParts, fmt.Sprintf("status has '%s'", statusFilter))
		}

		if clusterFilter != "" {
			filterParts = append(filterParts, fmt.Sprintf("cluster has '%s'", clusterFilter))
		}

		if regionFilter != "" {
			filterParts = append(filterParts, fmt.Sprintf("region has '%s'", regionFilter))
		}

		if sinceFilter != "" {
			filterParts = append(filterParts, fmt.Sprintf("since %s ago", sinceFilter))
		} else {
			filterParts = append(filterParts, "since 24h ago")
		}

		var message string
		if len(filterParts) > 0 {
			message = fmt.Sprintf("Jobs (%s):", strings.Join(filterParts, ", "))
		} else {
			message = "Here is your jobs list:"
		}

		log.Info(message)
		table.Render()
	}
}
