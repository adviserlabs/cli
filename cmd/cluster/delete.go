package cluster

import (
	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/spf13/cobra"
)

type AWSCredentials struct {
	AwsAccessKeyID     string `json:"aws_access_key_id"`
	AwsSecretAccessKey string `json:"aws_secret_access_key"`
	AwsSessionToken    string `json:"aws_session_token"`
}

type DeleteClusterRequest struct {
	ClusterID      string         `json:"cluster_id"`
	ClusterName    string         `json:"cluster_name"`
	AWSCredentials AWSCredentials `json:"aws_credentials"`
	Cloud          string         `json:"cloud"`
}

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete",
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
