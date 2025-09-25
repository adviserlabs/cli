package cluster

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status --id=N STATUS",
		Short: "Update cluster status (PENDING, INUSE, DELETED, READY)",
		Long:  "Update the status of a cluster.\n\nSuggested statuses: PENDING, INUSE, DELETED, READY\n\nExample: adviser cluster status --id=1234 READY",
		Args:  cobra.ExactArgs(1),
		Run:   status,
	}

	cmd.Flags().String("id", "", "Cluster ID to update")

	_ = cmd.MarkFlagRequired("id")

	return cmd
}

func status(cmd *cobra.Command, args []string) {
	log := logger.GetLogger()

	log.Debug("Running cluster status command")

	// Get cluster ID from flag
	clusterIDRaw, err := cmd.Flags().GetString("id")
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Error getting cluster ID: %v", err)))
		return
	}

	clusterID, err := clusterutil.ValidateAndExtractClusterID(clusterIDRaw)
	if err != nil {
		log.Error(requestid.FormatError(err.Error()))
		return
	}

	// Get status from first argument and convert to uppercase
	status := strings.ToUpper(args[0])

	// API endpoint
	acpURL := os.Getenv("ACP_URL")
	if acpURL == "" {
		acpURL = "https://acp.prod.adviser.sh"
	}

	// Create request body
	requestBody := map[string]string{
		"status": status,
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Error marshaling request body: %v", err)))
		return
	}

	// Create and send request
	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/api/v1/clusters/%s/status/", acpURL, clusterID), bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Error creating request: %v", err)))
		return
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
	req.Header.Set("Content-Type", "application/json")
	requestid.AddToRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Error sending request: %v", err)))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to update cluster status: status=%d, response=%s",
			resp.StatusCode, string(body))))
		if resp.StatusCode == 403 {
			log.Error(requestid.FormatError("You probably need to login again."))
		}
		return
	}

	log.Info(fmt.Sprintf("Cluster %s status updated to %s", clusterID, status))
}
