package store

import (
	"fmt"
	"strings"

	"github.com/adviserlabs/cli/golang/pkg/acp"
	"github.com/adviserlabs/cli/golang/pkg/table"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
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
	table.SetHeader([]string{"NAME", "URL", "CREDENTIALS", "GLOBAL"})
	for _, store := range response.Stores {
		credentials := []string{}
		if store.AWSAccessKeyID != "" {
			credentials = []string{
				"AWS_ACCESS_KEY_ID=" + store.AWSAccessKeyID,
				"AWS_SECRET_ACCESS_KEY=" + strings.Repeat("*", 8),
			}
		} else if store.AzureClientID != "" && store.AzureTenantID != "" {
			credentials = []string{
				"AZURE_CLIENT_ID=" + store.AzureClientID,
				"AZURE_CLIENT_SECRET=" + strings.Repeat("*", 8),
				"AZURE_TENANT_ID=" + store.AzureTenantID,
			}
		}
		table.Append([]string{store.Name, store.URL, strings.Join(credentials, "\n"), fmt.Sprintf("%t", store.IsGlobal)})
	}
	table.Render()

	return nil
}
