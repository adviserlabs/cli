package richstreamer

import (
	"fmt"
	"strings"
	"testing"
)

func TestIntegration(t *testing.T) {
	fmt.Println("=== Testing Integration ===")

	// Test if the richstreamer package can be imported and used
	testData := `<sky-payload>"<rich_init>[bold cyan]Testing[/]</rich_init>"</sky-payload>`
	reader := strings.NewReader(testData)

	fmt.Println("About to call richstreamer.StreamSimple...")
	err := StreamSimple(reader)
	if err != nil {
		t.Errorf("Error: %v", err)
	}
	fmt.Println("StreamSimple call completed.")
}
