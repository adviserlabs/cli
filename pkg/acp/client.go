package acp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"

	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/requestid"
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

func (c *Client) PostAPIV1Cluster(fields map[string]string, zipPath string, zipFile *os.File) (io.ReadCloser, error) {
	return c.DoMultipart("/api/v1/cluster/", fields, zipPath, zipFile)
}

func (c *Client) DeleteAPIV1Cluster(id string) error {
	return c.DoJSON(http.MethodDelete, fmt.Sprintf("/api/v1/cluster/%s/", id), nil, nil)
}

func (c *Client) GetAPIV1Store() (*StoresResponse, error) {
	response := new(StoresResponse)

	if err := c.DoJSON(http.MethodGet, "/api/v1/store/", nil, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Client) PostAPIV1Store(request *StoreRequest) (*StoreResponse, error) {
	response := new(StoreResponse)

	if err := c.DoJSON(http.MethodPost, "/api/v1/store/", request, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Client) PatchAPIV1Store(name string, request *StoreRequest) (*StoreResponse, error) {
	response := new(StoreResponse)

	if err := c.DoJSON(http.MethodPatch, "/api/v1/store/?name="+name, request, response); err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Client) DeleteAPIV1Store(name string) error {
	return c.DoJSON(http.MethodDelete, "/api/v1/store/?name="+name, nil, nil)
}

func (c *Client) DoJSON(method, endpoint string, request, response any) error {
	w := bytes.NewBuffer(nil)

	if err := json.NewEncoder(w).Encode(request); err != nil {
		return fmt.Errorf("failed to encode request: %w", err)
	}

	r, err := c.DoDjango(method, endpoint, w, "application/json")
	if err != nil {
		return err
	}
	defer r.Close()

	if response != nil {
		if err := json.NewDecoder(r).Decode(response); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

func (c *Client) DoMultipart(endpoint string, fields map[string]string, zipPath string, zipFile *os.File) (io.ReadCloser, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, fmt.Errorf("error writing field %s: %v", key, err)
		}
	}

	part, err := writer.CreateFormFile("zip_file", zipPath)
	if err != nil {
		return nil, fmt.Errorf("error creating form file: %v", err)
	}

	if _, err := io.Copy(part, zipFile); err != nil {
		return nil, fmt.Errorf("error copying zip file: %v", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("error closing multipart writer: %v", err)
	}

	return c.DoDjango(http.MethodPost, endpoint, body, writer.FormDataContentType())
}

func (c *Client) DoDjango(method, endpoint string, body io.Reader, contentType string) (io.ReadCloser, error) {
	req, err := http.NewRequest(method, c.URL+endpoint, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Request-ID", requestid.Get())

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, handleDjangoError(resp)
	}

	return resp.Body, nil
}
