package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/logger"
)

func NewPlatformCmd() *cobra.Command {
	log := logger.GetLogger()

	platformCmd := &cobra.Command{
		Use:   "platform",
		Short: "Platform Adviser compiled for/running on.",
		Long:  "Shows the platform (eg Mac/ARM64, Windows/AMD64) the binary was compiled for and is running on",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running platform command")

			// Get the platform the binary was compiled for
			compiledOS := runtime.GOOS
			compiledArch := runtime.GOARCH
			
			fmt.Printf("Compiled for: %s %s\n", compiledOS, compiledArch)
			
			// The runtime.GOOS and runtime.GOARCH values also represent
			// the platform the binary is currently running on,
			// so no separate detection is needed
			fmt.Printf("Running on: %s %s\n", compiledOS, compiledArch)
		},
	}

	return platformCmd
}
