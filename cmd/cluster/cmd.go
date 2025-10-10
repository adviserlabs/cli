package cluster

import (
	"github.com/adviserlabs/cli/golang/pkg/prerun"
	"github.com/spf13/cobra"
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "cluster",
		Short:             "Manage Adviser clusters",
		PersistentPreRunE: prerun.Authenticate,
	}

	cmd.AddCommand(newCreateCmd())
	cmd.AddCommand(newDeleteCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newStatusCmd())

	return cmd
}
