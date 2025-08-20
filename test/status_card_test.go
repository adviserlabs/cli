package test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/adviserlabs/cli/golang/cmd"
)

func TestCardGeneration(t *testing.T) {
	// Test data
	testCard := cmd.StatusCardData{
		ID:             "432",
		Status:         "READY",
		StatusProgress: 100,
		JobCount:       9,
		NodeCount:      1,
	}

	// Generate the card
	lines := cmd.GeneratePlainCard(testCard)

	// Verify we have exactly 5 lines
	if len(lines) != 5 {
		t.Errorf("Expected 5 lines, got %d", len(lines))
	}

	// Verify each line is exactly 39 visual characters
	for i, line := range lines {
		runeCount := utf8.RuneCountInString(line)
		if runeCount != 39 {
			t.Errorf("Line %d has %d visual characters, expected 39. Line: '%s'", i, runeCount, line)
		}
	}

	// Verify line content patterns
	if !strings.HasPrefix(lines[0], "╭──[") || !strings.HasSuffix(lines[0], "]") {
		t.Errorf("Line 0 doesn't match header pattern: '%s'", lines[0])
	}

	if !strings.HasPrefix(lines[1], "│") || !strings.HasSuffix(lines[1], "│") {
		t.Errorf("Line 1 doesn't have proper borders: '%s'", lines[1])
	}

	if !strings.Contains(lines[1], "Status:") {
		t.Errorf("Line 1 doesn't contain 'Status:': '%s'", lines[1])
	}

	if !strings.HasPrefix(lines[2], "│") || !strings.HasSuffix(lines[2], "│") {
		t.Errorf("Line 2 doesn't have proper borders: '%s'", lines[2])
	}

	if !strings.Contains(lines[2], "Jobs (09):") {
		t.Errorf("Line 2 doesn't contain 'Jobs (09):': '%s'", lines[2])
	}

	if !strings.HasPrefix(lines[3], "│") || !strings.HasSuffix(lines[3], "│") {
		t.Errorf("Line 3 doesn't have proper borders: '%s'", lines[3])
	}

	if !strings.Contains(lines[3], "Nodes (01):") {
		t.Errorf("Line 3 doesn't contain 'Nodes (01):': '%s'", lines[3])
	}

	if !strings.HasPrefix(lines[4], "╰") || !strings.HasSuffix(lines[4], "╯") {
		t.Errorf("Line 4 doesn't match bottom border pattern: '%s'", lines[4])
	}

	// Print the actual output for manual inspection
	t.Logf("Generated card:")
	for i, line := range lines {
		t.Logf("Line %d (%d visual chars): '%s'", i, utf8.RuneCountInString(line), line)
	}
}

func TestMultipleCards(t *testing.T) {
	// Test multiple cards side by side
	cards := []cmd.StatusCardData{
		{ID: "432", Status: "READY", StatusProgress: 100, JobCount: 9, NodeCount: 1},
		{ID: "431", Status: "INUSE", StatusProgress: 75, JobCount: 5, NodeCount: 2},
		{ID: "430", Status: "PENDING", StatusProgress: 25, JobCount: 0, NodeCount: 1},
	}

	var output strings.Builder
	cmd.RenderCardsToString(&output, cards, false) // Test without colors

	result := output.String()
	lines := strings.Split(result, "\r\n")

	// Should have at least 5 lines (one for each row of the cards)
	if len(lines) < 5 {
		t.Errorf("Expected at least 5 lines, got %d", len(lines))
	}

	// Check that each card row has the expected number of cards (3 cards = 39+1+39+1+39 = 119 visual chars minimum)
	for i := 0; i < 5; i++ {
		if i < len(lines) {
			runeCount := utf8.RuneCountInString(lines[i])
			if runeCount < 115 { // Allow some tolerance
				t.Errorf("Line %d seems too short for 3 cards (%d visual chars): '%s'", i, runeCount, lines[i])
			}
		}
	}

	t.Logf("Multiple cards output:")
	for i, line := range lines {
		if line != "" {
			t.Logf("Line %d (%d visual chars): '%s'", i, utf8.RuneCountInString(line), line)
		}
	}
}

func TestNoCardsScenario(t *testing.T) {
	// Test with empty cards slice
	var output strings.Builder
	cmd.RenderCardsToString(&output, []cmd.StatusCardData{}, false) // Test without colors

	result := output.String()
	if !strings.Contains(result, "No clusters") {
		t.Errorf("Empty cards should show 'No clusters' message, got: %s", result)
	}

	t.Logf("No clusters output:")
	lines := strings.Split(result, "\r\n")
	for i, line := range lines {
		if line != "" {
			t.Logf("Line %d (%d visual chars): '%s'", i, utf8.RuneCountInString(line), line)
		}
	}
}
