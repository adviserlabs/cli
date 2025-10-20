package richstreamer

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ASCII character mapping for rich tags
var richTagMapping = map[string]string{
	"rich_init":   "|",
	"rich_update": "+",
	"rich_start":  ">",
	"rich_exit":   "-",
}

// Progress characters that should overwrite each other
var progressChars = map[string]bool{
	"|": true,
	"+": true,
	">": true,
}

// StatefulStreamer maintains state between individual line processing calls
type StatefulStreamer struct {
	io.Writer
	lastProgressChar string
	hasProgressLine  bool
}

// NewStatefulStreamer creates a new stateful line processor
func NewStatefulStreamer(w io.Writer) *StatefulStreamer {
	return &StatefulStreamer{Writer: w}
}

// ProcessLine processes a single line and maintains progress state
func (s *StatefulStreamer) ProcessLine(line string) {
	if simpleContainsRichPayload(line) {
		// Parse rich content with ASCII characters
		richType, message := parseRichPayloadASCII(line)
		if richType != "" {
			char := richTagMapping[richType]
			display := fmt.Sprintf("%s %s", char, simpleTitleStyle.Render(message))

			// Check if this should overwrite previous progress
			if s.hasProgressLine && progressChars[char] && progressChars[s.lastProgressChar] {
				// Overwrite the previous line
				_, _ = s.Write([]byte("\r" + display))
				// Clear any remaining characters from the previous line
				_, _ = s.Write([]byte("\033[K"))
				s.lastProgressChar = char
			} else {
				// New line or different type of message
				if s.hasProgressLine {
					_, _ = s.Write([]byte("\n")) // Complete the previous progress line
				}

				// Output the new content
				_, _ = s.Write([]byte(display))

				// If this is a progress character, don't add newline yet
				if progressChars[char] {
					s.hasProgressLine = true
					s.lastProgressChar = char
				} else {
					_, _ = s.Write([]byte("\n")) // Add newline for non-progress messages
					s.hasProgressLine = false
					s.lastProgressChar = ""
				}
			}
		}
	} else if strings.TrimSpace(line) != "" {
		// Regular log line - overwrite any pending progress line
		if s.hasProgressLine {
			// Overwrite the progress line with this regular content
			_, _ = s.Write([]byte("\r"))
			s.displayLine(line)
			s.hasProgressLine = false
			s.lastProgressChar = ""
		} else {
			// No pending progress, just display normally
			s.displayLine(line)
		}
	}
}

// Finish completes any pending progress line
func (s *StatefulStreamer) Finish() {
	if s.hasProgressLine {
		_, _ = s.Write([]byte("\n"))
		s.hasProgressLine = false
		s.lastProgressChar = ""
	}
}

func (s *StatefulStreamer) displayLine(line string) {
	trimmed := strings.TrimSpace(line)

	// Check for common patterns and style accordingly
	if strings.Contains(strings.ToLower(line), "error") ||
		strings.Contains(strings.ToLower(line), "failed") ||
		strings.Contains(strings.ToLower(line), "exception") {
		_, _ = s.Write([]byte(simpleErrorStyle.Render("! " + trimmed)))
	} else if strings.HasPrefix(strings.TrimSpace(line), "✓") {
		_, _ = s.Write([]byte(simpleSuccessStyle.Render(trimmed)))
	} else if strings.HasPrefix(trimmed, "INFO:") {
		// Style INFO logs differently
		_, _ = s.Write([]byte(simpleInfoStyle.Render("I " + strings.TrimPrefix(trimmed, "INFO:"))))
	} else if strings.HasPrefix(trimmed, "WARNING:") || strings.HasPrefix(trimmed, "WARN:") {
		_, _ = s.Write([]byte(lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Render("W " + trimmed)))
	} else {
		// Regular line, just print with slight styling
		_, _ = s.Write([]byte(trimmed))
	}
	_, _ = s.Write([]byte("\n"))
}

// Global instance for simple usage
var globalStreamer = NewStatefulStreamer(os.Stdout)

// ProcessLineGlobal processes a single line using the global streamer instance
func ProcessLineGlobal(line string) {
	globalStreamer.ProcessLine(line)
}

// FinishGlobal completes any pending progress line using the global instance
func FinishGlobal() {
	globalStreamer.Finish()
}

// parseRichPayloadASCII extracts rich type and message from sky-payload format
func parseRichPayloadASCII(payload string) (richType, message string) {
	// Extract sky-payload content using the existing regex
	parsed := simpleParseRichPayload(payload)
	if parsed.message == "" {
		return "", ""
	}

	// Determine rich type from the payload content
	if strings.Contains(payload, "rich_init") {
		return "rich_init", parsed.message
	} else if strings.Contains(payload, "rich_update") {
		return "rich_update", parsed.message
	} else if strings.Contains(payload, "rich_start") {
		return "rich_start", parsed.message
	} else if strings.Contains(payload, "rich_exit") {
		return "rich_exit", "Task completed"
	}

	return "", ""
}
