package storageutil

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ParseStorageSize converts a human-readable storage size string to bytes
func ParseStorageSize(sizeStr string) (int64, error) {
	// Remove any spaces
	sizeStr = strings.ReplaceAll(sizeStr, " ", "")

	// Define regex patterns for different formats (case-insensitive)
	decimalPattern := regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)(B|K|M|G|T|P|KB|MB|GB|TB|PB)?$`)
	binaryPattern := regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)(KiB|MiB|GiB|TiB|PiB)?$`)
	wordPattern := regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)(bytes?|kilobytes?|megabytes?|gigabytes?|terabytes?|petabytes?)$`)

	var value float64
	var unit string
	var err error
	var matches []string

	if matches = decimalPattern.FindStringSubmatch(sizeStr); len(matches) > 0 {
		value, err = strconv.ParseFloat(matches[1], 64)
		unit = matches[2]
		if unit == "" {
			unit = "B" // Default to bytes if no unit is specified
		}
	} else if matches = binaryPattern.FindStringSubmatch(sizeStr); len(matches) > 0 {
		value, err = strconv.ParseFloat(matches[1], 64)
		unit = matches[2]
	} else if matches = wordPattern.FindStringSubmatch(sizeStr); len(matches) > 0 {
		value, err = strconv.ParseFloat(matches[1], 64)
		unit = matches[2]
	} else {
		return 0, fmt.Errorf("unrecognized format '%s' (expected formats: 1TB, 500GB, 768G, 1.5GiB, etc.)", sizeStr)
	}

	if err != nil {
		return 0, err
	}

	// Convert to bytes based on unit
	switch strings.ToLower(unit) {
	case "", "b", "byte", "bytes":
		return int64(value), nil
	case "k", "kb", "kilobyte", "kilobytes":
		return int64(value * 1000), nil
	case "kib":
		return int64(value * 1024), nil
	case "m", "mb", "megabyte", "megabytes":
		return int64(value * 1000 * 1000), nil
	case "mib":
		return int64(value * 1024 * 1024), nil
	case "g", "gb", "gigabyte", "gigabytes":
		return int64(value * 1000 * 1000 * 1000), nil
	case "gib":
		return int64(value * 1024 * 1024 * 1024), nil
	case "t", "tb", "terabyte", "terabytes":
		return int64(value * 1000 * 1000 * 1000 * 1000), nil
	case "tib":
		return int64(value * 1024 * 1024 * 1024 * 1024), nil
	case "p", "pb", "petabyte", "petabytes":
		return int64(value * 1000 * 1000 * 1000 * 1000 * 1000), nil
	case "pib":
		return int64(value * 1024 * 1024 * 1024 * 1024 * 1024), nil
	default:
		return 0, fmt.Errorf("unsupported unit '%s' (supported: B, K, M, G, T, P, KB, MB, GB, TB, PB, KiB, MiB, GiB, TiB, PiB)", unit)
	}
}
