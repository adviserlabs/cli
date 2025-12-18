package richstreamer

import (
	"bufio"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/esdandreu/tapioca"
	tapiocaprogress "github.com/esdandreu/tapioca/progress"
	"golang.org/x/term"
)

// JobResult represents the outcome of a job execution
type JobResult struct {
	Success   bool
	ClusterID string // Extracted from the stream
	JobID     string // Extracted from the stream
}

var (
	clusterIDRegex = regexp.MustCompile(`adviser-org-\d+-clst-(\d+)`)
	jobIDRegex     = regexp.MustCompile(`Job (\d+):`)
)

var execStates = map[string]float64{
	"Running on cluster":             0.05,
	"Syncing files.":                 0.1,
	"Syncing workdir":                0.25,
	"Job submitted":                  0.5,
	"Waiting for task resources":     0.9,
	"Job started. Streaming logs...": 1.0,
}

var launchStates = map[string]float64{
	"Creating cluster":               0.1, // adviser cluster create
	"Creating temporary cluster":     0.1, // adviser run
	"Verifying bucket for storage":   0.15,
	"The cluster will be torn down":  0.2,
	"Launching on":                   0.25,
	"Instance is up.":                0.5, // --num-nodes 1
	"Instances are up.":              0.5, // --num-nodes N
	"Syncing files.":                 0.7,
	"Syncing workdir":                0.75, // adviser cluster create
	"Mounting":                       0.75, // adviser run
	"Setup detached.":                0.85,
	"Job submitted":                  0.9,
	"Waiting for task resources":     0.95,
	"Job started. Streaming logs...": 1.0,
}

// StreamRealtime processes an HTTP response stream in real-time with stateful rich formatting
// This handles the case where lines arrive over time and progress should overwrite
// If clusterID is provided, enables progress tracking for cluster and job operations
// Returns JobResult indicating if the job completed successfully based on backend messages
func StreamRealtime(reader io.Reader, clusterID string) (*JobResult, error) {
	var program *tapioca.Program
	scanner := bufio.NewScanner(reader)

	if term.IsTerminal(int(os.Stdout.Fd())) {
		program = tapioca.NewProgram(tapiocaprogress.New(progress.WithSolidFill(string(lipgloss.Color("2")))))
		defer program.QuitAndWait()

		program.GoRun(func(_ tea.Model, _ error) {
			// We weren't done scanning, assume Ctrl+C
			if scanner.Scan() {
				os.Exit(1)
			}
		})
	}

	var w io.Writer = os.Stdout
	if program != nil {
		w = program
	}

	streamer := NewStatefulStreamer(w)
	success := false

	states := launchStates
	if clusterID != "" {
		states = execStates
	}

	var jobID string

	for scanner.Scan() {
		line := scanner.Text()
		streamer.ProcessLine(line)

		if clusterID == "" {
			if matches := clusterIDRegex.FindStringSubmatch(line); len(matches) == 2 {
				clusterID = matches[1]
				if strings.Contains(line, "Running on cluster") {
					states = execStates
				}
			}
		}

		if jobID == "" {
			if matches := jobIDRegex.FindStringSubmatch(line); len(matches) == 2 {
				jobID = matches[1]
			}
		}

		// Track progress based on specific messages
		for substring, percent := range states {
			if strings.Contains(line, substring) {
				if program != nil {
					program.Send(percent)
				}
				break
			}
		}

		if strings.Contains(line, "Job finished (status: SUCCEEDED)") {
			success = true
		}
	}

	streamer.Finish()

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	result := &JobResult{
		Success:   success,
		ClusterID: clusterID,
		JobID:     jobID,
	}

	return result, nil
}
