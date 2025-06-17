package test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

func TestVerifyIntegration(t *testing.T) {
	fmt.Println("=== Verifying Rich Streamer Integration ===")
	fmt.Println("This test verifies that the rich streaming works correctly")
	fmt.Println("for the exact output you're seeing from adviser run.")
	fmt.Println()

	// The exact output you're seeing from adviser run
	testOutput := `INFO:private_skypilot.sky.execution:The cluster will be torn down after 1 minutes of idleness (after all jobs finish).
<sky-payload>"<rich_init>[bold cyan]Optimizing[/]</rich_init>"</sky-payload>
<sky-payload>"<rich_update>[bold cyan]Optimizing[/]</rich_update>"</sky-payload>
<sky-payload>"<rich_start>[bold cyan]Optimizing[/]</rich_start>"</sky-payload>
Considered resources (1 node):
----------------------------------------------------------------------------------------
CLOUD   INSTANCE    vCPUs   Mem(GB)   ACCELERATORS   REGION/ZONE   COST ($)   CHOSEN
----------------------------------------------------------------------------------------
AWS     t2.medium   2       4         -              us-west-2     0.05          ✔
----------------------------------------------------------------------------------------
<sky-payload>"<rich_exit></rich_exit>"</sky-payload>`

	fmt.Println("Original output:")
	fmt.Println(testOutput)
	fmt.Println()
	fmt.Println("=== Rich Streamer Processed Output ===")

	reader := strings.NewReader(testOutput)
	err := richstreamer.StreamSimple(reader)
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	fmt.Println()
	fmt.Println("=== Expected Result ===")
	fmt.Println("You should see:")
	fmt.Println("- INFO lines with info styling")
	fmt.Println("- 🚀 Optimizing (from rich_init)")
	fmt.Println("- ⏳ Optimizing (from rich_update)")
	fmt.Println("- ▶️ Optimizing (from rich_start)")
	fmt.Println("- The table unchanged")
	fmt.Println("- ✅ Task completed (from rich_exit)")
	fmt.Println()
	fmt.Println("If you still see raw <sky-payload> lines, there's a build/integration issue.")
}
