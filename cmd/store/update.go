package store

import (
	"fmt"

	"github.com/adviserlabs/cli/golang/pkg/acp"
	"github.com/adviserlabs/cli/golang/pkg/table"
	"github.com/spf13/cobra"
)

func NewUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "update <name>",
		Short:   "Update an Adviser Store with a new Azure Blob Storage URL",
		Example: "adviser update my-azure-store --url https://azurestorageaccount.blob.core.windows.net/containername",
		Args:    cobra.ExactArgs(1),
		RunE:    update,
	}

	cmd.Flags().String("url", "", "Azure Blob Storage URL")

	cobra.CheckErr(cmd.MarkFlagRequired("url"))

	return cmd
}

func update(cmd *cobra.Command, args []string) error {
	url, err := cmd.Flags().GetString("url")
	if err != nil {
		return err
	}

	request := &acp.StoreRequest{URL: url}

	response, err := acp.NewClient().PatchAPIV1Store(args[0], request)
	if err != nil {
		return fmt.Errorf("failed to create store: %v", err)
	}

	table := table.New(cmd.OutOrStdout())
	table.SetHeader([]string{"NAME", "URL"})
	table.Append([]string{response.Name, response.URL})
	table.Render()

	return nil
}
