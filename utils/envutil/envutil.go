package envutil

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// UpdateEnvValue updates or adds a key-value pair in the .env file
func UpdateEnvValue(key, value string) error {
	envFile := ".env"

	// Read existing content
	var lines []string
	if file, err := os.Open(envFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}

	// Look for existing key and update it, or track if we need to add it
	keyFound := false
	keyPrefix := key + "="

	for i, line := range lines {
		if strings.HasPrefix(line, keyPrefix) {
			lines[i] = fmt.Sprintf("%s=%s", key, value)
			keyFound = true
			break
		}
	}

	// If key wasn't found, add it
	if !keyFound {
		lines = append(lines, fmt.Sprintf("%s=%s", key, value))
	}

	// Write back to file
	file, err := os.Create(envFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range lines {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}

// GetEnvValue gets a value from the .env file
func GetEnvValue(key string) string {
	return os.Getenv(key)
}

// GetEnvValueFromFile reads a value directly from the .env file (bypasses cached env vars)
func GetEnvValueFromFile(key string) string {
	envFile := ".env"

	file, err := os.Open(envFile)
	if err != nil {
		return ""
	}
	defer file.Close()

	keyPrefix := key + "="
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, keyPrefix) {
			// Extract the value after the "="
			if len(line) > len(keyPrefix) {
				return line[len(keyPrefix):]
			}
			return ""
		}
	}

	return ""
}

// RemoveEnvValue removes a key from the .env file
func RemoveEnvValue(key string) error {
	envFile := ".env"

	// Read existing content
	var lines []string
	if file, err := os.Open(envFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	} else {
		// File doesn't exist, nothing to remove
		return nil
	}

	// Filter out the key we want to remove
	keyPrefix := key + "="
	var filteredLines []string

	for _, line := range lines {
		if !strings.HasPrefix(line, keyPrefix) {
			filteredLines = append(filteredLines, line)
		}
	}

	// Write back to file
	file, err := os.Create(envFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range filteredLines {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
