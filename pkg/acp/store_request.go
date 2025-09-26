package acp

type StoreRequest struct {
	Name               string `json:"name,omitempty"`
	URL                string `json:"url,omitempty"`
	AWSAccessKeyID     string `json:"aws_access_key_id,omitempty"`
	AWSSecretAccessKey string `json:"aws_secret_access_key,omitempty"`
	AzureClientID      string `json:"azure_client_id,omitempty"`
	AzureClientSecret  string `json:"azure_client_secret,omitempty"`
	AzureTenantID      string `json:"azure_tenant_id,omitempty"`
	IsGlobal           bool   `json:"is_global,omitempty"`
}
