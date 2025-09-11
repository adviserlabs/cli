package config

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/spf13/viper"
)

type AccessKeyResponse struct {
	AccessKeyId     string    `json:"accessKeyId"`
	SecretAccessKey string    `json:"secretAccessKey"`
	SessionToken    string    `json:"sessionToken"`
	Expiration      time.Time `json:"expiration"`
}

// ValidateCredentials checks if credentials are valid and not expired
func ValidateCredentials() error {
	log := logger.GetLogger()

	log.Debug("Checking if user logged in")
	if !IsSet(AccessToken) {
		return fmt.Errorf("User is not logged in")
	}

	log.Debug("Checking AWS credentials")
	if !IsSet(AWSAccessKeyID) || !IsSet(AWSSecretAccessKey) || !IsSet(AWSSessionToken) || GetTime(Expiration).Before(time.Now().UTC()) {
		if err := getAccessKey(); err != nil {
			return fmt.Errorf("error getting access key: %v", err)
		}
	}

	return nil
}

func getAccessKey() error {
	log := logger.GetLogger()

	acpURL := os.Getenv("ACP_URL")
	if acpURL == "" {
		acpURL = "https://acp.prod.adviser.sh"
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/access-key/", acpURL), nil)
	if err != nil {
		return err
	}

	if !IsSet(AccessToken) {
		return fmt.Errorf("%s not found in %s", AccessToken, viper.ConfigFileUsed())
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", GetString(AccessToken)))

	log.Debug("Getting access key")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Debug(fmt.Sprintf("Access key retrieval API call FAILED! You probably need to login again. Detail: %d, Body: %s", resp.StatusCode, string(body)))
		return fmt.Errorf("failed to connect to %s/api/v1/access-key: status=%d", acpURL, resp.StatusCode)
	}

	log.Debug("Access key retrieval API call successful, getting info")
	var responseData AccessKeyResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
		return err
	}

	Set(AWSAccessKeyID, responseData.AccessKeyId)
	Set(AWSSecretAccessKey, responseData.SecretAccessKey)
	Set(AWSSessionToken, responseData.SessionToken)
	Set(Expiration, responseData.Expiration)

	if err := WriteConfig(); err != nil {
		return fmt.Errorf("failed to write AWS credentials to %s: %v", viper.ConfigFileUsed(), err)
	}

	return nil
}
