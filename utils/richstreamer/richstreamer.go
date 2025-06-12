package richstreamer

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("6")) // Cyan

	successStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("2")) // Green

	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("1")) // Red

	infoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("4")) // Blue
)

type StreamModel struct {
	spinner    spinner.Model
	message    string
	done       bool
	logs       []string
	reader     io.Reader
	showLogs   bool
	maxLogs    int
	errorOccurred bool
}

type richPayloadMsg string
type rawLineMsg string
type doneMsg struct {
	success bool
	error   error
}

// NewStreamer creates a new rich streamer that can parse sky-payload rich markup
func NewStreamer(reader io.Reader) *StreamModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))

	return &StreamModel{
		spinner:  s,
		message:  "Starting...",
		reader:   reader,
		showLogs: true,
		maxLogs:  10,
		logs:     []string{},
	}
}

// SetShowLogs controls whether to show the log history
func (m *StreamModel) SetShowLogs(show bool) {
	m.showLogs = show
}

// SetMaxLogs sets the maximum number of log lines to keep in history
func (m *StreamModel) SetMaxLogs(max int) {
	m.maxLogs = max
}

func (m StreamModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.readLines(),
	)
}

func (m *StreamModel) readLines() tea.Cmd {
	return func() tea.Msg {
		scanner := bufio.NewScanner(m.reader)
		if scanner.Scan() {
			line := scanner.Text()
			if containsRichPayload(line) {
				return richPayloadMsg(line)
			} else if strings.TrimSpace(line) != "" {
				return rawLineMsg(line)
			}
			// Continue reading if line was empty
			return m.readLines()()
		}
		
		if err := scanner.Err(); err != nil {
			return doneMsg{success: false, error: err}
		}
		
		return doneMsg{success: !m.errorOccurred, error: nil}
	}
}

func (m StreamModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil

	case richPayloadMsg:
		parsed := parseRichPayload(string(msg))
		if parsed.message != "" {
			m.message = parsed.message
			if parsed.display != "" {
				m.addLog(parsed.display)
			}
		}
		return m, m.readLines()

	case rawLineMsg:
		line := string(msg)
		
		// Check for common error patterns
		if strings.Contains(strings.ToLower(line), "error") ||
		   strings.Contains(strings.ToLower(line), "failed") ||
		   strings.Contains(strings.ToLower(line), "exception") {
			m.errorOccurred = true
			m.addLog(errorStyle.Render("❌ " + line))
		} else if strings.Contains(line, "✓") || strings.Contains(strings.ToLower(line), "success") {
			m.addLog(successStyle.Render(line))
		} else {
			m.addLog(infoStyle.Render(line))
		}
		return m, m.readLines()

	case doneMsg:
		m.done = true
		if msg.error != nil {
			m.message = "Error occurred"
			m.addLog(errorStyle.Render(fmt.Sprintf("❌ Error: %v", msg.error)))
		} else if msg.success {
			m.message = "Complete"
		} else {
			m.message = "Finished with errors"
		}
		return m, tea.Quit

	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
}

func (m StreamModel) View() string {
	var output strings.Builder

	if m.done {
		if m.errorOccurred {
			output.WriteString(errorStyle.Render("❌ Operation completed with errors\n\n"))
		} else {
			output.WriteString(successStyle.Render("✅ Operation completed successfully\n\n"))
		}
	} else {
		// Show current status with spinner
		output.WriteString(fmt.Sprintf("%s %s\n\n",
			m.spinner.View(),
			titleStyle.Render(m.message)))
	}

	// Show recent logs
	if m.showLogs && len(m.logs) > 0 {
		startIdx := 0
		if len(m.logs) > m.maxLogs {
			startIdx = len(m.logs) - m.maxLogs
		}

		for _, log := range m.logs[startIdx:] {
			output.WriteString(log + "\n")
		}
		output.WriteString("\n")
	}

	if !m.done {
		output.WriteString(lipgloss.NewStyle().Faint(true).Render("Press 'q' or Ctrl+C to quit"))
	}

	return output.String()
}

func (m *StreamModel) addLog(log string) {
	m.logs = append(m.logs, log)
	
	// Keep only the most recent logs to prevent memory issues
	if len(m.logs) > m.maxLogs*2 {
		m.logs = m.logs[m.maxLogs:]
	}
}

type ParsedRich struct {
	message string
	display string
}

func containsRichPayload(line string) bool {
	return strings.Contains(line, "<sky-payload>")
}

func parseRichPayload(payload string) ParsedRich {
	// Extract sky-payload content
	payloadRegex := regexp.MustCompile(`<sky-payload>"([^"]*)"</sky-payload>`)
	matches := payloadRegex.FindStringSubmatch(payload)
	if len(matches) < 2 {
		return ParsedRich{}
	}

	content := matches[1]

	// Handle different rich types
	if strings.Contains(content, "<rich_init>") {
		return parseRichContent(content, "🚀", "Initializing")
	} else if strings.Contains(content, "<rich_update>") {
		return parseRichContent(content, "⏳", "Updating")
	} else if strings.Contains(content, "<rich_start>") {
		return parseRichContent(content, "▶️", "Starting")
	} else if strings.Contains(content, "<rich_exit>") {
		return ParsedRich{
			message: "Complete",
			display: successStyle.Render("✅ Task completed"),
		}
	}

	return ParsedRich{}
}

func parseRichContent(content, emoji, defaultMessage string) ParsedRich {
	// Remove rich tags
	cleanContent := regexp.MustCompile(`</?rich_\w+>`).ReplaceAllString(content, "")

	// Parse rich markup like [bold cyan]text[/]
	boldCyanRegex := regexp.MustCompile(`\[bold cyan\](.*?)\[/\]`)
	matches := boldCyanRegex.FindStringSubmatch(cleanContent)

	if len(matches) > 1 {
		text := matches[1]
		return ParsedRich{
			message: text,
			display: fmt.Sprintf("%s %s", emoji, titleStyle.Render(text)),
		}
	}

	// Parse other color patterns
	colorRegex := regexp.MustCompile(`\[([^\]]+)\](.*?)\[/\]`)
	matches = colorRegex.FindStringSubmatch(cleanContent)
	if len(matches) > 2 {
		text := matches[2]
		return ParsedRich{
			message: text,
			display: fmt.Sprintf("%s %s", emoji, titleStyle.Render(text)),
		}
	}

	// Fallback to clean content or default message
	message := strings.TrimSpace(cleanContent)
	if message == "" {
		message = defaultMessage
	}

	return ParsedRich{
		message: message,
		display: fmt.Sprintf("%s %s", emoji, titleStyle.Render(message)),
	}
}

// StreamWithRichParsing is a convenience function to stream content with rich parsing
// It returns when streaming is complete or an error occurs
func StreamWithRichParsing(reader io.Reader) error {
	model := NewStreamer(reader)
	
	program := tea.NewProgram(model)
	finalModel, err := program.Run()
	
	if err != nil {
		return fmt.Errorf("failed to run rich streamer: %w", err)
	}
	
	// Check if the final model indicates an error
	if finalModel, ok := finalModel.(StreamModel); ok && finalModel.errorOccurred {
		return fmt.Errorf("operation completed with errors")
	}
	
	return nil
}
