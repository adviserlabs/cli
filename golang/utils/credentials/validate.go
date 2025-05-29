package credentials

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/adviserlabs/cli/golang/utils/logger"
)

type AccessKeyResponse struct {
	AccessKeyId     string    `json:"accessKeyId"`
	SecretAccessKey string    `json:"secretAccessKey"`
	SessionToken    string    `json:"sessionToken"`
	Expiration      time.Time `json:"expiration"`
}

// ValidateCredentials checks if credentials are valid and not expired
func ValidateCredentials() (bool, string) {
	log := logger.GetLogger()
	credentials, err := LoadCredentials()
	if err != nil {
		log.Error(fmt.Sprintf("Error loading credentials: %v", err))
		return false, "Error loading credentials"
	}

	// Check if user is logged in
	log.Debug("Checking if user logged in")

	// len(nil) is also 0
	if len(credentials) == 0 {
		return false, "User is not logged in"
	}

	// Check if AWS credentials exist in config file
	log.Debug("Checking AWS credentials")
	_, hasAccessKey := credentials["AWS_ACCESS_KEY_ID"]
	_, hasSecretKey := credentials["AWS_SECRET_ACCESS_KEY"]
	_, hasSessionToken := credentials["AWS_SESSION_TOKEN"]
	_, hasExpiration := credentials["expiration"]

	if !hasAccessKey || !hasSecretKey || !hasSessionToken || !hasExpiration {
		response, err := getAccessKey(credentials)
		if err != nil {
			log.Error(fmt.Sprintf("Error getting access key: %v", err))
			return false, fmt.Sprintf("Error getting access key: %v", err)
		}

		// actually not sure what response is supposed to do
		if response {
			log.Debug("Respnose was True during validation")
		} else {
			log.Debug("Respnose was False during validation")
		}

		credentials, err = LoadCredentials()
		if err != nil {
			log.Error(fmt.Sprintf("Error loading updated credentials: %v", err))
			return false, "Error loading updated credentials"
		}
	}

	// Check if AWS credentials are expired
	log.Debug("Checking expiry of AWS credentials")
	expirationStr, exists := credentials["expiration"]
	if !exists {
		return false, "Expiration not found in credentials"
	}

	expirationTime, err := time.Parse(time.RFC3339, expirationStr)
	if err != nil {
		log.Error(fmt.Sprintf("Error parsing expiration time: %v", err))
		return false, "Error parsing expiration time"
	}

	currentTime := time.Now().UTC()
	if expirationTime.Before(currentTime) {
		log.Debug("Credentials were expired. Getting new access key")
		_, err := getAccessKey(credentials)
		if err != nil {
			log.Debug(fmt.Sprintf("Response had an error! %v", err))
			return false, fmt.Sprintf("Error getting new access key: %v", err)
		}
	}

	return true, ""
}

func getAccessKey(credentials map[string]string) (bool, error) {
	log := logger.GetLogger()
	accessToken, exists := credentials["accessToken"]
	if !exists {
		return false, fmt.Errorf("Access token not found in credentials")
	}

	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/access-key/", backendURL), nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	log.Debug("Getting access key")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Debug(fmt.Sprintf("Access key retrieval API call FAILED! You probably need to login again. Detail: %d, Body: %s", resp.StatusCode, string(body)))
		return false, fmt.Errorf("failed to connect to %s/api/v1/access-key: status=%d",
			backendURL, resp.StatusCode)
	}

	log.Debug("Access key retrieval API call successful, getting info")
	var responseData AccessKeyResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
		return false, err
	}

	if err := SaveCredentials(responseData.AccessKeyId, "AWS_ACCESS_KEY_ID"); err != nil {
		return false, err
	}
	if err := SaveCredentials(responseData.SecretAccessKey, "AWS_SECRET_ACCESS_KEY"); err != nil {
		return false, err
	}
	if err := SaveCredentials(responseData.SessionToken, "AWS_SESSION_TOKEN"); err != nil {
		return false, err
	}
	if err := SaveCredentials(responseData.Expiration.Format(time.RFC3339), "expiration"); err != nil {
		return false, err
	}

	return true, nil
}
