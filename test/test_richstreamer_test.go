package test

import (
	"strings"
	"testing"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

func TestRichStreamer(t *testing.T) {
	// Hardcode the exact lines you're seeing
	testData := `<sky-payload>"<rich_init>[bold cyan]Optimizing[/]</rich_init>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Optimizing[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_start>[bold cyan]Optimizing[/]</rich_start>"</sky-payload>
Considered resources (1 node):
----------------------------------------------------------------------------------------
CLOUD   INSTANCE    vCPUs   Mem(GB)   ACCELERATORS   REGION/ZONE   COST ($)   CHOSEN
----------------------------------------------------------------------------------------
AWS     t2.medium   2       4         -              us-west-2     0.05          ✔
----------------------------------------------------------------------------------------
<sky-payload>"<rich_exit></rich_exit>"</sky-payload>`

	println("=== Testing Rich Streamer ===")
	println("Input data:")
	println(testData)
	println()
	println("=== Processed Output ===")

	// Create a string reader
	reader := strings.NewReader(testData)

	// Test the StreamSimple function
	err := richstreamer.StreamSimple(reader)
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	println()
	println("=== Test Complete ===")
}
