package dirutil

import (
	"os"
	"path/filepath"
)

// IsValidDirectory checks if a directory exists within the workdir
func IsValidDirectory(workDir, subDir string) bool {
	fullPath := filepath.Join(workDir, subDir)

	// Check if path exists
	stat, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return false
	}

	// Check if it's a directory
	if !stat.IsDir() {
		return false
	}

	return true
}

// IsDirEmpty checks if a directory is empty
func IsDirEmpty(dir string) (bool, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}

	return len(files) == 0, nil
}
