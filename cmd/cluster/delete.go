package cluster

import (
	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a cluster",
		Long:  "Delete a cluster by ID",
		Args:  cobra.ExactArgs(1),
		Run:   delete,
	}
}

func delete(cmd *cobra.Command, args []string) {
	log := logger.GetLogger()

	log.Debug("Running cluster delete command")

	// Delete cluster using utility function
	if err := clusterutil.DeleteCluster(args[0]); err != nil {
		log.Error(requestid.FormatError(err.Error()))
		return
	}
}
