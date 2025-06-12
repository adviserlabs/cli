package main

import (
	"fmt"
	"strings"

	"github.com/adviserlabs/cli/golang/utils/richstreamer"
)

func main() {
	fmt.Println("=== Testing Integration ===")
	
	// Test if the richstreamer package can be imported and used
	testData := `<sky-payload>"<rich_init>[bold cyan]Testing[/]</rich_init>"</sky-payload>`
	reader := strings.NewReader(testData)
	
	fmt.Println("About to call richstreamer.StreamSimple...")
	err := richstreamer.StreamSimple(reader)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Println("StreamSimple call completed.")
}