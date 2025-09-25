package store

import (
	"fmt"
	"strings"

	"github.com/adviserlabs/cli/golang/pkg/acp"
	"github.com/adviserlabs/cli/golang/pkg/table"
	"github.com/spf13/cobra"
)

func NewListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all Adviser Stores",
		Args:  cobra.NoArgs,
		RunE:  list,
	}
}

func list(cmd *cobra.Command, args []string) error {
	response, err := acp.NewClient().GetAPIV1Store()
	if err != nil {
		return fmt.Errorf("failed to get stores: %v", err)
	}

	table := table.New(cmd.OutOrStdout())
	table.SetHeader([]string{"NAME", "URL", "AZURE_CLIENT_ID", "AZURE_CLIENT_SECRET", "AZURE_TENANT_ID", "GLOBAL"})
	for _, store := range response.Stores {
		azureClientSecret := ""
		if store.AzureClientID != "" && store.AzureTenantID != "" {
			azureClientSecret = strings.Repeat("*", 8)
		}
		table.Append([]string{store.Name, store.URL, store.AzureClientID, azureClientSecret, store.AzureTenantID, fmt.Sprintf("%t", store.IsGlobal)})
	}
	table.Render()

	return nil
}
