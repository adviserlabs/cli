package clusterutil

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

// validateAndExtractClusterID extracts numeric cluster ID from input and validates it
func ValidateAndExtractClusterID(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("cluster ID cannot be empty")
	}

	// Strip non-numeric characters from before the end of the string
	matches := regexp.MustCompile(`[0-9]+$`).FindStringSubmatch(input)
	if len(matches) == 0 {
		return "", fmt.Errorf("no numeric cluster ID found in: %s", input)
	}
	clusterID := matches[0]

	// Check if the resulting string is numeric
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(clusterID) {
		return "", fmt.Errorf("invalid cluster ID: %s", clusterID)
	}

	return clusterID, nil
}

// DeleteCluster deletes a cluster by its ID
func DeleteCluster(clusterID string) error {
	log := logger.GetLogger()

	// Load credentials
	creds, err := credentials.LoadCredentials()
	if err != nil {
		return fmt.Errorf("failed to load credentials: %v", err)
	}

	// API endpoint to delete clusters
	acpURL := os.Getenv("ACP_URL")
	if acpURL == "" {
		acpURL = "https://acp.prod.adviser.sh"
	}

	// Validate and extract cluster ID
	validatedClusterID, err := ValidateAndExtractClusterID(clusterID)
	if err != nil {
		return err
	}

	log.Debug(fmt.Sprintf("Will delete cluster with ID=%s", validatedClusterID))

	// Delete cluster using ACP
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/api/v1/cluster/delete/%s/", acpURL, validatedClusterID), nil)
	if err != nil {
		return fmt.Errorf("error creating delete request: %v", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
	req.Header.Set("Content-Type", "application/json")
	requestid.AddToRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending delete request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == 403 {
			return fmt.Errorf("failed to delete cluster: authentication error, you may need to login again")
		}
		return fmt.Errorf("failed to delete cluster: status=%d, response=%s", resp.StatusCode, string(body))
	}

	log.Info(fmt.Sprintf("Deleting cluster with ID=%s", validatedClusterID))

	// Check if debug mode is enabled by checking LOG_LEVEL environment variable
	isDebugMode := os.Getenv("LOG_LEVEL") == "DEBUG"
	if isDebugMode {
		// Stream response with rich formatting in real-time (like cluster create)
		log.Debug("About to call real-time rich streamer for cluster delete")
		jobResult := richstreamer.StreamRealtime(resp.Body)
		if jobResult.Error != nil {
			return fmt.Errorf("cluster deletion failed: %v", jobResult.Error)
		}
		log.Debug("Real-time rich streamer completed for cluster delete")
	} else {
		// Default behavior - just consume the response body and show simple message
		_, _ = io.Copy(io.Discard, resp.Body)
		log.Info("Cluster deleted successfully")
	}

	return nil
}
