package test

import (
	"io"
	"testing"
	"time"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

// SlowReader simulates a streaming HTTP response that sends lines over time
type SlowReader struct {
	lines    []string
	current  int
	position int
}

func NewSlowReader(lines []string) *SlowReader {
	return &SlowReader{
		lines:   lines,
		current: 0,
	}
}

func (sr *SlowReader) Read(p []byte) (n int, err error) {
	if sr.current >= len(sr.lines) {
		return 0, io.EOF
	}

	// Get the current line with newline
	currentLine := sr.lines[sr.current] + "\n"

	// If we're starting a new line, add a delay to simulate network
	if sr.position == 0 {
		time.Sleep(500 * time.Millisecond)
	}

	// Copy bytes from current position in current line
	remaining := len(currentLine) - sr.position
	toCopy := len(p)
	if toCopy > remaining {
		toCopy = remaining
	}

	copy(p, currentLine[sr.position:sr.position+toCopy])
	sr.position += toCopy

	// If we've finished this line, move to next
	if sr.position >= len(currentLine) {
		sr.current++
		sr.position = 0
	}

	return toCopy, nil
}

func TestRealtimeSimulation(t *testing.T) {
	println("=== Testing Real-time HTTP-like Streaming ===")
	println("This simulates how lines arrive from an HTTP stream...")
	println()

	lines := []string{
		`INFO:private_skypilot.sky.execution:The cluster will be torn down after 1 minutes of idleness.`,
		`<sky-payload>"<rich_init>[bold cyan]Optimizing[/]</rich_init>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (1/3 - initializing)[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (2/3 - dependencies)[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (3/3 - runtime)[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Launching - Checking instance status[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_start>[bold cyan]Running setup[/]</rich_start>"</sky-payload>`,
		`Setup completed successfully.`,
		`<sky-payload>"<rich_exit></rich_exit>"</sky-payload>`,
	}

	println("=== Processing with StreamRealtime ===")
	reader := NewSlowReader(lines)
	err := richstreamer.StreamRealtime(reader)
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	println()
	println("=== Expected: Progress lines should overwrite each other ===")
}
