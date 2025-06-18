package credentials

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// SaveCredentials saves a single credential field to ~/.adviser/config
func SaveCredentials(data, field string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	adviserDir := filepath.Join(homeDir, ".adviser")

	if _, err := os.Stat(adviserDir); os.IsNotExist(err) {
		err = os.MkdirAll(adviserDir, 0700)
		if err != nil {
			return err
		}
	}

	credentialsPath := filepath.Join(adviserDir, "config")

	credentials := make(map[string]string)

	// Read existing credentials if file exists
	if _, err := os.Stat(credentialsPath); !os.IsNotExist(err) {
		existingData, err := os.ReadFile(credentialsPath)
		if err == nil {
			_ = json.Unmarshal(existingData, &credentials)
		}
	}

	// Update the specified field
	credentials[field] = data

	// Write back to file
	jsonData, err := json.MarshalIndent(credentials, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(credentialsPath, jsonData, 0600)
}

// ClearCredentials removes the credentials file
func ClearCredentials() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	credentialsPath := filepath.Join(homeDir, ".adviser", "config")

	// Check if file exists before attempting to remove
	if _, err := os.Stat(credentialsPath); os.IsNotExist(err) {
		// File doesn't exist, nothing to clear
		return nil
	}

	return os.Remove(credentialsPath)
}
