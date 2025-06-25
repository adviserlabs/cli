package validation

import (
	"strings"

	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

// ValidateSetupCommand checks for common issues in setup commands and logs warnings
func ValidateSetupCommand(setup string) {
	if setup == "" {
		return
	}

	log := logger.GetLogger()
	setupLower := strings.ToLower(setup)

	// Check for apt commands
	if strings.Contains(setupLower, "apt") {
		// Check if it's actually an apt command (not just a substring)
		if containsPackageManagerCommand(setupLower, "apt") {
			// Check for -y or --yes flags
			if !strings.Contains(setupLower, "-y") && !strings.Contains(setupLower, "--yes") {
				log.Warning(requestid.FormatWarning("You have specified an apt command without -y, the setup will probably fail."))
			}

			// Check for sudo
			if !strings.Contains(setupLower, "sudo") {
				log.Warning(requestid.FormatWarning("You have specified an apt command without sudo, which will probably fail."))
			}
		}
	}

	// Check for dnf commands
	if strings.Contains(setupLower, "dnf") {
		if containsPackageManagerCommand(setupLower, "dnf") {
			// Check for -y flag
			if !strings.Contains(setupLower, "-y") {
				log.Warning(requestid.FormatWarning("You have specified a dnf command without -y, the setup will probably fail."))
			}

			// Check for sudo
			if !strings.Contains(setupLower, "sudo") {
				log.Warning(requestid.FormatWarning("You have specified a dnf command without sudo, which will probably fail."))
			}
		}
	}

	// Check for apk commands (Alpine package manager)
	if strings.Contains(setupLower, "apk") {
		if containsPackageManagerCommand(setupLower, "apk") {
			// apk doesn't have a -y flag, but check for sudo
			if !strings.Contains(setupLower, "sudo") {
				log.Warning(requestid.FormatWarning("You have specified an apk command without sudo, which will probably fail."))
			}
		}
	}
}

// containsPackageManagerCommand checks if the setup string contains actual package manager commands
// rather than just the substring appearing in other contexts
func containsPackageManagerCommand(setupLower, packageManager string) bool {
	// Look for common package manager subcommands
	commands := map[string][]string{
		"apt": {"install", "update", "upgrade", "remove", "purge", "autoremove"},
		"dnf": {"install", "update", "upgrade", "remove", "erase", "autoremove"},
		"apk": {"add", "del", "update", "upgrade", "search"},
	}

	subcommands, exists := commands[packageManager]
	if !exists {
		return false
	}

	for _, subcommand := range subcommands {
		// Look for "packageManager subcommand" pattern
		if strings.Contains(setupLower, packageManager+" "+subcommand) {
			return true
		}
	}

	return false
}
