package cmd

import (
	"fmt"
	"os"
	"runtime"

	"github.com/olekukonko/tablewriter"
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

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"Info Type", "Info Value"})
			table.SetBorder(false)

			// Get the platform (OS/Arch)
			compiledOS, compiledArch := GetPlatformInfo()
			
			table.Append([]string{
				"Operating System",
				fmt.Sprintf("%v", compiledOS),
			})
			table.Append([]string{
				"Architecture",
				fmt.Sprintf("%v", compiledArch),
			})
			table.Append([]string{
				"Build Date",
				fmt.Sprintf("%v", BuildTime),
			})
			table.Append([]string{
				"Build Version",
				fmt.Sprintf("v.%s", GitCommit),
			})

			table.Render()
		},
	}

	return infoCmd
}
