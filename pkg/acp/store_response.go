package acp

type StoreResponse struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	AWSAccessKeyID string `json:"aws_access_key_id,omitempty"`
	AzureClientID  string `json:"azure_client_id,omitempty"`
	AzureTenantID  string `json:"azure_tenant_id,omitempty"`
	IsGlobal       bool   `json:"is_global,omitempty"`
}
