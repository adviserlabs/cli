package prerun

import (
	"fmt"

	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/spf13/cobra"
)

func Authenticate(_ *cobra.Command, _ []string) error {
	if !config.IsSet(config.AccessToken) {
		return fmt.Errorf("Please log in with `adviser login`")
	}

	return nil
}
