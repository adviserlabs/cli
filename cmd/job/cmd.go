package job

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/pkg/prerun"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

type Job struct {
	ID          int    `json:"id"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	CompletedAt string `json:"completed_at"`
	Region      string `json:"region"`
	ClusterName string `json:"cluster_name"`
}

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "job",
		Short:             "Commands related to jobs",
		Long:              "Commands for listing and downloading jobs",
		PersistentPreRunE: prerun.Authenticate,
	}

	// Add all subcommands to the job command
	cmd.AddCommand(newDownloadCmd())
	cmd.AddCommand(newListCmd())

	return cmd
}

// maskAzureSecret masks the middle portion of an Azure client secret, keeping first 6, last 6, and dashes
func maskAzureSecret(secret string) string {
	if len(secret) <= 12 {
		return strings.Repeat("*", len(secret))
	}

	result := secret[:6]
	middle := secret[6 : len(secret)-6]

	// Replace non-dash characters with asterisks
	maskedMiddle := ""
	for _, char := range middle {
		if char == '-' {
			maskedMiddle += "-"
		} else {
			maskedMiddle += "*"
		}
	}

	result += maskedMiddle + secret[len(secret)-6:]
	return result
}

// formatRelativeTime converts a timestamp to relative time format like "1m ago", "2h 30m ago", "3d 2h ago"
func formatRelativeTime(timestamp string) string {
	// Parse the timestamp
	t, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		// If parsing fails, return the original timestamp without milliseconds but with timezone
		return formatTimestamp(timestamp, false, "")
	}

	// Calculate the duration since the timestamp
	now := time.Now()
	duration := now.Sub(t)

	// Convert to total seconds, minutes, hours, days
	totalSeconds := int(duration.Seconds())
	totalMinutes := totalSeconds / 60
	totalHours := totalMinutes / 60
	totalDays := totalHours / 24

	if totalDays > 0 {
		remainingHours := totalHours % 24
		if remainingHours > 0 {
			return fmt.Sprintf("%dd %dh ago", totalDays, remainingHours)
		}
		return fmt.Sprintf("%dd ago", totalDays)
	} else if totalHours > 0 {
		remainingMinutes := totalMinutes % 60
		if remainingMinutes > 0 {
			return fmt.Sprintf("%dh %dm ago", totalHours, remainingMinutes)
		}
		return fmt.Sprintf("%dh ago", totalHours)
	} else if totalMinutes > 0 {
		return fmt.Sprintf("%dm ago", totalMinutes)
	} else if totalSeconds > 0 {
		return fmt.Sprintf("%ds ago", totalSeconds)
	} else {
		return "just now"
	}
}

// formatTimestamp formats a timestamp, removing milliseconds and optionally showing relative time
func formatTimestamp(timestamp string, useRelativeTime bool, timezoneOffset string) string {
	if useRelativeTime {
		return formatRelativeTime(timestamp)
	}

	// Parse the timestamp
	t, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		// If parsing fails, fallback to original logic
		if strings.Contains(timestamp, ".") {
			parts := strings.Split(timestamp, ".")
			if len(parts) == 2 {
				timezoneStart := -1
				for i, char := range parts[1] {
					if char == '+' || char == '-' || char == 'Z' {
						timezoneStart = i
						break
					}
				}
				if timezoneStart >= 0 {
					return parts[0] + parts[1][timezoneStart:]
				}
			}
			return parts[0]
		}
		return timestamp
	}

	var targetTime time.Time

	if timezoneOffset == "" {
		// Default: use local timezone
		targetTime = t.Local()
	} else {
		// Parse the timezone offset (e.g., "+02:30", "-06:00", "00:00")
		var offsetHours, offsetMinutes int
		var sign int = 1

		if timezoneOffset == "00:00" || timezoneOffset == "+00:00" {
			// UTC
			targetTime = t.UTC()
		} else {
			// Parse custom offset
			if len(timezoneOffset) >= 1 && (timezoneOffset[0] == '+' || timezoneOffset[0] == '-') {
				if timezoneOffset[0] == '-' {
					sign = -1
				}
				timezoneOffset = timezoneOffset[1:]
			}

			parts := strings.Split(timezoneOffset, ":")
			if len(parts) == 2 {
				if h, err := fmt.Sscanf(parts[0], "%d", &offsetHours); h == 1 && err == nil {
					if m, err := fmt.Sscanf(parts[1], "%d", &offsetMinutes); m == 1 && err == nil {
						totalOffset := sign * (offsetHours*3600 + offsetMinutes*60)
						loc := time.FixedZone("Custom", totalOffset)
						targetTime = t.In(loc)
					} else {
						// Invalid format, use local
						targetTime = t.Local()
					}
				} else {
					// Invalid format, use local
					targetTime = t.Local()
				}
			} else {
				// Invalid format, use local
				targetTime = t.Local()
			}
		}
	}

	// Format without milliseconds
	return targetTime.Format("2006-01-02T15:04:05-07:00")
}

// parseSinceTimeString parses strings like "8h30m", "1d16h", "30d8h30m", "2 day 18 hours 30m"
func parseSinceTimeString(since string) (time.Duration, error) {
	if since == "" {
		return 24 * time.Hour, nil // Default to 24h
	}

	// Normalize the input by removing extra spaces and converting to lowercase
	since = strings.ToLower(strings.TrimSpace(since))

	// Replace common word variants with standard abbreviations
	since = regexp.MustCompile(`\bdays?\b`).ReplaceAllString(since, "d")
	since = regexp.MustCompile(`\bhours?\b`).ReplaceAllString(since, "h")
	since = regexp.MustCompile(`\bminutes?\b`).ReplaceAllString(since, "m")
	since = regexp.MustCompile(`\bmins?\b`).ReplaceAllString(since, "m")

	// Remove any remaining non-digit, non-letter characters except for the unit letters
	since = regexp.MustCompile(`[^0-9dhm]`).ReplaceAllString(since, "")

	// Parse using regex to extract number-unit pairs
	re := regexp.MustCompile(`(\d+)([dhm])`)
	matches := re.FindAllStringSubmatch(since, -1)

	var totalDuration time.Duration

	for _, match := range matches {
		if len(match) != 3 {
			continue
		}

		value, err := strconv.Atoi(match[1])
		if err != nil {
			continue
		}

		unit := match[2]
		switch unit {
		case "d":
			totalDuration += time.Duration(value) * 24 * time.Hour
		case "h":
			totalDuration += time.Duration(value) * time.Hour
		case "m":
			totalDuration += time.Duration(value) * time.Minute
		}
	}

	// If no matches found, try to parse as a simple Go duration
	if totalDuration == 0 {
		if parsed, err := time.ParseDuration(since); err == nil {
			totalDuration = parsed
		} else {
			return 0, fmt.Errorf("invalid since format: %s", since)
		}
	}

	return totalDuration, nil
}

// Downloads a single blob to a local file
func downloadBlobToFile(client *azblob.Client, containerName string, blobName string, downloadPath string) {
	log := logger.GetLogger()
	file, err := os.Create(downloadPath)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to create file %s: %v", downloadPath, err)))
		return
	}
	defer file.Close()

	_, err = client.DownloadFile(context.TODO(), containerName, blobName, file, nil)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to download blob %s: %v", blobName, err)))
		return
	}
	log.Debug(fmt.Sprintf("Downloaded: %s", blobName))
}

// Downloads all files in Azure storage container to a local directory
func downloadAllBlobs(client *azblob.Client, containerName string, downloadDir string) int {
	log := logger.GetLogger()
	pager := client.NewListBlobsFlatPager(containerName, nil)
	totalObjects := 0

	for pager.More() {
		page, err := pager.NextPage(context.TODO())
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to list blobs: %v", err)))

			// Debug log Azure credentials on failure
			log.Debug(fmt.Sprintf("Azure credentials used for failed request:"))
			log.Debug(fmt.Sprintf("  AZURE_TENANT_ID: %s", os.Getenv("AZURE_TENANT_ID")))
			log.Debug(fmt.Sprintf("  AZURE_CLIENT_ID: %s", os.Getenv("AZURE_CLIENT_ID")))
			log.Debug(fmt.Sprintf("  AZURE_CLIENT_SECRET: %s", maskAzureSecret(os.Getenv("AZURE_CLIENT_SECRET"))))
			log.Debug(fmt.Sprintf("  AZURE_SUBSCRIPTION_ID: %s", os.Getenv("AZURE_SUBSCRIPTION_ID")))

			return 0
		}
		for _, blob := range page.Segment.BlobItems {
			blobName := *blob.Name

			// Skip files named exactly "Adviser_Output_Directory"
			if filepath.Base(blobName) == "Adviser_Output_Directory" {
				log.Debug(fmt.Sprintf("Skipping file: %s (exact match 'Adviser_Output_Directory')", blobName))
				continue
			}

			totalObjects++

			localPath := filepath.Join(downloadDir, blobName)

			// Ensure subdirectories exist if blobName contains "/"
			if err := os.MkdirAll(filepath.Dir(localPath), os.ModePerm); err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create directories for %s: %v", localPath, err)))
				continue
			}

			downloadBlobToFile(client, containerName, blobName, localPath)
		}
	}
	return totalObjects
}
