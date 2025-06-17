package test

import (
	"fmt"
	"testing"
	"time"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

func TestStateful(t *testing.T) {
	fmt.Println("=== Testing Stateful Line-by-Line Processing ===")
	fmt.Println("This simulates processing individual lines as they arrive...")
	fmt.Println()

	// Individual lines as they might arrive from a streaming response
	lines := []string{
		`INFO:private_skypilot.sky.execution:The cluster will be torn down after 1 minutes of idleness (after all jobs finish).`,
		`<sky-payload>"<rich_init>[bold cyan]Optimizing[/]</rich_init>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (1/3 - initializing)[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (2/3 - dependencies)[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Preparing SkyPilot runtime (3/3 - runtime)[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_update>[bold cyan]Launching - Checking instance status[/]</rich_update>"</sky-payload>`,
		`<sky-payload>"<rich_start>[bold cyan]Running setup[/]</rich_start>"</sky-payload>`,
		`Setup completed successfully.`,
		`<sky-payload>"<rich_exit></rich_exit>"</sky-payload>`,
	}

	fmt.Println("=== Processing lines individually with delays ===")

	streamer := richstreamer.NewStatefulStreamer()

	for i, line := range lines {
		fmt.Printf("Processing line %d...\n", i+1)
		streamer.ProcessLine(line)

		// Add delay to see the effect
		if i < len(lines)-1 {
			time.Sleep(800 * time.Millisecond)
		}
	}

	// Finish any pending progress line
	streamer.Finish()

	fmt.Println()
	fmt.Println("=== Expected Results ===")
	fmt.Println("- INFO line should be styled")
	fmt.Println("- 🚀 Optimizing should appear")
	fmt.Println("- Multiple ⏳ progress lines should overwrite each other")
	fmt.Println("- ▶️ Running setup should appear on new line")
	fmt.Println("- Regular text should appear normally")
	fmt.Println("- ✅ Task completed should appear")
}
