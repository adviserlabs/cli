package ziputil

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// CreateZipFile creates a zip archive at zipPath containing all files from rootPath
func CreateZipFile(zipPath, rootPath string) error {
	// Create a new zip file
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer zipFile.Close()

	// Create a new zip writer
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// Walk through the rootPath directory
	err = filepath.Walk(rootPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories, we'll create them implicitly when adding files
		if info.IsDir() {
			return nil
		}

		// Create a relative path for the file in the zip archive
		// This makes sure the zip structure mirrors the directory structure
		relPath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		// Normalize path separators to forward slashes for the zip
		relPath = filepath.ToSlash(relPath)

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
