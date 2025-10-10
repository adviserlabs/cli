package store

import (
	"github.com/adviserlabs/cli/golang/pkg/prerun"
	"github.com/spf13/cobra"
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "store",
		Short:             "Manage Adviser stores",
		PersistentPreRunE: prerun.Authenticate,
	}

	cmd.AddCommand(newCreateCmd())
	cmd.AddCommand(newDeleteCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newUpdateCmd())

	return cmd
}
