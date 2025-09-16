package acp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/adviserlabs/cli/golang/utils/config"
)

type Client struct {
	*http.Client
	URL string
}

func NewClient() *Client {
	acpURL := os.Getenv("ACP_URL")
	if acpURL == "" {
		acpURL = "https://acp.prod.adviser.sh"
	}

	return &Client{
		Client: http.DefaultClient,
		URL:    acpURL,
	}
}

func (c *Client) PostAPIV1Store(request *StoreRequest) (*StoreResponse, error) {
	body := bytes.NewBuffer(nil)

	if err := json.NewEncoder(body).Encode(request); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.URL+"/api/v1/store/", body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, handleDjangoError(resp)
	}

	response := &StoreResponse{}

	if err := json.NewDecoder(resp.Body).Decode(response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return response, nil
}
