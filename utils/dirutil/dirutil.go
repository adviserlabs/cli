package dirutil

import (
	"os"
)

// IsValidDirectory checks if a directory exists within the workdir
func IsValidDirectory(dir string) bool {
	stat, err := os.Stat(dir)
	return !os.IsNotExist(err) && stat.IsDir()
}

// IsDirEmpty checks if a directory is empty
func IsDirEmpty(dir string) (bool, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}

	return len(files) == 0, nil
}
