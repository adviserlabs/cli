package store

import (
	"fmt"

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
		return fmt.Errorf("failed to create store: %v", err)
	}

	table := table.New(cmd.OutOrStdout())
	table.SetHeader([]string{"NAME", "URL"})
	for _, store := range response.Stores {
		table.Append([]string{store.Name, store.URL})
	}
	table.Render()

	return nil
}
