package clusterutil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/adviserlabs/cli/pkg/acp"
	"github.com/adviserlabs/cli/pkg/config"
	"github.com/adviserlabs/cli/pkg/htmlutil"
	"github.com/adviserlabs/cli/pkg/logger"
	"github.com/adviserlabs/cli/pkg/requestid"
)

// ListClusters retrieves and optionally filters clusters for the current user.
// It can be called from other parts of the codebase.
func ListClusters(filter ClusterFilter) ([]map[string]any, error) {
	log := logger.GetLogger()

	// API endpoint to list clusters
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Helper function to fetch clusters from a specific endpoint
	fetchClustersFromEndpoint := func(endpoint string) ([]map[string]any, error) {
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating request: %v", err)
		}

		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
		requestid.AddToRequest(req)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("error fetching clusters: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				log.Info("You probably need to login again or sign up first.")
				log.Debug(fmt.Sprintf("4xx error: status=%d, response=%s", resp.StatusCode, string(body)))
			} else if resp.StatusCode >= 500 {
				log.Error(requestid.FormatError("An uncertain error occurred on the server, contact support@adviser.sh."))
				log.Debug(fmt.Sprintf("5xx error: status=%d, response=%s", resp.StatusCode, string(body)))
			} else {
				fmt.Printf("Non-OK response: %s\n%s\n", resp.Status, htmlutil.FormatResponseBody(body))
			}
			return nil, fmt.Errorf("Failed to retrieve clusters: status=%d, response=%s", resp.StatusCode, string(body))
		}

		// Parse the response
		var clusters []map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&clusters); err != nil {
			return nil, fmt.Errorf("error parsing response: %v", err)
		}
		return clusters, nil
	}

	var clusters []map[string]any

	if filter.OrganizationWide {
		// Fetch both user clusters and org clusters, then combine them
		userClustersURL := fmt.Sprintf("%s/api/v1/users/clusters/", backendURL)
		orgClustersURL := fmt.Sprintf("%s/api/v1/clusters/org?include_deleted=true", backendURL)

		// Fetch user clusters
		userClusters, err := fetchClustersFromEndpoint(userClustersURL)
		if err != nil {
			return nil, fmt.Errorf("error fetching user clusters: %v", err)
		}

		// Fetch org clusters
		orgClusters, err := fetchClustersFromEndpoint(orgClustersURL)
		if err != nil {
			return nil, fmt.Errorf("error fetching org clusters: %v", err)
		}

		// Combine both sets and deduplicate by cluster ID
		clusters = append(userClusters, orgClusters...)

		// Deduplicate clusters by ID
		seen := make(map[string]bool)
		deduplicatedClusters := make([]map[string]any, 0)
		for _, cluster := range clusters {
			if id, exists := cluster["id"]; exists {
				idStr := FormatClusterID(id)
				if !seen[idStr] {
					seen[idStr] = true
					deduplicatedClusters = append(deduplicatedClusters, cluster)
				}
			}
		}
		clusters = deduplicatedClusters
	} else {
		// Just fetch user clusters
		userClustersURL := fmt.Sprintf("%s/api/v1/users/clusters/", backendURL)
		var err error
		clusters, err = fetchClustersFromEndpoint(userClustersURL)
		if err != nil {
			return nil, err
		}
	}

	// Check if there are clusters
	if len(clusters) == 0 {
		return []map[string]any{}, nil
	}

	// Filter the clusters
	filteredClusters := make([]map[string]any, 0)
	for _, cluster := range clusters {
		// Filter by status
		status, exists := cluster["status"]
		if !exists {
			log.Debug("Field 'status' not returned by server for some clusters")
			continue
		}

		statusString := strings.ToLower(fmt.Sprintf("%v", status))

		if len(filter.StatusFilters) > 0 {
			// Explicit status filters provided - include only matching statuses
			statusMatch := false
			for _, statusFilter := range filter.StatusFilters {
				if strings.Contains(statusString, strings.ToLower(statusFilter)) {
					statusMatch = true
					break
				}
			}
			if !statusMatch {
				continue
			}
		} else if filter.ShowingAllStatuses {
			// --status=all was specified - show all clusters including deleted
			// No filtering needed
		} else {
			// Default behavior - exclude DELETED clusters
			if strings.Contains(statusString, "deleted") {
				continue
			}
		}

		// Apply instance type filter
		if filter.InstanceType != "" {
			instanceTypeVal, exists := cluster["instance_type"]
			if !exists {
				log.Debug("Field 'instance_type' not returned by server for some clusters")
				continue
			}
			if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", instanceTypeVal)), strings.ToLower(filter.InstanceType)) {
				continue
			}
		}

		// Apply num nodes filter
		if filter.NumNodes > 0 {
			numNodesVal, exists := cluster["num_nodes"]
			if !exists {
				log.Debug("Field 'num_nodes' not returned by server for some clusters")
				continue
			}

			// Try to convert to int for comparison
			var count int
			switch v := numNodesVal.(type) {
			case float64:
				count = int(v)
			case int:
				count = v
			case string:
				parsedCount, err := fmt.Sscanf(v, "%d", &count)
				if err != nil || parsedCount != 1 {
					log.Debug(fmt.Sprintf("Could not parse num_nodes value '%v' as integer", v))
					continue
				}
			default:
				log.Debug(fmt.Sprintf("Unexpected type for num_nodes: %T", numNodesVal))
				continue
			}

			if count < filter.NumNodes {
				continue
			}
		}

		// Apply region filter
		if filter.Region != "" {
			regionVal, exists := cluster["region"]
			if !exists {
				log.Debug("Field 'region' not returned by server for some clusters")
				continue
			}
			if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", regionVal)), strings.ToLower(filter.Region)) {
				continue
			}
		}

		// Apply cloud provider filter
		if filter.CloudProvider != "" {
			cloudVal, exists := cluster["cloud"]
			if !exists {
				log.Debug("Field 'cloud' not returned by server for some clusters")
				continue
			}
			if !strings.Contains(strings.ToLower(fmt.Sprintf("%v", cloudVal)), strings.ToLower(filter.CloudProvider)) {
				continue
			}
		}

		if len(filter.Stores) > 0 {
			storesVal, exists := cluster["stores"]
			if !exists {
				log.Debug("Field 'stores' not returned by server for some clusters")
				continue
			}

			stores, ok := storesVal.([]string)
			if !ok {
				log.Debug("Field 'stores' is not a []string")
				continue
			}

			m := make(map[string]struct{})
			for _, store := range stores {
				m[store] = struct{}{}
			}

			for _, store := range filter.Stores {
				if _, ok := m[store]; !ok {
					continue
				}
			}
		}

		// Add cluster to filtered results
		filteredClusters = append(filteredClusters, cluster)
	}

	return filteredClusters, nil
}

// DeleteCluster deletes a cluster by its ID
func DeleteCluster(clusterID string) error {
	log := logger.GetLogger()

	// Validate and extract cluster ID
	validatedClusterID, err := ValidateAndExtractClusterID(clusterID)
	if err != nil {
		return err
	}

	log.Debug(fmt.Sprintf("Will delete cluster with ID=%s", validatedClusterID))

	if err := acp.NewClient().DeleteAPIV1Cluster(validatedClusterID); err != nil {
		return fmt.Errorf("failed to delete cluster: %v", err)
	}

	log.Info("Cluster deleted successfully")

	return nil
}

// FormatClusterID formats a cluster ID from any type (float64, int, string) to a string
// without scientific notation. This is needed because JSON unmarshaling into map[string]any
// converts numbers to float64, which can be displayed in scientific notation for large values.
func FormatClusterID(id any) string {
	switch v := id.(type) {
	case float64:
		return fmt.Sprintf("%.0f", v)
	case int:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}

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
