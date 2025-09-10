package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/timeutil"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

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

type Job struct {
	ID          int    `json:"id"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	CompletedAt string `json:"completed_at"`
	Region      string `json:"region"`
	ClusterName string `json:"cluster_name"`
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

func NewJobCmd() *cobra.Command {
	log := logger.GetLogger()

	jobCmd := &cobra.Command{
		Use:   "job",
		Short: "Commands related to jobs",
		Long:  "Commands for listing and downloading jobs",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	// list subcommand (renamed from "ls" to "list")
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List jobs",
		Long:  "List all jobs",
		Run: func(cmd *cobra.Command, args []string) {
			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to load credentials: %v", err)))
				return
			}
			if creds == nil || creds["accessToken"] == "" {
				log.Error(requestid.FormatError("Please log in to list jobs"))
				return
			}

			// Get backend URL from environment or use default
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			// Get the since filter flag value
			sinceFilter, _ := cmd.Flags().GetString("since")

			// Parse the since duration and calculate cutoff time first
			sinceDuration, err := parseSinceTimeString(sinceFilter)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Invalid --since format: %v", err)))
				return
			}

			// Calculate the cutoff time and format as UTC timestamp
			cutoffTime := time.Now().UTC().Add(-sinceDuration)
			sinceTimestamp := cutoffTime.Format("2006-01-02T15:04:05.000Z")

			// Create request
			req, err := http.NewRequest("GET", backendURL+"/api/v1/users/jobs/", nil)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create request: %v", err)))
				return
			}

			// Add since parameter to the API call
			q := req.URL.Query()
			q.Add("since", sinceTimestamp)
			req.URL.RawQuery = q.Encode()

			log.Debug(fmt.Sprintf("API request with since parameter: %s (translated to %s)", sinceFilter, sinceTimestamp))

			// Add authorization header
			req.Header.Add("Authorization", "Bearer "+creds["accessToken"])
			requestid.AddToRequest(req)

			// Send request
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to list jobs: %v", err)))
				return
			}
			defer resp.Body.Close()

			// Check status code
			if resp.StatusCode != http.StatusOK {
				log.Error(requestid.FormatError("Failed to list jobs. You may need to login again."))
				return
			}

			// Read and parse response
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to read response: %v", err)))
				return
			}

			var jobs []Job
			err = json.Unmarshal(body, &jobs)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse response: %v", err)))
				return
			}

			// Display jobs, filter by status and other criteria
			statusFilter, _ := cmd.Flags().GetString("status")
			clusterFilter, _ := cmd.Flags().GetString("cluster")
			regionFilter, _ := cmd.Flags().GetString("region")
			useTimestamps, _ := cmd.Flags().GetBool("timestamps")
			timezoneOffset, _ := cmd.Flags().GetString("timezone")

			// If timezone flag was used without a value, it gets "local" from NoOptDefVal
			if timezoneOffset == "local" {
				timezoneOffset = ""
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"Job ID", "Status", "Region", "Cluster", "Created At", "Duration"})
			table.SetBorder(false)
			table.SetCenterSeparator("---")
			table.SetColumnSeparator(" | ")
			table.SetHeaderLine(true)
			table.SetRowLine(false)

			// Determine which jobs to show based on status filter
			var showAllJobs bool
			var statusFilterActive bool
			if statusFilter != "" {
				statusFilterActive = true
				showAllJobs = (strings.ToLower(statusFilter) == "all" || strings.ToLower(statusFilter) == "any")
			} else {
				// Default: show all jobs when no status filter is provided
				showAllJobs = true
				statusFilterActive = false
			}

			// Populate the table
			hasRows := false
			for _, job := range jobs {
				// Apply status filtering if a specific status filter is provided
				if statusFilterActive && !showAllJobs {
					if !strings.Contains(strings.ToLower(job.Status), strings.ToLower(statusFilter)) {
						continue
					}
				}

				// Apply cluster name filtering
				if clusterFilter != "" {
					if !strings.Contains(strings.ToLower(job.ClusterName), strings.ToLower(clusterFilter)) {
						continue
					}
				}

				// Apply region filtering
				if regionFilter != "" {
					if !strings.Contains(strings.ToLower(job.Region), strings.ToLower(regionFilter)) {
						continue
					}
				}

				// Calculate job duration
				duration := timeutil.CalculateDuration(job.CreatedAt, job.CompletedAt)

				table.Append([]string{
					fmt.Sprintf("%v", job.ID),
					fmt.Sprintf("%v", job.Status),
					fmt.Sprintf("%v", job.Region),
					fmt.Sprintf("%v", job.ClusterName),
					formatTimestamp(job.CreatedAt, !useTimestamps, timezoneOffset),
					duration,
				})
				hasRows = true
			}

			// Display the table if there are rows
			if !hasRows {
				if statusFilterActive {
					log.Info("No jobs matched your filter criteria.")
				} else {
					log.Info("No jobs found.")
				}
			} else {
				// Build descriptive message based on filters
				var filterParts []string

				if statusFilterActive && !showAllJobs {
					filterParts = append(filterParts, fmt.Sprintf("status has '%s'", statusFilter))
				}

				if clusterFilter != "" {
					filterParts = append(filterParts, fmt.Sprintf("cluster has '%s'", clusterFilter))
				}

				if regionFilter != "" {
					filterParts = append(filterParts, fmt.Sprintf("region has '%s'", regionFilter))
				}

				if sinceFilter != "" {
					filterParts = append(filterParts, fmt.Sprintf("since %s ago", sinceFilter))
				} else {
					filterParts = append(filterParts, "since 24h ago")
				}

				var message string
				if len(filterParts) > 0 {
					message = fmt.Sprintf("Jobs (%s):", strings.Join(filterParts, ", "))
				} else {
					message = "Here is your jobs list:"
				}

				log.Info(message)
				table.Render()
			}

		},
	}

	// download subcommand
	downloadCmd := &cobra.Command{
		Use:   "download [job_id]",
		Short: "Download job results",
		Long:  "Download results from a completed job",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			log.Info("Running job download command")

			jobID := args[0]
			destination, _ := cmd.Flags().GetString("destination")

			// Create destination directory if it doesn't exist
			if !dirutil.IsValidDirectory(destination) {
				log.Info(fmt.Sprintf("Creating destination directory: %s", destination))
				err := os.MkdirAll(destination, os.ModePerm)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create destination directory: %v", err)))
					return
				}
			}

			// Check if the destination directory is empty
			isEmpty, err := dirutil.IsDirEmpty(destination)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to read destination directory: %v", err)))
				return
			}
			if !isEmpty {
				log.Error(requestid.FormatError(fmt.Sprintf("Destination directory '%s' on local workstation is not empty. Please set a different destination directory using the --destination flag or clear the existing directory.", destination)))
				return
			}

			// Get backend URL from environment or use default
			backendURL := os.Getenv("ACP_URL")
			if backendURL == "" {
				backendURL = "https://acp.prod.adviser.sh"
			}

			// Load credentials
			creds, err := credentials.LoadCredentials()
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to load credentials: %v", err)))
				return
			}
			if creds == nil || creds["accessToken"] == "" {
				log.Error(requestid.FormatError("Please log in to download job files"))
				return
			}

			// Verify if job_id is valid
			req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/jobs/%s/", backendURL, jobID), nil)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create request: %v", err)))
				return
			}

			req.Header.Add("Authorization", "Bearer "+creds["accessToken"])
			requestid.AddToRequest(req)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to get job details: %v", err)))
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				log.Error(requestid.FormatError("Failed to get job details to download output files."))
				if resp.StatusCode == http.StatusUnauthorized {
					log.Error(requestid.FormatError("You probably need to log in."))
				}
				return
			}

			// Read and parse job details
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to read response: %v", err)))
				return
			}

			var job map[string]interface{}
			err = json.Unmarshal(body, &job)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse job details: %v", err)))
				return
			}

			if job == nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Job with ID %s not found", jobID)))
				return
			}

			// Check which cloud provider was used
			cloudRaw, ok := job["cloud"].(string)
			if !ok {
				log.Error(requestid.FormatError("Could not determine cloud provider for job"))
				return
			}

			// Normalize cloud provider
			cloud := cloudutil.NormalizeCloudProvider(cloudRaw)

			// Handle AWS cloud
			if cloud == "aws" {
				// Validate credentials to ensure AWS keys are available
				valid, errMsg := credentials.ValidateCredentials()
				if !valid {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to validate credentials: %s", errMsg)))
					return
				}

				// Reload credentials after validation (which might have refreshed them)
				creds, err = credentials.LoadCredentials()
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to load updated credentials: %v", err)))
					return
				}

				// Set AWS environment variables
				os.Setenv("AWS_ACCESS_KEY_ID", creds["AWS_ACCESS_KEY_ID"])
				os.Setenv("AWS_SECRET_ACCESS_KEY", creds["AWS_SECRET_ACCESS_KEY"])
				os.Setenv("AWS_SESSION_TOKEN", creds["AWS_SESSION_TOKEN"])

				// Download files from S3
				bucketName := fmt.Sprintf("%v", job["bucket_name"])

				log.Debug(fmt.Sprintf("Downloading from AWS S3 bucket: %s", bucketName))

				// Get the region from job details
				jobRegion := fmt.Sprintf("%v", job["region"])
				if jobRegion == "" || jobRegion == "<nil>" {
					jobRegion = "us-west-2" // Fallback to default region
				}

				// Create an AWS session using the job's region
				sess, err := session.NewSession(&aws.Config{
					Region: aws.String(jobRegion),
				})
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create AWS session: %v", err)))
					return
				}

				// Create S3 service client
				svc := s3.New(sess)

				log.Info(fmt.Sprintf("Downloading files from S3 bucket: %s (region: %s) to %s", bucketName, jobRegion, destination))

				// Try to list objects in the bucket, with retry logic for region errors
				var objectNames []string
				err = svc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
					Bucket: aws.String(bucketName),
				}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
					log.Debug(fmt.Sprintf("S3 page contains %d objects", len(page.Contents)))
					for _, obj := range page.Contents {
						// Get the relative path and create directories if needed
						key := *obj.Key

						// Skip files named exactly "Adviser_Output_Directory"
						if filepath.Base(key) == "Adviser_Output_Directory" {
							log.Debug(fmt.Sprintf("Skipping file: %s (exact match 'Adviser_Output_Directory')", key))
							continue
						}

						objectNames = append(objectNames, *obj.Key)

						destPath := fmt.Sprintf("%s/%s", destination, key)

						// Create parent directories if they don't exist
						dir := destPath[:strings.LastIndex(destPath, "/")]
						if dir != "" {
							if err := os.MkdirAll(dir, 0755); err != nil {
								log.Error(requestid.FormatError(fmt.Sprintf("Failed to create directory %s: %v", dir, err)))
								continue
							}
						}

						// Create a new file for downloading
						file, err := os.Create(destPath)
						if err != nil {
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to create file %s: %v", destPath, err)))
							continue
						}

						// Download the S3 object content to the file
						result, err := svc.GetObject(&s3.GetObjectInput{
							Bucket: aws.String(bucketName),
							Key:    aws.String(key),
						})

						// If object retrieval fails, log and continue with next object
						if err != nil {
							file.Close()
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to download %s: %v", key, err)))
							continue
						}

						// Copy the S3 object content to the local file
						_, err = io.Copy(file, result.Body)
						result.Body.Close()
						file.Close()

						if err != nil {
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to save %s: %v", key, err)))
							continue
						}

						log.Debug(fmt.Sprintf("Downloaded: %s", key))
					}
					return true // Continue pagination
				})

				// Debug output to show what was found in the bucket
				log.Debug(fmt.Sprintf("S3 bucket scan complete. Found %d total objects: %v", len(objectNames), objectNames))
				if len(objectNames) == 0 {
					log.Warning(requestid.FormatWarning("No objects found in S3 bucket - the bucket appears to be empty"))
				}

				// Check for BucketRegionError and retry with correct region
				if err != nil {
					errStr := err.Error()

					// Look for BucketRegionError pattern: "bucket is in 'region' region"
					bucketRegionPattern := regexp.MustCompile(`bucket is in '([^']+)' region`)
					matches := bucketRegionPattern.FindStringSubmatch(errStr)

					if len(matches) >= 2 && strings.Contains(errStr, "BucketRegionError") {
						correctRegion := matches[1]
						log.Warning(requestid.FormatWarning(fmt.Sprintf("Job region '%s' was incorrect. Bucket is actually in '%s' region. Retrying with correct region.", jobRegion, correctRegion)))

						// Create new session with correct region
						retrySession, retryErr := session.NewSession(&aws.Config{
							Region: aws.String(correctRegion),
						})
						if retryErr != nil {
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to create AWS session with correct region %s: %v", correctRegion, retryErr)))
							return
						}

						// Create new S3 service client with correct region
						retrySvc := s3.New(retrySession)

						// Retry the operation
						var retryTotalObjects int
						var retryObjectNames []string
						err = retrySvc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
							Bucket: aws.String(bucketName),
						}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
							log.Debug(fmt.Sprintf("S3 retry page contains %d objects", len(page.Contents)))
							for _, obj := range page.Contents {
								retryTotalObjects++
								retryObjectNames = append(retryObjectNames, *obj.Key)
								// Get the relative path and create directories if needed
								key := *obj.Key
								destPath := fmt.Sprintf("%s/%s", destination, key)

								// Create parent directories if they don't exist
								dir := destPath[:strings.LastIndex(destPath, "/")]
								if dir != "" {
									if err := os.MkdirAll(dir, 0755); err != nil {
										log.Error(requestid.FormatError(fmt.Sprintf("Failed to create directory %s: %v", dir, err)))
										continue
									}
								}

								// Create a new file for downloading
								file, err := os.Create(destPath)
								if err != nil {
									log.Error(requestid.FormatError(fmt.Sprintf("Failed to create file %s: %v", destPath, err)))
									continue
								}

								// Download the S3 object content to the file
								result, err := retrySvc.GetObject(&s3.GetObjectInput{
									Bucket: aws.String(bucketName),
									Key:    aws.String(key),
								})

								// If object retrieval fails, log and continue with next object
								if err != nil {
									file.Close()
									log.Error(requestid.FormatError(fmt.Sprintf("Failed to download %s: %v", key, err)))
									continue
								}

								// Copy the S3 object content to the local file
								_, err = io.Copy(file, result.Body)
								result.Body.Close()
								file.Close()

								if err != nil {
									log.Error(requestid.FormatError(fmt.Sprintf("Failed to save %s: %v", key, err)))
									continue
								}

								log.Debug(fmt.Sprintf("Downloaded: %s", key))
							}
							return true // Continue pagination
						})

						// Debug output for retry operation
						log.Debug(fmt.Sprintf("S3 retry bucket scan complete. Found %d total objects: %v", retryTotalObjects, retryObjectNames))
						if retryTotalObjects == 0 {
							log.Warning(requestid.FormatWarning("No objects found in S3 bucket during retry - the bucket appears to be empty"))
						}

						if err != nil {
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to list objects in bucket %s even with correct region %s: %v", bucketName, correctRegion, err)))
							return
						}
					} else {
						log.Error(requestid.FormatError(fmt.Sprintf("Failed to list objects in bucket %s: %v", bucketName, err)))
						return
					}
				}

				if len(objectNames) > 0 {
					log.Info(fmt.Sprintf("Received %d objects from AWS storage to local directory '%s'.", len(objectNames), destination))
				} else {
					log.Info(fmt.Sprintf("No files to download from S3 bucket %s - bucket is empty", bucketName))
				}
			} else if cloud == "azure" {
				// Get Azure credentials from backend
				azureReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/get-azure-credential/", backendURL), nil)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create Azure credentials request: %v", err)))
					return
				}

				azureReq.Header.Add("Authorization", "Bearer "+creds["accessToken"])
				requestid.AddToRequest(azureReq)

				azureResp, err := client.Do(azureReq)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to get Azure credentials: %v", err)))
					return
				}
				defer azureResp.Body.Close()

				if azureResp.StatusCode != http.StatusOK {
					log.Error(requestid.FormatError("Failed to get Azure credentials from the backend"))
					if azureResp.StatusCode == http.StatusUnauthorized {
						log.Error(requestid.FormatError("Please log in again"))
					}
					return
				}

				azureBody, err := io.ReadAll(azureResp.Body)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to read Azure credentials response: %v", err)))
					return
				}

				var azureCred map[string]interface{}
				err = json.Unmarshal(azureBody, &azureCred)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse Azure credentials: %v", err)))
					return
				}

				// Set Azure environment variables
				tenantID := fmt.Sprintf("%v", azureCred["azureTenantId"])
				clientID := fmt.Sprintf("%v", azureCred["azureClientId"])
				clientSecret := fmt.Sprintf("%v", azureCred["azureClientSecret"])
				subscriptionID := fmt.Sprintf("%v", azureCred["azureSubscriptionId"])

				os.Setenv("AZURE_TENANT_ID", tenantID)
				os.Setenv("AZURE_CLIENT_ID", clientID)
				os.Setenv("AZURE_CLIENT_SECRET", clientSecret)
				os.Setenv("AZURE_SUBSCRIPTION_ID", subscriptionID)

				storageAccount := fmt.Sprintf("%v", job["azure_storage_account"])
				bucketName := fmt.Sprintf("%v", job["bucket_name"])
				log.Debug(fmt.Sprintf("Downloading %s from Azure storage account: %s", bucketName, storageAccount))
				accountURL := fmt.Sprintf("https://%v.blob.core.windows.net", storageAccount)

				// Create a new service client with token credential
				credential, err := azidentity.NewDefaultAzureCredential(nil)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create Azure credential: %v", err)))

					// Debug log Azure credentials on failure
					log.Debug(fmt.Sprintf("Azure credentials used for failed credential creation:"))
					log.Debug(fmt.Sprintf("  AZURE_TENANT_ID: %s", tenantID))
					log.Debug(fmt.Sprintf("  AZURE_CLIENT_ID: %s", clientID))
					log.Debug(fmt.Sprintf("  AZURE_CLIENT_SECRET: %s", maskAzureSecret(clientSecret)))
					log.Debug(fmt.Sprintf("  AZURE_SUBSCRIPTION_ID: %s", subscriptionID))

					return
				}

				client, err := azblob.NewClient(accountURL, credential, nil)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create Azure blob client: %v", err)))

					// Debug log Azure credentials on failure
					log.Debug(fmt.Sprintf("Azure credentials used for failed blob client creation:"))
					log.Debug(fmt.Sprintf("  AZURE_TENANT_ID: %s", tenantID))
					log.Debug(fmt.Sprintf("  AZURE_CLIENT_ID: %s", clientID))
					log.Debug(fmt.Sprintf("  AZURE_CLIENT_SECRET: %s", maskAzureSecret(clientSecret)))
					log.Debug(fmt.Sprintf("  AZURE_SUBSCRIPTION_ID: %s", subscriptionID))
					log.Debug(fmt.Sprintf("  Account URL: %s", accountURL))

					return
				}

				totalObjects := downloadAllBlobs(client, bucketName, destination)
				if totalObjects > 0 {
					log.Info(fmt.Sprintf("Received %d objects from Azure storage to local directory '%s'.", totalObjects, destination))
				}

			} else {
				log.Error(requestid.FormatError(fmt.Sprintf("Unsupported cloud provider: %s", cloud)))
				return
			}
		},
	}

	// Add flags
	listCmd.Flags().String("status", "", "Filter jobs by status ('all' or 'any' to show all statuses)")
	listCmd.Flags().String("cluster", "", "Filter jobs by cluster name (substring match)")
	listCmd.Flags().String("region", "", "Filter jobs by region (substring match)")
	listCmd.Flags().Bool("timestamps", false, "Show raw timestamps instead of relative time")
	listCmd.Flags().StringP("timezone", "z", "", "Timezone offset for timestamps (e.g., '+02:30', '-06:00'). Defaults to local timezone if flag is used without value")
	listCmd.Flags().String("since", "", "Show jobs from this far back (e.g., '8h30m', '1d16h', '2 days 18 hours'). Defaults to 24h if not specified")

	// Make timezone flag optional by allowing it to be called without a value (defaults to local)
	listCmd.Flags().Lookup("timezone").NoOptDefVal = "local"

	downloadCmd.Flags().String("destination", "output", "Destination directory to save downloaded files")

	// Add all subcommands to the job command
	jobCmd.AddCommand(listCmd)
	jobCmd.AddCommand(downloadCmd)

	return jobCmd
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
