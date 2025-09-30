package clusterutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/adviserlabs/cli/golang/pkg/uniqueid"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/htmlutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/richstreamer"
	"github.com/adviserlabs/cli/golang/utils/storageutil"
	"github.com/adviserlabs/cli/golang/utils/ziputil"
)

// CreateCluster creates a cluster with the given parameters and returns the cluster ID
func CreateCluster(cloud, region, instanceType, workDir, setup, storageSizeStr, nodeOSImageID, shortName string, stores []string, numNodes int) (string, error) {
	log := logger.GetLogger()

	// Get ACP URL
	acpURL := os.Getenv("ACP_URL")
	if acpURL == "" {
		acpURL = "https://acp.prod.adviser.sh"
	}

	// Handle workDir path expansion
	if workDir != "" && workDir[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("error getting homedir from os to fix ~ in %v", workDir)
		}
		workDir = filepath.Join(home, workDir[1:])
		absWorkDirPath, err := filepath.Abs(workDir)
		if err != nil {
			return "", fmt.Errorf("error getting absolute path from %v", workDir)
		}
		workDir = absWorkDirPath
	}

	// Create cluster using ACP
	var acpRequestBody bytes.Buffer
	writer := multipart.NewWriter(&acpRequestBody)

	// Handle empty setup command
	if setup == "" {
		setup = "echo 'Adviser Empty Cluster Setup'"
		log.Info("Cluster setup command cannot be blank. Using simple echo command which is quick and has no side-effects.")
	}

	// Add form fields
	acpRequestFields := map[string]string{
		"cloud":         cloud,
		"region":        region,
		"instance_type": instanceType,
		"work_dir":      workDir,
		"setup":         setup,
		"stores":        strings.Join(stores, ","),
		"num_nodes":     fmt.Sprintf("%d", numNodes),
	}

	// Add storage size if provided (in GiB)
	if storageSizeStr != "" {
		storageBytes, err := storageutil.ParseStorageSize(storageSizeStr)
		if err != nil {
			return "", fmt.Errorf("invalid storage size format: %v", err)
		}
		storageSizeGiB := storageBytes / (1024 * 1024 * 1024)
		acpRequestFields["storage_size_gib"] = fmt.Sprintf("%d", storageSizeGiB)
	}

	// Add short name if provided
	if shortName != "" {
		acpRequestFields["short_name"] = shortName
	}

	// Add image ID if provided
	if nodeOSImageID != "" {
		acpRequestFields["nodeos_image_id"] = nodeOSImageID
	}

	for key, value := range acpRequestFields {
		if err := writer.WriteField(key, value); err != nil {
			return "", fmt.Errorf("error writing field %s: %v", key, err)
		}
	}

	// Create zip file in temp directory for upload to ACP with unique name to avoid conflicts
	var tempDir string
	homeDir, err := os.UserHomeDir()
	if err == nil {
		homeTmpDir := filepath.Join(homeDir, "tmp")
		if _, err := os.Stat(homeTmpDir); err == nil {
			tempDir = homeTmpDir
		} else {
			tempDir = "/tmp"
		}
	} else {
		tempDir = "/tmp"
	}

	zipPath := filepath.Join(tempDir, fmt.Sprintf("Adviser-Cloudproxy-User-Workdir-%s.zip", uniqueid.Generate()))
	if err := ziputil.CreateZipFile(zipPath, workDir); err != nil {
		return "", fmt.Errorf("failed to create zipFile=%v for workDir=%v: %v", zipPath, workDir, err)
	}
	defer os.Remove(zipPath)

	// Add zip file
	zipFile, err := os.Open(zipPath)
	if err != nil {
		return "", fmt.Errorf("error opening zip file: %v", err)
	}
	defer zipFile.Close()

	part, err := writer.CreateFormFile("zip_file", zipPath)
	if err != nil {
		return "", fmt.Errorf("error creating form file: %v", err)
	}
	_, err = io.Copy(part, zipFile)
	if err != nil {
		return "", fmt.Errorf("error copying zip file: %v", err)
	}
	writer.Close()

	// Create request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/cluster/create/", acpURL), &acpRequestBody)
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
	requestid.AddToRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create cluster: status=%d, response=%s", resp.StatusCode, string(body))
	}

	log.Info("Creating cluster...")

	// Stream response
	clusterID := ""
	jobResult := richstreamer.StreamRealtime(resp.Body, clusterID)
	if jobResult.Error != nil {
		return "", fmt.Errorf("cluster creation failed: %v", jobResult.Error)
	}

	// Use the cluster ID extracted from the stream
	if jobResult.ClusterID != "" {
		log.Info(fmt.Sprintf("Cluster created with ID: %s", jobResult.ClusterID))
		return jobResult.ClusterID, nil
	}

	return "", fmt.Errorf("could not identify newly created cluster from stream")
}

// ListClusters retrieves and optionally filters clusters for the current user.
// It can be called from other parts of the codebase.
func ListClusters(filter ClusterFilter) ([]map[string]interface{}, error) {
	log := logger.GetLogger()

	// Validate user credentials
	if err := config.ValidateCredentials(); err != nil {
		return nil, fmt.Errorf("please log in to list clusters: %w", err)
	}

	// API endpoint to list clusters
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Helper function to fetch clusters from a specific endpoint
	fetchClustersFromEndpoint := func(endpoint string) ([]map[string]interface{}, error) {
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
		var clusters []map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&clusters); err != nil {
			return nil, fmt.Errorf("error parsing response: %v", err)
		}
		return clusters, nil
	}

	var clusters []map[string]interface{}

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
		deduplicatedClusters := make([]map[string]interface{}, 0)
		for _, cluster := range clusters {
			if id, exists := cluster["id"]; exists {
				idStr := fmt.Sprintf("%v", id)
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
		return []map[string]interface{}{}, nil
	}

	// Filter the clusters
	filteredClusters := make([]map[string]interface{}, 0)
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
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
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
	if strings.ToUpper(os.Getenv("LOG_LEVEL")) == "DEBUG" {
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
