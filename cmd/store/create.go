package store

import (
	"fmt"

	"github.com/adviserlabs/cli/golang/pkg/acp"
	"github.com/adviserlabs/cli/golang/pkg/table"
	"github.com/spf13/cobra"
)

func NewCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create <name>",
		Short:   "Create a new Adviser Store with an Azure Blob Storage URL",
		Example: "adviser create my-azure-store --url https://azurestorageaccount.blob.core.windows.net/containername",
		Args:    cobra.ExactArgs(1),
		RunE:    create,
	}

	cmd.Flags().String("url", "", "Azure Blob Storage URL")

	cobra.CheckErr(cmd.MarkFlagRequired("url"))

	return cmd
}

func create(cmd *cobra.Command, args []string) error {
	url, err := cmd.Flags().GetString("url")
	if err != nil {
		return err
	}

	request := &acp.StoreRequest{
		Name: args[0],
		URL:  url,
	}

	response, err := acp.NewClient().PostAPIV1Store(request)
	if err != nil {
		return fmt.Errorf("failed to create store: %v", err)
	}

	table := table.New(cmd.OutOrStdout())
	table.SetHeader([]string{"NAME", "URL"})
	table.Append([]string{response.Name, response.URL})
	table.Render()

	return nil
}
