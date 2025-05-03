package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/logger"
)

// Version information set by linker flags during build
var (
	BuildTime string // Format: YYYY-MM-DD-HH:mm:ss
	GitCommit string // Git commit hash
)

// GetPlatformInfo returns the platform (OS and architecture) the binary is running on, version, and other useful info
func GetPlatformInfo() (os string, arch string) {
	return runtime.GOOS, runtime.GOARCH
}

// NewInfoCliCmd creates a subcommand for the cli command
func NewCliInfoCmd() *cobra.Command {
	log := logger.GetLogger()

	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Adviser compiled for/running on.",
		Long:  "Info including platform (eg Mac/ARM64, Windows/AMD64) the binary was compiled for and is running on, version, and other info we deem useful.",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cli info command")

			// Get the platform the binary was compiled for
			compiledOS, compiledArch := GetPlatformInfo()
			
			fmt.Printf("Compiled for: %s %s\n", compiledOS, compiledArch)
			
			// The runtime.GOOS and runtime.GOARCH values also represent
			// the platform the binary is currently running on,
			// so no separate detection is needed
			fmt.Printf("Running on: %s %s\n", compiledOS, compiledArch)

			// Display version information
			fmt.Printf("Version: %s (%s)\n", BuildTime, GitCommit)
		},
	}

	return infoCmd
}