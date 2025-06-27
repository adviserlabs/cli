package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

const (
	// BaseDownloadURL is the base URL for downloading the latest version
	BaseDownloadURL = "https://adviser-public-bucket.s3.us-east-2.amazonaws.com/adviser"
)

// NewCliUpdateCmd creates an update subcommand for the cli command
func NewCliUpdateCmd() *cobra.Command {
	log := logger.GetLogger()

	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Update the CLI to the latest version",
		Long:  "Downloads and installs the latest version of the Adviser CLI",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cli update command")

			// Get the current platform information
			goos, arch := GetPlatformInfo()

			// Format the OS name to match download URL format
			// Currently, GOOS values are: "darwin", "linux", "windows"
			// GOARCH values are: "amd64", "arm64", etc.
			downloadOS := strings.ToLower(goos)
			downloadArch := strings.ToLower(arch)

			// Generate the download URL
			downloadURL := fmt.Sprintf("%s-%s-%s", BaseDownloadURL, downloadOS, downloadArch)

			// Windows have .exe at the end
			if downloadOS == "windows" {
				downloadURL += ".exe"
			}

			log.Debug(fmt.Sprintf("Download URL: %s", downloadURL))
			fmt.Printf("Downloading latest version for %s/%s...\n", downloadOS, downloadArch)

			// Download the new binary
			resp, err := http.Get(downloadURL)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to download new version: %s", err)))
				fmt.Printf("Error: Failed to download new version: %s\n", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to download new version. Status code: %d", resp.StatusCode)))
				fmt.Printf("Error: Failed to download new version. Server returned status code: %d\n", resp.StatusCode)
				return
			}

			// Create a temporary file for the download
			tmpFile, err := os.CreateTemp("", "adviser-new-*")
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create temporary file: %s", err)))
				fmt.Printf("Error: Failed to create temporary file: %s\n", err)
				return
			}
			defer os.Remove(tmpFile.Name())

			// Make the new file executable
			err = os.Chmod(tmpFile.Name(), 0755)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to make temporary file executable: %s", err)))
				fmt.Printf("Error: Failed to make temporary file executable: %s\n", err)
				return
			}

			// Copy the downloaded content to the temporary file
			_, err = io.Copy(tmpFile, resp.Body)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to write downloaded content: %s", err)))
				fmt.Printf("Error: Failed to write downloaded content: %s\n", err)
				return
			}

			// Close the temporary file to flush the contents to disk
			tmpFile.Close()

			// Get the current executable path
			execPath, err := os.Executable()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to determine current executable path: %s", err)))
				fmt.Printf("Error: Failed to determine current executable path: %s\n", err)
				return
			}

			// Get the absolute path to the executable
			execPath, err = filepath.Abs(execPath)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to get absolute path: %s", err)))
				fmt.Printf("Error: Failed to get absolute path: %s\n", err)
				return
			}

			log.Debug(fmt.Sprintf("Current executable path: %s", execPath))
			fmt.Printf("Current executable location: %s\n", execPath)

			// Create backup of the current executable
			backupPath := execPath + ".bak"
			err = os.Rename(execPath, backupPath)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create backup: %s", err)))
				fmt.Printf("Error: Failed to create backup: %s\n", err)
				return
			}

			log.Debug(fmt.Sprintf("Created backup at: %s", backupPath))
			fmt.Printf("Created backup at: %s\n", backupPath)

			// Move the new version to replace the current executable
			err = os.Rename(tmpFile.Name(), execPath)
			if err != nil {
				// If we can't move the new version, try to restore the backup
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to install new version: %s", err)))
				fmt.Printf("Error: Failed to install new version: %s\n", err)

				// Try to restore the backup
				restoreErr := os.Rename(backupPath, execPath)
				if restoreErr != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to restore backup: %s", restoreErr)))
					fmt.Printf("Error: Failed to restore backup: %s\n", restoreErr)
					fmt.Printf("Please manually restore from backup at: %s\n", backupPath)
				} else {
					fmt.Printf("Restored original executable from backup.\n")
				}
				return
			}

			fmt.Printf("Successfully updated to the latest version!\n")
		},
	}

	return updateCmd
}
