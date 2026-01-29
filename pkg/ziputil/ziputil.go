package ziputil

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CreateZipFile creates a zip archive at zipPath containing all files from rootPath
func CreateZipFile(zipPath, rootPath string) error {
	return CreateZipFileWithExclusions(zipPath, rootPath, nil)
}

// CreateZipFileWithExclusions creates a zip archive at zipPath containing all files from rootPath, excluding specified paths
func CreateZipFileWithExclusions(zipPath, rootPath string, exclusions []string) error {
	// Create a new zip file
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer zipFile.Close()

	// Create a new zip writer
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// Get the absolute path of the zip file to avoid including it in itself
	absZipPath, err := filepath.Abs(zipPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path of zip file: %w", err)
	}

	// Walk through the rootPath directory
	err = filepath.Walk(rootPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Get absolute path to compare with zip file path
		absPath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("failed to get absolute path: %w", err)
		}

		// Skip the zip file itself to avoid infinite recursion
		if absPath == absZipPath {
			return nil
		}

		// Create a relative path for the entry in the zip archive
		relPath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		// Check if this path should be excluded
		for _, exclusion := range exclusions {
			// Convert exclusion to absolute path for comparison
			absExclusion, err := filepath.Abs(filepath.Join(rootPath, exclusion))
			if err != nil {
				continue // Skip malformed exclusion paths
			}

			// Skip if this path is the exclusion or is inside an excluded directory
			if absPath == absExclusion || strings.HasPrefix(absPath+string(filepath.Separator), absExclusion+string(filepath.Separator)) {
				return nil
			}
		}

		// Normalize path separators to forward slashes for the zip
		relPath = filepath.ToSlash(relPath)

		// Handle directories - we need to explicitly add them to preserve empty directories
		if info.IsDir() {
			// Add trailing slash to indicate directory
			if !strings.HasSuffix(relPath, "/") {
				relPath += "/"
			}

			// Create directory entry
			header := &zip.FileHeader{
				Name:   relPath,
				Method: zip.Store, // No compression for directory entries
			}
			header.SetMode(info.Mode())
			header.SetModTime(info.ModTime())

			_, err := zipWriter.CreateHeader(header)
			if err != nil {
				return fmt.Errorf("failed to create directory entry for %s: %w", path, err)
			}

			return nil
		}

		// Handle files, but skip symbolic links
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}

		// Create a zip file header
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return fmt.Errorf("failed to create header for %s: %w", path, err)
		}
		header.Name = relPath
		header.Method = zip.Deflate // Use compression

		// Create a writer for this file within the zip
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("failed to create zip entry for %s: %w", path, err)
		}

		// Open the source file for reading
		srcFile, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %s: %w", path, err)
		}
		defer srcFile.Close()

		// Copy the source file contents to the zip entry
		_, err = io.Copy(writer, srcFile)
		if err != nil {
			return fmt.Errorf("failed to write %s to zip: %w", path, err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("error walking directory: %w", err)
	}

	return nil
}
