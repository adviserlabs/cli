package richstreamer

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/adviserlabs/cli/golang/utils/envutil"
)

// StreamRealtimeWithProgress processes an HTTP response stream with progress tracking
// clusterID can be provided, or will be extracted from the stream
func StreamRealtimeWithProgress(reader io.Reader, initialClusterID string) JobResult {
	streamer := NewStatefulStreamer()
	scanner := bufio.NewScanner(reader)

	jobSuccessful := true
	progress := 1 // Start at 1%
	initializingCount := 0
	clusterID := initialClusterID

	updateProgress := func(newProgress int) {
		if clusterID != "" && newProgress != progress {
			progress = newProgress
			progressKey := fmt.Sprintf("CLUSTER_%s_PROGRESS", clusterID)
			envutil.UpdateEnvValue(progressKey, strconv.Itoa(progress))
			// Debug logging
			if os.Getenv("DEBUG") != "" {
				log.Printf("Progress update: %s = %d%%", progressKey, progress)
			}
		}
	}

	// Set initial progress if we have a cluster ID
	if clusterID != "" {
		updateProgress(1)
	}

	// Process each line as it arrives
	for scanner.Scan() {
		line := scanner.Text()
		streamer.ProcessLine(line)
		
		// Debug logging - show all lines when DEBUG is set
		if os.Getenv("DEBUG") != "" {
			log.Printf("Stream line: %s", line)
		}

		// Extract cluster ID if we don't have one yet
		if clusterID == "" {
			// Look for various patterns that might contain cluster ID
			patterns := []string{
				`(?i)(?:cluster\s*(?:id|#)?\s*:?\s*)(\d+)`,        // "Cluster ID: 1234"
				`(?i)(?:cluster[-_])(\d+)`,                        // "cluster-1234" or "cluster_1234"
				`(?i)(?:id\s*:?\s*)(\d+)`,                         // "ID: 1234" or "id 1234"
				`(?i)(?:#)(\d+)`,                                  // "#1234"
				`\b(\d{3,})\b`,                                    // Any 3+ digit number as fallback
			}
			
			for _, pattern := range patterns {
				clusterIDRegex := regexp.MustCompile(pattern)
				if matches := clusterIDRegex.FindStringSubmatch(line); len(matches) > 1 {
					clusterID = matches[1]
					// Debug logging
					if os.Getenv("DEBUG") != "" {
						log.Printf("Extracted cluster ID: %s from line: %s", clusterID, line)
					}
					updateProgress(1) // Set initial progress now that we have an ID
					break
				}
			}
		}

		// Track progress based on specific messages
		lowerLine := strings.ToLower(line)

		// Update progress based on streaming messages
		if strings.Contains(lowerLine, "starting cluster creation") {
			if os.Getenv("DEBUG") != "" {
				log.Printf("Found 'starting cluster creation' - updating to 5%%")
			}
			updateProgress(5)
		} else if strings.Contains(lowerLine, "launch command completed") {
			if os.Getenv("DEBUG") != "" {
				log.Printf("Found 'launch command completed' - updating to 20%%")
			}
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

		// Check for job failure indicators in the stream
		if strings.Contains(lowerLine, "! error:") && strings.Contains(lowerLine, "failed") {
			jobSuccessful = false
		}
		if strings.Contains(lowerLine, "! info: job failed") {
			jobSuccessful = false
		}
		if strings.Contains(lowerLine, "exit code") && !strings.Contains(lowerLine, "exit code 0") {
			jobSuccessful = false
		}
		// Check for general error/failure keywords
		if strings.Contains(lowerLine, "error:") || strings.Contains(lowerLine, "failed") {
			jobSuccessful = false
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