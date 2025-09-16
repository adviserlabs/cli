package cmd

import (
	"github.com/adviserlabs/cli/golang/cmd/store"
	"github.com/spf13/cobra"
)

func NewStoreCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "store",
		Short: "Manage Adviser stores, such as Azure Blob Storage",
	}

	cmd.AddCommand(store.NewCreateCmd())
	cmd.AddCommand(store.NewDeleteCmd())
	cmd.AddCommand(store.NewListCmd())
	cmd.AddCommand(store.NewUpdateCmd())

	return cmd
}
