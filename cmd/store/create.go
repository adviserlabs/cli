package store

import (
	"fmt"
	"strings"

	"github.com/adviserlabs/cli/golang/pkg/acp"
	"github.com/adviserlabs/cli/golang/pkg/table"
	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create <name>",
		Short:   "Create a new Adviser Store with an AWS S3 or Azure Blob Storage URL",
		Example: "adviser create my-azure-store --url https://azurestorageaccount.blob.core.windows.net/containername",
		Args:    cobra.MaximumNArgs(1),
		RunE:    create,
	}

	cmd.Flags().String("url", "", "AWS S3 or Azure Blob Storage URL")
	cmd.Flags().String("aws-access-key-id", "", "AWS Access Key ID")
	cmd.Flags().String("aws-secret-access-key", "", "AWS Secret Access Key")
	cmd.Flags().String("azure-client-id", "", "Azure Client ID")
	cmd.Flags().String("azure-client-secret", "", "Azure Client Secret")
	cmd.Flags().String("azure-tenant-id", "", "Azure Tenant ID")
	cmd.Flags().Bool("global", false, "Automatically mount to all clusters and jobs")

	cobra.CheckErr(cmd.MarkFlagRequired("url"))

	return cmd
}

func create(cmd *cobra.Command, args []string) error {
	url, err := cmd.Flags().GetString("url")
	if err != nil {
		return err
	}

	request := &acp.StoreRequest{URL: url}

	if len(args) == 1 {
		request.Name = args[0]
	}

	awsAccessKeyID, err := cmd.Flags().GetString("aws-access-key-id")
	if err != nil {
		return err
	}
	if awsAccessKeyID != "" {
		request.AWSAccessKeyID = awsAccessKeyID
	}

	awsSecretAccessKey, err := cmd.Flags().GetString("aws-secret-access-key")
	if err != nil {
		return err
	}
	if awsSecretAccessKey != "" {
		request.AWSSecretAccessKey = awsSecretAccessKey
	}

	azureClientID, err := cmd.Flags().GetString("azure-client-id")
	if err != nil {
		return err
	}
	if azureClientID != "" {
		request.AzureClientID = azureClientID
	}

	azureClientSecret, err := cmd.Flags().GetString("azure-client-secret")
	if err != nil {
		return err
	}
	if azureClientSecret != "" {
		request.AzureClientSecret = azureClientSecret
	}

	azureTenantID, err := cmd.Flags().GetString("azure-tenant-id")
	if err != nil {
		return err
	}
	if azureTenantID != "" {
		request.AzureTenantID = azureTenantID
	}

	global, err := cmd.Flags().GetBool("global")
	if err != nil {
		return err
	}
	if global {
		request.IsGlobal = true
	}

	response, err := acp.NewClient().PostAPIV1Store(request)
	if err != nil {
		return fmt.Errorf("failed to create store: %v", err)
	}

	credentials := []string{}
	if response.AWSAccessKeyID != "" {
		credentials = []string{
			"AWS_ACCESS_KEY_ID=" + response.AWSAccessKeyID,
			"AWS_SECRET_ACCESS_KEY=" + strings.Repeat("*", 8),
		}
	} else if response.AzureClientID != "" && response.AzureTenantID != "" {
		credentials = []string{
			"AZURE_CLIENT_ID=" + response.AzureClientID,
			"AZURE_CLIENT_SECRET=" + strings.Repeat("*", 8),
			"AZURE_TENANT_ID=" + response.AzureTenantID,
		}
	}

	table := table.New(cmd.OutOrStdout())
	table.SetHeader([]string{"NAME", "URL", "CREDENTIALS", "GLOBAL"})
	table.Append([]string{response.Name, response.URL, strings.Join(credentials, "\n"), fmt.Sprintf("%t", response.IsGlobal)})
	table.Render()

	return nil
}
