package richstreamer

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	simpleInfoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("4")) // Blue

	simpleSuccessStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("2")) // Green

	simpleErrorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("1")) // Red

	simpleTitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("6")) // Cyan
)

// StreamSimple provides a simple streaming solution that processes lines immediately
// This is better for mixed content streams that have both regular logs and rich payloads
func StreamSimple(reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	
	var lastProgressEmoji string
	var hasProgressLine bool
	
	for scanner.Scan() {
		line := scanner.Text()
		
		if simpleContainsRichPayload(line) {
			// Parse and display rich content
			parsed := simpleParseRichPayload(line)
			if parsed.display != "" {
				// Check if this is a progress update (same emoji as last line)
				emoji := getEmojiFromParsed(parsed)
				
				if hasProgressLine && emoji == lastProgressEmoji && isProgressEmoji(emoji) {
					// Overwrite the previous line
					fmt.Printf("\r%s", parsed.display)
					// Clear any remaining characters from the previous line
					fmt.Print("\033[K")
				} else {
					// New line or different type of message
					if hasProgressLine {
						fmt.Println() // Complete the previous progress line
					}
					fmt.Print(parsed.display)
					
					// If this is a progress emoji, don't add newline yet
					if isProgressEmoji(emoji) {
						hasProgressLine = true
						lastProgressEmoji = emoji
					} else {
						fmt.Println()
						hasProgressLine = false
						lastProgressEmoji = ""
					}
				}
			}
		} else if strings.TrimSpace(line) != "" {
			// Regular log line - complete any pending progress line first
			if hasProgressLine {
				fmt.Println()
				hasProgressLine = false
				lastProgressEmoji = ""
			}
			// Display regular log line with appropriate styling
			displayLine(line)
		}
	}
	
	// Complete any pending progress line
	if hasProgressLine {
		fmt.Println()
	}
	
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading stream: %w", err)
	}
	
	return nil
}

func displayLine(line string) {
	trimmed := strings.TrimSpace(line)
	
	// Check for common patterns and style accordingly
	if strings.Contains(strings.ToLower(line), "error") ||
	   strings.Contains(strings.ToLower(line), "failed") ||
	   strings.Contains(strings.ToLower(line), "exception") {
		fmt.Println(simpleErrorStyle.Render("❌ " + trimmed))
	} else if strings.Contains(line, "✓") || 
	          strings.Contains(strings.ToLower(line), "success") ||
	          strings.Contains(strings.ToLower(line), "completed") {
		fmt.Println(simpleSuccessStyle.Render("✅ " + trimmed))
	} else if strings.HasPrefix(trimmed, "INFO:") {
		// Style INFO logs differently
		fmt.Println(simpleInfoStyle.Render("ℹ️  " + strings.TrimPrefix(trimmed, "INFO:")))
	} else if strings.HasPrefix(trimmed, "WARNING:") || strings.HasPrefix(trimmed, "WARN:") {
		fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Render("⚠️  " + trimmed))
	} else {
		// Regular line, just print with slight styling
		fmt.Println(trimmed)
	}
}

// ParseRichLine extracts and formats just the rich content from a line, if any
func ParseRichLine(line string) string {
	if !simpleContainsRichPayload(line) {
		return ""
	}
	
	parsed := simpleParseRichPayload(line)
	return parsed.display
}

// Helper functions for progress line detection
func isProgressEmoji(emoji string) bool {
	// These emojis typically indicate progress that should be overwritten
	progressEmojis := []string{"⏳", "🔄", "⏰", "🕐", "🕑", "🕒", "🕓", "🕔", "🕕", "🕖", "🕗"}
	for _, pe := range progressEmojis {
		if emoji == pe {
			return true
		}
	}
	return false
}

func getEmojiFromParsed(parsed simpleParsedRich) string {
	if parsed.display == "" {
		return ""
	}
	
	// Extract the first emoji from the display string
	// The format is typically "emoji text"
	if len(parsed.display) > 0 {
		// Check for common emojis at the start
		if strings.HasPrefix(parsed.display, "🚀") {
			return "🚀"
		} else if strings.HasPrefix(parsed.display, "⏳") {
			return "⏳"
		} else if strings.HasPrefix(parsed.display, "▶️") {
			return "▶️"
		} else if strings.HasPrefix(parsed.display, "✅") {
			return "✅"
		} else if strings.HasPrefix(parsed.display, "🔄") {
			return "🔄"
		}
	}
	
	return ""
}

// Local functions for simple.go to avoid dependency issues
func simpleContainsRichPayload(line string) bool {
	return strings.Contains(line, "<sky-payload>")
}

type simpleParsedRich struct {
	message string
	display string
}

func simpleParseRichPayload(payload string) simpleParsedRich {
	// Extract sky-payload content
	payloadRegex := regexp.MustCompile(`<sky-payload>"([^"]*)"</sky-payload>`)
	matches := payloadRegex.FindStringSubmatch(payload)
	if len(matches) < 2 {
		return simpleParsedRich{}
	}

	content := matches[1]

	// Handle different rich types
	if strings.Contains(content, "<rich_init>") {
		return simpleParseRichContent(content, "🚀", "Initializing")
	} else if strings.Contains(content, "<rich_update>") {
		return simpleParseRichContent(content, "⏳", "Updating")
	} else if strings.Contains(content, "<rich_start>") {
		return simpleParseRichContent(content, "▶️", "Starting")
	} else if strings.Contains(content, "<rich_exit>") {
		return simpleParsedRich{
			message: "Complete",
			display: simpleSuccessStyle.Render("✅ Task completed"),
		}
	}

	return simpleParsedRich{}
}

func simpleParseRichContent(content, emoji, defaultMessage string) simpleParsedRich {
	// Remove rich tags
	cleanContent := regexp.MustCompile(`</?rich_\w+>`).ReplaceAllString(content, "")

	// Parse rich markup like [bold cyan]text[/]
	boldCyanRegex := regexp.MustCompile(`\[bold cyan\](.*?)\[/\]`)
	matches := boldCyanRegex.FindStringSubmatch(cleanContent)

	if len(matches) > 1 {
		text := matches[1]
		return simpleParsedRich{
			message: text,
			display: fmt.Sprintf("%s %s", emoji, simpleTitleStyle.Render(text)),
		}
	}

	// Parse other color patterns
	colorRegex := regexp.MustCompile(`\[([^\]]+)\](.*?)\[/\]`)
	matches = colorRegex.FindStringSubmatch(cleanContent)
	if len(matches) > 2 {
		text := matches[2]
		return simpleParsedRich{
			message: text,
			display: fmt.Sprintf("%s %s", emoji, simpleTitleStyle.Render(text)),
		}
	}

	// Fallback to clean content or default message
	message := strings.TrimSpace(cleanContent)
	if message == "" {
		message = defaultMessage
	}

	return simpleParsedRich{
		message: message,
		display: fmt.Sprintf("%s %s", emoji, simpleTitleStyle.Render(message)),
	}
}
