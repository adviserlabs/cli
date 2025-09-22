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

func (c *Client) GetAPIV1Store() (*StoresResponse, error) {
	response := new(StoresResponse)

	if err := c.DoDjango(http.MethodGet, c.URL+"/api/v1/store/", nil, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Client) PostAPIV1Store(request *StoreRequest) (*StoreResponse, error) {
	response := new(StoreResponse)

	if err := c.DoDjango(http.MethodPost, c.URL+"/api/v1/store/", request, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Client) PatchAPIV1Store(name string, request *StoreRequest) (*StoreResponse, error) {
	response := new(StoreResponse)

	if err := c.DoDjango(http.MethodPatch, c.URL+"/api/v1/store/?name="+name, request, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Client) DeleteAPIV1Store(name string) error {
	return c.DoDjango(http.MethodDelete, c.URL+"/api/v1/store/?name="+name, nil, nil)
}

func (c *Client) DoDjango(method, url string, request, response any) error {
	body := bytes.NewBuffer(nil)

	if err := json.NewEncoder(body).Encode(request); err != nil {
		return fmt.Errorf("failed to encode request: %w", err)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return handleDjangoError(resp)
	}

	if response != nil {
		if err := json.NewDecoder(resp.Body).Decode(response); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}
