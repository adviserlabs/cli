package richstreamer

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/adviserlabs/cli/golang/utils/envutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
)

// JobResult represents the outcome of a job execution
type JobResult struct {
	Success bool
	Error   error
}

// StreamRealtime processes an HTTP response stream in real-time with stateful rich formatting
// This handles the case where lines arrive over time and progress should overwrite
// If clusterID is provided, enables progress tracking for cluster and job operations
// Returns JobResult indicating if the job completed successfully based on backend messages
func StreamRealtime(reader io.Reader, clusterID ...string) JobResult {
	log := logger.GetLogger()
	streamer := NewStatefulStreamer()
	scanner := bufio.NewScanner(reader)

	jobSuccessful := true
	progress := 1 // Start at 1%
	initializingCount := 0
	actualClusterID := ""
	jobID := ""
	jobCompleted := false // Track if we've already processed job completion

	// Extract cluster ID if provided
	if len(clusterID) > 0 {
		actualClusterID = clusterID[0]
		log.Debug(fmt.Sprintf("StreamRealtime started with clusterID: %s", actualClusterID))
	}

	updateProgress := func(newProgress int) {
		if actualClusterID != "" && newProgress != progress {
			progress = newProgress
			progressKey := fmt.Sprintf("CLUSTER_%s_PROGRESS", actualClusterID)
			envutil.UpdateClusterValue(actualClusterID, progressKey, strconv.Itoa(progress))
			// Debug logging
			log.Debug(fmt.Sprintf("Progress update: %s = %d%%", progressKey, progress))
		}
	}

	updateJobProgress := func(newProgress int) {
		if jobID != "" && actualClusterID != "" {
			progressKey := fmt.Sprintf("CLUSTER_%s_JOB_%s_PROGRESS", actualClusterID, jobID)
			log.Debug(fmt.Sprintf("Updating job progress: %s = %d%%", progressKey, newProgress))
			err := envutil.UpdateClusterValue(actualClusterID, progressKey, strconv.Itoa(newProgress))
			if err != nil {
				log.Debug(fmt.Sprintf("Error updating job progress: %v", err))
			} else {
				log.Debug("Successfully updated job progress in cluster file")
			}
		} else {
			log.Debug(fmt.Sprintf("Cannot update job progress - missing jobID (%s) or clusterID (%s)", jobID, actualClusterID))
		}
	}

	removeJobProgress := func() {
		if jobID != "" && actualClusterID != "" {
			progressKey := fmt.Sprintf("CLUSTER_%s_JOB_%s_PROGRESS", actualClusterID, jobID)
			log.Debug(fmt.Sprintf("Removing completed job progress: %s", progressKey))
			err := envutil.RemoveClusterValue(actualClusterID, progressKey)
			if err != nil {
				log.Debug(fmt.Sprintf("Error removing job progress: %v", err))
			} else {
				log.Debug("Successfully removed completed job progress from cluster file")
			}
		}
	}

	// Set initial progress if we have a cluster ID
	if actualClusterID != "" {
		updateProgress(1)
	}

	// Process each line as it arrives
	for scanner.Scan() {
		line := scanner.Text()
		streamer.ProcessLine(line)

		// Debug logging - show all lines when DEBUG is set
		log.Debug(fmt.Sprintf("Stream line: %s", line))

		// Track progress based on specific messages
		lowerLine := strings.ToLower(line)

		// Extract cluster ID if we don't have one yet
		if actualClusterID == "" {
			// First priority: Look for cluster_name: pattern
			if strings.Contains(lowerLine, "cluster_name:") {
				// Extract cluster ID from cluster_name: adviser-org-25-clst-251 format
				clusterNameRegex := regexp.MustCompile(`(?i)cluster_name:\s*[^\s]*-clst-(\d+)`)
				if matches := clusterNameRegex.FindStringSubmatch(line); len(matches) > 1 {
					actualClusterID = matches[1]
					log.Debug(fmt.Sprintf("Extracted cluster ID: %s from cluster_name line: %s", actualClusterID, line))
					updateProgress(1) // Set initial progress now that we have an ID
				}
			} else {
				// Fallback patterns (excluding the problematic 3+ digit fallback)
				patterns := []string{
					`(?i)(?:cluster\s*(?:id|#)\s*:?\s*)(\d+)`, // "Cluster ID: 1234"
					`(?i)(?:cluster[-_])(\d+)`,                // "cluster-1234" or "cluster_1234"
					`(?i)(?:id\s*:?\s*)(\d+)`,                 // "ID: 1234" or "id 1234"
					`(?i)(?:#)(\d+)`,                          // "#1234"
				}

				for _, pattern := range patterns {
					clusterIDRegex := regexp.MustCompile(pattern)
					if matches := clusterIDRegex.FindStringSubmatch(line); len(matches) > 1 {
						// Additional validation: skip if it looks like a line number (e.g., "file.py:137")
						if !strings.Contains(line, ".py:") && !strings.Contains(line, ".go:") && !strings.Contains(line, ".java:") {
							actualClusterID = matches[1]
							log.Debug(fmt.Sprintf("Extracted cluster ID: %s from line: %s", actualClusterID, line))
							updateProgress(1) // Set initial progress now that we have an ID
							break
						}
					}
				}
			}
		}

		// Extract job ID if we don't have one yet
		if jobID == "" && strings.Contains(lowerLine, "job submitted, id") {
			// Look for "Job submitted, ID: Adviser-772" pattern and extract just the numeric part
			jobIDRegex := regexp.MustCompile(`(?i)job\s+submitted,\s+id\s*:?\s*[A-Za-z]*-?(\d+)`)
			if matches := jobIDRegex.FindStringSubmatch(line); len(matches) > 1 {
				jobID = matches[1]
				// Debug logging
				log.Debug(fmt.Sprintf("Extracted job ID: %s from line: %s", jobID, line))
				log.Debug(fmt.Sprintf("ClusterID: %s, JobID: %s - attempting job progress update", actualClusterID, jobID))
				updateJobProgress(10) // Set initial job progress
			} else {
				// Debug - log when regex doesn't match
				log.Debug(fmt.Sprintf("Job ID regex did not match line: %s", line))
			}
		}

		// Update progress based on streaming messages
		if strings.Contains(lowerLine, "starting cluster creation") {
			log.Debug("Found 'starting cluster creation' - updating to 5%")
			updateProgress(5)
		} else if strings.Contains(lowerLine, "launch command completed") {
			log.Debug("Found 'launch command completed' - updating to 20%")
			updateProgress(20)
		} else if strings.Contains(lowerLine, "is still initializing") {
			if initializingCount == 0 {
				// First "is still initializing" -> 30%
				initializingCount = 1
				updateProgress(30)
			} else {
				// Subsequent "is still initializing"
				if progress < 70 {
					// Add 10 each time until 70%
					newProgress := progress + 10
					if newProgress > 70 {
						newProgress = 70
					}
					updateProgress(newProgress)
					initializingCount++
				} else if progress < 95 {
					// After 70%, add 5 each time until 95%
					newProgress := progress + 5
					if newProgress > 95 {
						newProgress = 95
					}
					updateProgress(newProgress)
				}
				// Don't increment past 95% until completion
			}
		} else if strings.Contains(lowerLine, "creation completed successfully") ||
			strings.Contains(lowerLine, "cluster creation completed") ||
			strings.Contains(lowerLine, "successfully created") {
			updateProgress(100)
		}

		// Job progress tracking
		if jobID != "" {
			if strings.Contains(lowerLine, "syncing files") {
				updateJobProgress(20)
			} else if strings.Contains(lowerLine, "waiting for task resources") {
				updateJobProgress(30)
			} else if strings.Contains(lowerLine, "job started. streaming logs") {
				updateJobProgress(35)
			} else if strings.Contains(lowerLine, "adviser job percent complete") {
				// Extract percentage from "Adviser job percent complete=NNN"
				percentRegex := regexp.MustCompile(`(?i)adviser\s+job\s+percent\s+complete\s*=\s*(\d+)`)
				if matches := percentRegex.FindStringSubmatch(line); len(matches) > 1 {
					if percent, err := strconv.Atoi(matches[1]); err == nil {
						jobProgress := 35 + (percent / 2) // 35 + (NNN/2)
						if jobProgress > 90 {
							jobProgress = 90 // Cap at 90 until job finished
						}
						updateJobProgress(jobProgress)
					}
				}
			} else if strings.Contains(lowerLine, "job finished") {
				updateJobProgress(90)
			} else if strings.Contains(lowerLine, "seconds for storage sync to complete") {
				updateJobProgress(95)
			} else if strings.Contains(lowerLine, "storage sync wait period completed") {
				updateJobProgress(100)
				// Job completed successfully, remove progress entry
				if !jobCompleted {
					jobCompleted = true
					removeJobProgress()
				}
			}
		}

		// Check for job failure indicators in the stream
		if strings.Contains(lowerLine, "! error:") && strings.Contains(lowerLine, "failed") {
			jobSuccessful = false
			if !jobCompleted {
				jobCompleted = true
				removeJobProgress()
			}
		}
		if strings.Contains(lowerLine, "! info: job failed") {
			jobSuccessful = false
			if !jobCompleted {
				jobCompleted = true
				removeJobProgress()
			}
		}
		if strings.Contains(lowerLine, "exit code") && !strings.Contains(lowerLine, "exit code 0") {
			jobSuccessful = false
			if !jobCompleted {
				jobCompleted = true
				removeJobProgress()
			}
		}
		// Check for general error/failure keywords
		if strings.Contains(lowerLine, "error:") || strings.Contains(lowerLine, "failed") {
			jobSuccessful = false
			// Don't remove progress here as this is too general and might trigger multiple times
		}
	}

	// Complete any pending progress line
	streamer.Finish()

	// If job failed, we might want to keep the progress as-is or mark it as failed
	// For now, we'll leave the progress at whatever it was when it failed

	if err := scanner.Err(); err != nil {
		return JobResult{Success: false, Error: err}
	}

	return JobResult{Success: jobSuccessful, Error: nil}
}
