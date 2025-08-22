package envutil

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// UpdateEnvValue updates or adds a key-value pair in the .env file
func UpdateEnvValue(key, value string) error {
	envFile := ".env"

	// Read existing content
	var lines []string
	if file, err := os.Open(envFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}

	// Look for existing key and update it, or track if we need to add it
	keyFound := false
	keyPrefix := key + "="

	for i, line := range lines {
		if strings.HasPrefix(line, keyPrefix) {
			lines[i] = fmt.Sprintf("%s=%s", key, value)
			keyFound = true
			break
		}
	}

	// If key wasn't found, add it
	if !keyFound {
		lines = append(lines, fmt.Sprintf("%s=%s", key, value))
	}

	// Write back to file
	file, err := os.Create(envFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range lines {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}

// GetEnvValue gets a value from the .env file
func GetEnvValue(key string) string {
	return os.Getenv(key)
}

// GetEnvValueFromFile reads a value directly from the .env file (bypasses cached env vars)
func GetEnvValueFromFile(key string) string {
	envFile := ".env"

	file, err := os.Open(envFile)
	if err != nil {
		return ""
	}
	defer file.Close()

	keyPrefix := key + "="
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, keyPrefix) {
			// Extract the value after the "="
			if len(line) > len(keyPrefix) {
				return line[len(keyPrefix):]
			}
			return ""
		}
	}

	return ""
}

// getAdviserDir returns the path to ~/.adviser/ directory
func getAdviserDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	adviserDir := filepath.Join(homeDir, ".adviser")

	// Ensure the directory exists
	if _, err := os.Stat(adviserDir); os.IsNotExist(err) {
		err = os.MkdirAll(adviserDir, 0700)
		if err != nil {
			return "", err
		}
	}

	return adviserDir, nil
}

// UpdateClusterValue updates or adds a key-value pair in a cluster-specific file (~/.adviser/adviser-cluster-nnn)
func UpdateClusterValue(clusterID, key, value string) error {
	adviserDir, err := getAdviserDir()
	if err != nil {
		return err
	}

	clusterFile := filepath.Join(adviserDir, fmt.Sprintf("adviser-cluster-%s", clusterID))

	// Read existing content
	var lines []string
	if file, err := os.Open(clusterFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}

	// Look for existing key and update it, or track if we need to add it
	keyFound := false
	keyPrefix := key + "="

	for i, line := range lines {
		if strings.HasPrefix(line, keyPrefix) {
			lines[i] = fmt.Sprintf("%s=%s", key, value)
			keyFound = true
			break
		}
	}

	// If key wasn't found, add it
	if !keyFound {
		lines = append(lines, fmt.Sprintf("%s=%s", key, value))
	}

	// Write back to file
	file, err := os.Create(clusterFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range lines {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}

// GetClusterValueFromFile reads a value directly from a cluster-specific file (~/.adviser/adviser-cluster-nnn)
func GetClusterValueFromFile(clusterID, key string) string {
	adviserDir, err := getAdviserDir()
	if err != nil {
		return ""
	}

	clusterFile := filepath.Join(adviserDir, fmt.Sprintf("adviser-cluster-%s", clusterID))

	file, err := os.Open(clusterFile)
	if err != nil {
		return ""
	}
	defer file.Close()

	keyPrefix := key + "="
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, keyPrefix) {
			// Extract the value after the "="
			if len(line) > len(keyPrefix) {
				return line[len(keyPrefix):]
			}
			return ""
		}
	}

	return ""
}

// RemoveClusterValue removes a key from a cluster-specific file (~/.adviser/adviser-cluster-nnn)
func RemoveClusterValue(clusterID, key string) error {
	adviserDir, err := getAdviserDir()
	if err != nil {
		return err
	}

	clusterFile := filepath.Join(adviserDir, fmt.Sprintf("adviser-cluster-%s", clusterID))

	// Read existing content
	var lines []string
	if file, err := os.Open(clusterFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	} else {
		// File doesn't exist, nothing to remove
		return nil
	}

	// Filter out the key we want to remove
	keyPrefix := key + "="
	var filteredLines []string

	for _, line := range lines {
		if !strings.HasPrefix(line, keyPrefix) {
			filteredLines = append(filteredLines, line)
		}
	}

	// Write back to file
	file, err := os.Create(clusterFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range filteredLines {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}

// RemoveClusterFile removes the entire cluster-specific file (~/.adviser/adviser-cluster-nnn)
func RemoveClusterFile(clusterID string) error {
	adviserDir, err := getAdviserDir()
	if err != nil {
		return err
	}

	clusterFile := filepath.Join(adviserDir, fmt.Sprintf("adviser-cluster-%s", clusterID))
	return os.Remove(clusterFile)
}

// GetClusterProgressVariables returns all job progress variables for a cluster from its file
func GetClusterProgressVariables(clusterID string) (map[string]string, error) {
	adviserDir, err := getAdviserDir()
	if err != nil {
		return nil, err
	}

	clusterFile := filepath.Join(adviserDir, fmt.Sprintf("adviser-cluster-%s", clusterID))

	file, err := os.Open(clusterFile)
	if err != nil {
		// File doesn't exist, return empty map
		return make(map[string]string), nil
	}
	defer file.Close()

	variables := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				variables[parts[0]] = parts[1]
			}
		}
	}

	return variables, nil
}

// RemoveEnvValue removes a key from the .env file
func RemoveEnvValue(key string) error {
	envFile := ".env"

	// Read existing content
	var lines []string
	if file, err := os.Open(envFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	} else {
		// File doesn't exist, nothing to remove
		return nil
	}

	// Filter out the key we want to remove
	keyPrefix := key + "="
	var filteredLines []string

	for _, line := range lines {
		if !strings.HasPrefix(line, keyPrefix) {
			filteredLines = append(filteredLines, line)
		}
	}

	// Write back to file
	file, err := os.Create(envFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range filteredLines {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
