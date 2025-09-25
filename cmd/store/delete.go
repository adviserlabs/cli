package store

import (
	"fmt"

	"github.com/adviserlabs/cli/golang/pkg/acp"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "delete <name>",
		Short:   "Delete an Adviser Store",
		Example: "adviser delete my-azure-store",
		Args:    cobra.ExactArgs(1),
		RunE:    delete,
	}
}

func delete(cmd *cobra.Command, args []string) error {
	if err := acp.NewClient().DeleteAPIV1Store(args[0]); err != nil {
		return fmt.Errorf("failed to delete store: %v", err)
	}

	cmd.Printf("Deleted store \"%s\".\n", args[0])

	return nil
}
