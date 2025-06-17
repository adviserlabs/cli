package test

import (
	"strings"
	"testing"
	"time"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

func TestProgress(t *testing.T) {
	println("=== Testing Progress Line Overwriting ===")
	println("This simulates the SkyPilot runtime preparation progress")
	println()

	// Simulate the progress lines you're seeing
	testData := `<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (1/3 - initializing)[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (2/3 - dependencies)[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (3/3 - runtime)[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Launching - Checking instance status[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_start>[bold cyan]Running setup[/]</rich_start>"</sky-payload>
Setup completed successfully.
<sky-payload>"<rich_exit></rich_exit>"</sky-payload>`

	println("=== Expected behavior ===")
	println("- Progress lines with ⏳ should overwrite each other")
	println("- Different emojis (▶️, ✅) should appear on new lines")
	println("- Regular text should appear on new lines")
	println()
	println("=== Live Progress Demo ===")

	// Split into lines and process with delays to show the overwriting effect
	lines := strings.Split(testData, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Process this single line
		reader := strings.NewReader(line)
		err := richstreamer.StreamSimple(reader)
		if err != nil {
			t.Errorf("Error: %v", err)
		}

		// Add a small delay to see the overwriting effect
		if i < len(lines)-1 && strings.Contains(line, "rich_update") {
			time.Sleep(800 * time.Millisecond)
		} else {
			time.Sleep(500 * time.Millisecond)
		}
	}

	println()
	println("=== Test Complete ===")
}
