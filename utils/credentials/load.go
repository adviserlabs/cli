package credentials

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// LoadCredentials loads credentials from ~/.adviser/config
func LoadCredentials() (map[string]string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	credentialsPath := filepath.Join(homeDir, ".adviser", "config")

	if _, err := os.Stat(credentialsPath); os.IsNotExist(err) {
		return nil, nil
	}

	data, err := os.ReadFile(credentialsPath)
	if err != nil {
		return nil, err
	}

	credentials := make(map[string]string)
	err = json.Unmarshal(data, &credentials)
	if err != nil {
		return nil, err
	}

	return credentials, nil
}
