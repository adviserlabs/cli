package richstreamer

import (
	"bufio"
	"io"
	"strings"
)

// JobResult represents the outcome of a job execution
type JobResult struct {
	Success bool
	Error   error
}

// StreamRealtime processes an HTTP response stream in real-time with stateful rich formatting
// This handles the case where lines arrive over time and progress should overwrite
// Returns JobResult indicating if the job completed successfully based on backend messages
func StreamRealtime(reader io.Reader) JobResult {
	streamer := NewStatefulStreamer()
	scanner := bufio.NewScanner(reader)

	jobSuccessful := true // Assume success unless we see failure indicators

	// Process each line as it arrives
	for scanner.Scan() {
		line := scanner.Text()
		streamer.ProcessLine(line)

		// Check for job failure indicators in the stream
		lowerLine := strings.ToLower(line)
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

	if err := scanner.Err(); err != nil {
		return JobResult{Success: false, Error: err}
	}

	return JobResult{Success: jobSuccessful, Error: nil}
}
