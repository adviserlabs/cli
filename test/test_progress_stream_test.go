package test

import (
	"strings"
	"testing"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

func TestProgressStream(t *testing.T) {
	println("=== Testing Progress Stream Processing ===")
	println("Processing a complete stream with progress updates...")
	println()

	// Simulate the exact type of output you're seeing
	testData := `<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (1/3 - initializing)[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (2/3 - dependencies)[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (3/3 - runtime)[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Launching - Checking instance status[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_start>[bold cyan]Running setup[/]</rich_start>"</sky-payload>
Setup completed successfully.
<sky-payload>"<rich_exit></rich_exit>"</sky-payload>`

	println("Input stream:")
	println(testData)
	println()
	println("=== Processed Output (with progress overwriting) ===")

	reader := strings.NewReader(testData)
	err := richstreamer.StreamSimple(reader)
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	println()
	println("=== Analysis ===")
	println("- The 4 ⏳ lines should have overwritten each other (only last one visible)")
	println("- ▶️ should appear on a new line after the progress")
	println("- Regular text should appear on its own line")
	println("- ✅ should appear on the final line")
}
