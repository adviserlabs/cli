package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/envutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type StatusCardData struct {
	ID              string
	Status          string
	StatusProgress  int // percentage for status line from .env file
	JobCount        int // original job count
	JobCountPercent int // normalized percentage for bar display
	NodeCount       int
	StateLabel      string
}

// ColorAnnotation represents where to apply color in a string
type ColorAnnotation struct {
	Line  int    // 0-based line number
	Start int    // 0-based character position in line
	End   int    // 0-based end position (exclusive)
	Color string // ANSI color code
}

// CardContent holds the plain text content and color annotations for a card
type CardContent struct {
	Lines       []string          // Plain text lines (no ANSI codes)
	Annotations []ColorAnnotation // Where to apply colors
}

func NewStatusCmd() *cobra.Command {
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Display cluster and job status as cards",
		Long:  "Display cluster and job status information formatted as visual cards with optional watch mode",
		Run: func(cmd *cobra.Command, args []string) {
			watchInterval, _ := cmd.Flags().GetInt("watch")
			noColour, _ := cmd.Flags().GetBool("no-colour")
			noColor, _ := cmd.Flags().GetBool("no-color")
			colorOption := !(noColour || noColor) // true = colored, false = no color

			if watchInterval > 0 {
				runStatusWatch(watchInterval, colorOption)
			} else if cmd.Flags().Changed("watch") {
				// --watch was specified without a value, use default of 2 seconds
				runStatusWatch(2, colorOption)
			} else {
				displayStatus(colorOption)
			}
		},
	}

	statusCmd.Flags().Int("watch", 0, "Run repeatedly every N seconds until Q or ESC is pressed (default: 2 seconds if no value specified)")
	statusCmd.Flags().Bool("no-colour", false, "Disable colored output")
	statusCmd.Flags().Bool("no-color", false, "Disable colored output (alias for --no-colour)")

	return statusCmd
}

func prepareStatusOutput(colorOption bool) string {
	var output strings.Builder

	// Get clusters using existing ListClusters function
	filter := ClusterFilter{
		ShowingAllStatuses: true, // Show all statuses including deleted
	}

	clusters, err := ListClusters(filter)
	if err != nil {
		return fmt.Sprintf("ERROR: Failed to get clusters: %v\r\n", err)
	}

	// Get job counts for each cluster
	jobCounts, err := getJobCounts()
	if err != nil {
		return fmt.Sprintf("ERROR: Failed to get job counts: %v\r\n", err)
	}

	// Convert clusters to card data
	cards := make([]StatusCardData, 0, len(clusters))
	maxJobs := 0
	maxNodes := 0

	for _, cluster := range clusters {
		clusterID := fmt.Sprintf("%v", cluster["id"])
		status := fmt.Sprintf("%v", cluster["status"])

		// Filter DELETED clusters - only show if deleted within last 20 minutes
		if strings.ToUpper(status) == "DELETED" {
			deletedAt, exists := cluster["deleted_at"]
			if exists && deletedAt != nil {
				deletedAtStr := fmt.Sprintf("%v", deletedAt)
				if deletedTime, err := time.Parse(time.RFC3339, deletedAtStr); err == nil {
					// Only show if deleted within last 20 minutes
					if time.Since(deletedTime) > 20*time.Minute {
						continue // Skip this deleted cluster
					}
				} else {
					// If we can't parse the deleted_at time, skip it
					continue
				}
			} else {
				// If no deleted_at field, skip deleted clusters
				continue
			}
		}

		jobCount := 0
		if count, exists := jobCounts[clusterID]; exists {
			jobCount = count
			if jobCount > maxJobs {
				maxJobs = jobCount
			}
		}

		nodeCount := 0
		if val, exists := cluster["instance_count"]; exists {
			switch v := val.(type) {
			case float64:
				nodeCount = int(v)
			case int:
				nodeCount = v
			case string:
				if parsed, err := strconv.Atoi(v); err == nil {
					nodeCount = parsed
				}
			}
		}
		if nodeCount > maxNodes {
			maxNodes = nodeCount
		}

		// Get status progress from .env file or default based on status
		statusProgress := getStatusProgress(clusterID, status)

		cards = append(cards, StatusCardData{
			ID:             clusterID,
			Status:         strings.ToUpper(status),
			StatusProgress: statusProgress,
			JobCount:       jobCount,
			NodeCount:      nodeCount,
			StateLabel:     fmt.Sprintf("%v", cluster["status"]),
		})
	}

	// Calculate normalized percentages for bar display
	for i := range cards {
		if maxJobs > 0 {
			cards[i].JobCountPercent = (cards[i].JobCount * 100) / maxJobs
		}
		// Note: NodeCount is kept as actual count for display, not normalized to percentage
	}

	// Use the unified rendering system
	RenderCardsToString(&output, cards, colorOption)

	return output.String()
}

func displayStatus(colorOption bool) {
	output := prepareStatusOutput(colorOption)
	fmt.Print(output)
}

func getJobCounts() (map[string]int, error) {
	// Load credentials
	creds, err := credentials.LoadCredentials()
	if err != nil {
		return nil, err
	}
	if creds == nil || creds["accessToken"] == "" {
		return nil, fmt.Errorf("please log in to get job counts")
	}

	// Get backend URL
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Create request for jobs
	req, err := http.NewRequest("GET", backendURL+"/api/v1/users/jobs/", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+creds["accessToken"])
	requestid.AddToRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get jobs: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var jobs []map[string]interface{}
	if err := json.Unmarshal(body, &jobs); err != nil {
		return nil, err
	}

	// Count jobs per cluster
	jobCounts := make(map[string]int)
	for _, job := range jobs {
		if clusterID, exists := job["cluster_id"]; exists {
			id := fmt.Sprintf("%v", clusterID)
			jobCounts[id]++
		}
	}

	return jobCounts, nil
}

func getStatusProgress(clusterID, status string) int {
	// For INUSE clusters, check for job progress first
	if strings.ToUpper(status) == "INUSE" {
		if jobProgress := getLatestJobProgress(clusterID); jobProgress != -1 {
			return jobProgress
		}
	}

	// Try to get cluster progress from cluster file first (read directly from file to get latest values)
	progressKey := fmt.Sprintf("CLUSTER_%s_PROGRESS", clusterID)
	progressStr := envutil.GetClusterValueFromFile(clusterID, progressKey)

	var progress int
	if progressStr != "" {
		if p, err := strconv.Atoi(progressStr); err == nil {
			progress = p
		}
	} else {
		// Fall back to default based on status
		switch strings.ToUpper(status) {
		case "READY":
			progress = 100
		case "INUSE":
			progress = 10
		case "PENDING":
			progress = 50
		case "DELETED":
			progress = 0
		default:
			progress = 0
		}
	}

	// Debug output if DEBUG env var is set
	if os.Getenv("DEBUG") != "" {
		if progressStr != "" {
			fmt.Printf("[DEBUG] Cluster %s: Found %s=%s, using %d%%\n", clusterID, progressKey, progressStr, progress)
		} else {
			fmt.Printf("[DEBUG] Cluster %s: No cluster file value found, using default %d%% for status %s\n", clusterID, progress, status)
		}
	}

	return progress
}

func getLatestJobProgress(clusterID string) int {
	// Read the entire cluster file to find all job progress variables for this cluster
	variables, err := envutil.GetClusterProgressVariables(clusterID)
	if err != nil {
		return -1 // No cluster file or error reading
	}

	pattern := fmt.Sprintf("CLUSTER_%s_JOB_", clusterID)
	maxJobID := -1
	maxJobProgress := -1

	for key, progressStr := range variables {
		if strings.HasPrefix(key, pattern) && strings.Contains(key, "_PROGRESS") {
			// Parse job ID from CLUSTER_nnn_JOB_jjj_PROGRESS
			jobIDStart := len(pattern)
			progressStart := strings.Index(key, "_PROGRESS")
			if progressStart == -1 || jobIDStart >= progressStart {
				continue
			}

			jobIDStr := key[jobIDStart:progressStart]
			if jobID, err := strconv.Atoi(jobIDStr); err == nil {
				if jobID > maxJobID {
					if progress, err := strconv.Atoi(progressStr); err == nil {
						maxJobID = jobID
						maxJobProgress = progress
					}
				}
			}
		}
	}

	// Debug output
	if os.Getenv("DEBUG") != "" && maxJobProgress != -1 {
		fmt.Printf("[DEBUG] Cluster %s: Found latest job progress: JOB_%d = %d%%\n", clusterID, maxJobID, maxJobProgress)
	}

	return maxJobProgress
}

func getStatusColor(status string) string {
	switch status {
	case "READY":
		return "\033[32m" // Green
	case "INUSE":
		return "\033[36m" // Cyan
	case "PENDING":
		return "\033[33m" // Yellow
	case "DELETED":
		return "\033[37m" // Grey (bright white)
	default:
		return "\033[37m" // White
	}
}

func getLabelColor(status string) string {
	switch status {
	case "READY":
		return "\033[32m" // Green
	case "INUSE":
		return "\033[36m" // Cyan
	case "PENDING":
		return "\033[33m" // Yellow
	case "DELETED":
		return "\033[90m" // Dark grey
	default:
		return "\033[37m" // White
	}
}

func getBarColor() string {
	return "\033[90m" // Dark grey for all bars
}

func getStatusBarColor(status string) string {
	switch status {
	case "READY":
		return "\033[32m" // Green
	case "INUSE":
		return "\033[36m" // Cyan
	case "PENDING":
		return "\033[33m" // Yellow
	default:
		return "\033[90m" // Dark grey for other statuses
	}
}

func renderStatusCardsToString(output *strings.Builder, cards []StatusCardData, maxJobs, maxNodes int) {
	if len(cards) == 0 {
		// Create a special "no clusters" card for watch mode display
		const reset = "\033[0m"
		const green = "\033[32m"
		const grey = "\033[90m"

		// Top border
		header := fmt.Sprintf("%s╭──[ 0 NONE ]%s╮", green, strings.Repeat("─", 20)+reset)
		output.WriteString(header + "\r\n")

		// Content with side borders
		content := fmt.Sprintf("%sNo clusters.%s", grey, reset)
		paddedContent := fmt.Sprintf("%-37s", content) // 37 chars inside borders
		output.WriteString(green + "│" + reset + paddedContent + green + "│" + reset + "\r\n")

		// Bottom border
		bottomBorder := fmt.Sprintf("%s╰%s╯", green, strings.Repeat("─", 37)+reset)
		output.WriteString(bottomBorder + "\r\n")
		output.WriteString("\r\n") // Extra blank line
		return
	}

	// Get terminal width
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 80 // Default width
	}

	// Calculate columns based on terminal width
	cardWidth := 39  // Full card width as per mockup
	cardSpacing := 2 // Space between cards
	effectiveCardWidth := cardWidth + cardSpacing
	columns := width / effectiveCardWidth
	if columns < 1 {
		columns = 1
	}

	// Render cards in columns
	for i := 0; i < len(cards); i += columns {
		RenderCardsToString(output, cards[i:min(i+columns, len(cards))], true)
		if i+columns < len(cards) {
			output.WriteString("\r\n") // One line between rows (already have one from card end)
		}
	}
}

func renderStatusCards(cards []StatusCardData, maxJobs, maxNodes int) {
	if len(cards) == 0 {
		log := logger.GetLogger()
		log.Info("No clusters found. All are probably DELETED.")
		return
	}

	// Get terminal width
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 80 // Default width
	}

	// Calculate columns based on terminal width
	cardWidth := 39  // Full card width as per mockup
	cardSpacing := 2 // Space between cards
	effectiveCardWidth := cardWidth + cardSpacing
	columns := width / effectiveCardWidth
	if columns < 1 {
		columns = 1
	}

	// Render cards in columns
	for i := 0; i < len(cards); i += columns {
		renderCardRow(cards[i:min(i+columns, len(cards))], maxNodes)
		if i+columns < len(cards) {
			fmt.Println() // Empty line between rows
		}
	}
}

// GeneratePlainCard creates a single card as plain text with exact 39 character width
func GeneratePlainCard(card StatusCardData) []string {
	lines := make([]string, 5)

	// Calculate content first, then build lines
	headerText := fmt.Sprintf("%s %s", card.ID, card.Status)
	statusBar := generateBarPlain(card.StatusProgress, 23, "•")
	jobBar := generateCountBarPlain(card.JobCount, 25, "⏺")
	nodeBar := generateCountBarPlain(card.NodeCount, 25, "⏺")

	// Line 0: Top border - exactly 39 visual characters
	// Format: ╭──[ headerText ]────────╮
	// Count: ╭(1) ──(2) [(1) text ](1) dashes ╮(1) = 39 visual chars
	prefix := "╭──[ " + headerText + " ]"
	suffix := "╮"
	// Use RuneCountInString to count visual characters, not bytes
	dashesNeeded := 39 - utf8.RuneCountInString(prefix) - utf8.RuneCountInString(suffix)
	if dashesNeeded < 0 {
		// Header too long, truncate text
		maxHeaderLen := 39 - 7 - 1 // 39 - "╭──[ ]" - "╮" visual chars
		if utf8.RuneCountInString(headerText) > maxHeaderLen {
			// Truncate by runes, not bytes
			runes := []rune(headerText)
			if len(runes) > maxHeaderLen-3 {
				headerText = string(runes[:maxHeaderLen-3]) + "..."
			}
		}
		prefix = "╭──[ " + headerText + " ]"
		dashesNeeded = 39 - utf8.RuneCountInString(prefix) - utf8.RuneCountInString(suffix)
	}
	if dashesNeeded < 0 {
		dashesNeeded = 0
	}
	lines[0] = prefix + strings.Repeat("─", dashesNeeded) + suffix

	// Line 1: Status line - │ + 37 visual chars content + │
	statusContent := "     Status: " + statusBar
	// Ensure exactly 37 visual characters inside
	if utf8.RuneCountInString(statusContent) > 37 {
		runes := []rune(statusContent)
		statusContent = string(runes[:37])
	}
	// Pad to exactly 37 visual chars
	for utf8.RuneCountInString(statusContent) < 37 {
		statusContent += " "
	}
	lines[1] = "│" + statusContent + "│"

	// Line 2: Jobs line
	jobContent := fmt.Sprintf("  Jobs (%02d): %s", card.JobCount, jobBar)
	if utf8.RuneCountInString(jobContent) > 37 {
		runes := []rune(jobContent)
		jobContent = string(runes[:37])
	}
	for utf8.RuneCountInString(jobContent) < 37 {
		jobContent += " "
	}
	lines[2] = "│" + jobContent + "│"

	// Line 3: Nodes line
	nodeContent := fmt.Sprintf(" Nodes (%02d): %s", card.NodeCount, nodeBar)
	if utf8.RuneCountInString(nodeContent) > 37 {
		runes := []rune(nodeContent)
		nodeContent = string(runes[:37])
	}
	for utf8.RuneCountInString(nodeContent) < 37 {
		nodeContent += " "
	}
	lines[3] = "│" + nodeContent + "│"

	// Line 4: Bottom border
	lines[4] = "╰" + strings.Repeat("─", 37) + "╯"

	return lines
}

// GenerateCardColorAnnotations creates color annotations for a plain card
func GenerateCardColorAnnotations(card StatusCardData, lines []string) []ColorAnnotation {
	annotations := []ColorAnnotation{}

	// Get colors for this card status
	borderColor := getLabelColor(card.Status)
	statusBarColor := getStatusBarColor(card.Status)
	barColor := getBarColor()
	labelColor := getLabelColor(card.Status)

	// Line 0: Header with colored borders and status
	// ╭──[ 432 READY ]──────────────────────╮
	headerText := fmt.Sprintf("%s %s", card.ID, card.Status)

	// Color the entire border
	annotations = append(annotations, ColorAnnotation{
		Line: 0, Start: 0, End: utf8.RuneCountInString("╭──["),
		Color: borderColor,
	})

	// Color the cluster ID (yellow)
	idStart := utf8.RuneCountInString("╭──[ ")
	idEnd := idStart + utf8.RuneCountInString(card.ID)
	annotations = append(annotations, ColorAnnotation{
		Line: 0, Start: idStart, End: idEnd,
		Color: "\033[33m", // Yellow
	})

	// Color the status
	statusStart := idEnd + 1 // +1 for space
	statusEnd := statusStart + utf8.RuneCountInString(card.Status)
	annotations = append(annotations, ColorAnnotation{
		Line: 0, Start: statusStart, End: statusEnd,
		Color: getStatusColor(card.Status),
	})

	// Color the rest of the border
	restStart := utf8.RuneCountInString("╭──[ " + headerText + " ]")
	annotations = append(annotations, ColorAnnotation{
		Line: 0, Start: restStart, End: utf8.RuneCountInString(lines[0]),
		Color: borderColor,
	})

	// Line 1: Status line with colored label and bar
	// │     Status: ••••••••••••••••••••••••│
	statusLabelStart := utf8.RuneCountInString("│     ")
	statusLabelEnd := statusLabelStart + utf8.RuneCountInString("Status:")
	annotations = append(annotations, ColorAnnotation{
		Line: 1, Start: statusLabelStart, End: statusLabelEnd,
		Color: labelColor,
	})

	// Color the status bar dots
	statusBarStart := statusLabelEnd + 1                // +1 for space
	statusBarLength := (card.StatusProgress * 23) / 100 // 23 char bar width
	if statusBarLength > 0 {
		statusBarEnd := statusBarStart + statusBarLength
		annotations = append(annotations, ColorAnnotation{
			Line: 1, Start: statusBarStart, End: statusBarEnd,
			Color: statusBarColor,
		})
	}

	// Color the borders
	annotations = append(annotations, ColorAnnotation{
		Line: 1, Start: 0, End: 1, Color: borderColor,
	})
	annotations = append(annotations, ColorAnnotation{
		Line: 1, Start: 38, End: 39, Color: borderColor,
	})

	// Line 2: Jobs line with colored label and bar
	jobLabelStart := utf8.RuneCountInString("│  ")
	jobLabelEnd := jobLabelStart + utf8.RuneCountInString(fmt.Sprintf("Jobs (%02d):", card.JobCount))
	annotations = append(annotations, ColorAnnotation{
		Line: 2, Start: jobLabelStart, End: jobLabelEnd,
		Color: labelColor,
	})

	// Color the job bar
	if card.JobCount > 0 {
		jobBarStart := jobLabelEnd + 1 // +1 for space
		jobBarLength := card.JobCount
		if jobBarLength > 25 { // Max bar width
			jobBarLength = 22 // Account for "(+)" suffix
		}
		jobBarEnd := jobBarStart + jobBarLength
		annotations = append(annotations, ColorAnnotation{
			Line: 2, Start: jobBarStart, End: jobBarEnd,
			Color: barColor,
		})
	}

	// Color the borders
	annotations = append(annotations, ColorAnnotation{
		Line: 2, Start: 0, End: 1, Color: borderColor,
	})
	annotations = append(annotations, ColorAnnotation{
		Line: 2, Start: 38, End: 39, Color: borderColor,
	})

	// Line 3: Nodes line with colored label and bar
	nodeLabelStart := utf8.RuneCountInString("│ ")
	nodeLabelEnd := nodeLabelStart + utf8.RuneCountInString(fmt.Sprintf("Nodes (%02d):", card.NodeCount))
	annotations = append(annotations, ColorAnnotation{
		Line: 3, Start: nodeLabelStart, End: nodeLabelEnd,
		Color: labelColor,
	})

	// Color the node bar
	if card.NodeCount > 0 {
		nodeBarStart := nodeLabelEnd + 1 // +1 for space
		nodeBarLength := card.NodeCount
		if nodeBarLength > 25 { // Max bar width
			nodeBarLength = 22 // Account for "(+)" suffix
		}
		nodeBarEnd := nodeBarStart + nodeBarLength
		annotations = append(annotations, ColorAnnotation{
			Line: 3, Start: nodeBarStart, End: nodeBarEnd,
			Color: barColor,
		})
	}

	// Color the borders
	annotations = append(annotations, ColorAnnotation{
		Line: 3, Start: 0, End: 1, Color: borderColor,
	})
	annotations = append(annotations, ColorAnnotation{
		Line: 3, Start: 38, End: 39, Color: borderColor,
	})

	// Line 4: Bottom border
	annotations = append(annotations, ColorAnnotation{
		Line: 4, Start: 0, End: utf8.RuneCountInString(lines[4]),
		Color: borderColor,
	})

	return annotations
}

// renderContent applies color annotations to plain text content using rune-based positions
func renderContent(content CardContent, useColors bool) string {
	if !useColors {
		return strings.Join(content.Lines, "\r\n")
	}

	var result strings.Builder

	for lineNum, line := range content.Lines {
		if lineNum > 0 {
			result.WriteString("\r\n")
		}

		// Find annotations for this line
		lineAnnotations := make([]ColorAnnotation, 0)
		for _, ann := range content.Annotations {
			if ann.Line == lineNum {
				lineAnnotations = append(lineAnnotations, ann)
			}
		}

		// Sort annotations by start position
		for i := 0; i < len(lineAnnotations); i++ {
			for j := i + 1; j < len(lineAnnotations); j++ {
				if lineAnnotations[i].Start > lineAnnotations[j].Start {
					lineAnnotations[i], lineAnnotations[j] = lineAnnotations[j], lineAnnotations[i]
				}
			}
		}

		// Handle overlapping annotations by merging/resolving them
		if len(lineAnnotations) == 0 {
			// No colors, just write the plain line
			result.WriteString(line)
			continue
		}

		// Convert string to rune slice for proper Unicode handling
		runes := []rune(line)
		lineLength := len(runes)

		// Apply colors carefully to avoid overlaps
		lastPos := 0
		for _, ann := range lineAnnotations {
			// Ensure bounds are valid (rune positions, not byte positions)
			if ann.Start < 0 {
				ann.Start = 0
			}
			if ann.End > lineLength {
				ann.End = lineLength
			}
			if ann.Start >= ann.End {
				continue // Skip invalid annotation
			}

			// Write text before this annotation (plain)
			if ann.Start > lastPos {
				result.WriteString(string(runes[lastPos:ann.Start]))
			}

			// Skip if this annotation overlaps with previous one
			if ann.Start < lastPos {
				continue
			}

			// Write colored text with explicit reset
			if ann.Color != "" {
				result.WriteString(ann.Color)
				result.WriteString(string(runes[ann.Start:ann.End]))
				result.WriteString("\033[0m") // Explicit reset
			} else {
				result.WriteString(string(runes[ann.Start:ann.End]))
			}
			lastPos = ann.End
		}

		// Write remaining text (plain)
		if lastPos < lineLength {
			result.WriteString(string(runes[lastPos:]))
		}
	}

	return result.String()
}

// RenderCardsToString renders cards using the unified text system with optional colors
func RenderCardsToString(output *strings.Builder, cards []StatusCardData, colorOption bool) {
	if len(cards) == 0 {
		// Simple no clusters card
		noClusterCard := []string{
			"╭──[ 0 NONE ]" + strings.Repeat("─", 22) + "╮",
			"│" + fmt.Sprintf("%-37s", "No clusters.") + "│",
			"╰" + strings.Repeat("─", 37) + "╯",
		}
		for _, line := range noClusterCard {
			output.WriteString(line + "\r\n")
		}
		output.WriteString("\r\n")
		return
	}

	// Get terminal width for column calculation
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 80 // Default width
	}

	// Calculate columns (39 chars per card + 1 space between)
	columns := width / 40
	if columns < 1 {
		columns = 1
	}

	// Render cards in rows
	for i := 0; i < len(cards); i += columns {
		rowCards := cards[i:min(i+columns, len(cards))]

		// Generate cards for this row
		cardContents := make([]CardContent, len(rowCards))
		for j, card := range rowCards {
			lines := GeneratePlainCard(card)
			var annotations []ColorAnnotation
			if colorOption {
				annotations = GenerateCardColorAnnotations(card, lines)
			}
			cardContents[j] = CardContent{
				Lines:       lines,
				Annotations: annotations,
			}
		}

		// Render each line of all cards in this row side by side
		for lineNum := 0; lineNum < 5; lineNum++ {
			for j, cardContent := range cardContents {
				if lineNum < len(cardContent.Lines) {
					// Create a single-line CardContent to render just this line
					lineContent := CardContent{
						Lines:       []string{cardContent.Lines[lineNum]},
						Annotations: []ColorAnnotation{},
					}
					// Copy annotations for this line only
					for _, ann := range cardContent.Annotations {
						if ann.Line == lineNum {
							newAnn := ann
							newAnn.Line = 0 // Adjust to single-line content
							lineContent.Annotations = append(lineContent.Annotations, newAnn)
						}
					}
					output.WriteString(renderContent(lineContent, colorOption))
				}

				// Add spacing between cards
				if j < len(cardContents)-1 {
					output.WriteString(" ")
				}
			}
			output.WriteString("\r\n")
		}

		// One blank line between rows
		if i+columns < len(cards) {
			output.WriteString("\r\n")
		}
	}
}

func renderCardRow(cards []StatusCardData, maxNodes int) {
	const reset = "\033[0m"
	const green = "\033[32m"
	const yellow = "\033[33m"
	const cardWidth = 39    // Full card width
	const contentWidth = 37 // Content width inside cards

	// Print top border
	for i, card := range cards {
		statusColor := getStatusColor(card.Status)
		borderColor := getLabelColor(card.Status)
		headerText := fmt.Sprintf("%s %s", card.ID, card.Status)
		headerDashes := cardWidth - len(headerText) - 8 // Account for ╭──[ ]─╮ format
		header := fmt.Sprintf("%s╭──[%s %s%s%s %s%s%s ]%s%s╮", borderColor, yellow, card.ID, reset, statusColor, card.Status, reset, borderColor, strings.Repeat("─", headerDashes), reset)
		// Print header without printf formatting due to ANSI codes
		fmt.Print(header)

		// Add spacing between cards
		if i < len(cards)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Print("\r\n")

	// Print status line
	for i, card := range cards {
		// Format without colors first to ensure exact 39 chars
		statusBar := generateBarPlain(card.StatusProgress, 23, "•")
		plainLine := fmt.Sprintf("     Status: %s", statusBar)
		paddedLine := fmt.Sprintf("%-39s", plainLine) // Pad to exactly 39 chars

		// Now insert colors
		labelColor := getLabelColor(card.Status)
		barColor := getStatusBarColor(card.Status) // Use status-specific color for status dots
		reset := "\033[0m"

		// Replace parts with colored versions
		coloredLine := strings.Replace(paddedLine, "Status:", labelColor+"Status:"+reset, 1)
		coloredLine = strings.Replace(coloredLine, strings.Repeat("•", (card.StatusProgress*25)/100),
			barColor+strings.Repeat("•", (card.StatusProgress*25)/100)+reset, 1)

		fmt.Print(coloredLine)
		if i < len(cards)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Print("\r\n")

	// Print jobs line
	for i, card := range cards {
		// Format without colors first to ensure exact 39 chars
		jobBar := generateCountBarPlain(card.JobCount, 25, "⏺")
		plainLine := fmt.Sprintf("  Jobs (%02d): %s", card.JobCount, jobBar)
		paddedLine := fmt.Sprintf("%-39s", plainLine) // Pad to exactly 39 chars

		// Now insert colors
		labelColor := getLabelColor(card.Status)
		barColor := getBarColor()
		reset := "\033[0m"

		// Replace parts with colored versions
		jobLabel := fmt.Sprintf("Jobs (%02d):", card.JobCount)
		coloredLine := strings.Replace(paddedLine, jobLabel, labelColor+jobLabel+reset, 1)
		// For count bars, we need to color the actual bar content (excluding trailing spaces)
		plainBar := generateCountBarPlain(card.JobCount, 25, "⏺")
		barContent := strings.TrimRight(plainBar, " ")
		if barContent != "" {
			coloredLine = strings.Replace(coloredLine, barContent, barColor+barContent+reset, 1)
		}

		fmt.Print(coloredLine)
		if i < len(cards)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Print("\r\n")

	// Print nodes line
	for i, card := range cards {
		// Format without colors first to ensure exact 39 chars
		nodeBar := generateCountBarPlain(card.NodeCount, 25, "⏺")
		plainLine := fmt.Sprintf(" Nodes (%02d): %s", card.NodeCount, nodeBar)
		paddedLine := fmt.Sprintf("%-39s", plainLine) // Pad to exactly 39 chars

		// Now insert colors
		labelColor := getLabelColor(card.Status)
		barColor := getBarColor()
		reset := "\033[0m"

		// Replace parts with colored versions
		nodeLabel := fmt.Sprintf("Nodes (%02d):", card.NodeCount)
		coloredLine := strings.Replace(paddedLine, nodeLabel, labelColor+nodeLabel+reset, 1)
		// For count bars, we need to color the actual bar content (excluding trailing spaces)
		plainBar := generateCountBarPlain(card.NodeCount, 25, "⏺")
		barContent := strings.TrimRight(plainBar, " ")
		if barContent != "" {
			coloredLine = strings.Replace(coloredLine, barContent, barColor+barContent+reset, 1)
		}

		fmt.Print(coloredLine)
		if i < len(cards)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Print("\r\n")

	// Two blank lines after each card row
	fmt.Print("\r\n")
}

func generateBarPlain(percentage, maxWidth int, char string) string {
	if percentage <= 0 {
		return strings.Repeat(" ", maxWidth) // Empty bar (spaces only)
	}

	filledWidth := (percentage * maxWidth) / 100
	if filledWidth > maxWidth {
		filledWidth = maxWidth
	}
	if filledWidth == 0 && percentage > 0 {
		filledWidth = 1 // At least one character for non-zero values
	}

	// Debug output if DEBUG env var is set
	if os.Getenv("DEBUG") != "" {
		fmt.Printf("[DEBUG] generateBar: %d%% of %d chars = %d chars filled\n", percentage, maxWidth, filledWidth)
	}

	return strings.Repeat(char, filledWidth) + strings.Repeat(" ", maxWidth-filledWidth)
}

func generateCountBarPlain(count, maxWidth int, char string) string {
	if count <= 0 {
		return strings.Repeat(" ", maxWidth) // Empty bar (spaces only)
	}

	if count <= maxWidth {
		// Show one char per count
		filledWidth := count
		return strings.Repeat(char, filledWidth) + strings.Repeat(" ", maxWidth-filledWidth)
	} else {
		// Too many to show, use (+) suffix
		dotsWidth := maxWidth - 3 // Reserve 3 chars for "(+)"
		if dotsWidth < 1 {
			dotsWidth = 1
		}
		return strings.Repeat(char, dotsWidth) + "(+)" + strings.Repeat(" ", maxWidth-dotsWidth-3)
	}
}

func runStatusWatch(intervalSeconds int, colorOption bool) {
	log := logger.GetLogger()

	// Set up signal handling for Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Channel to handle key presses
	stopChan := make(chan bool, 1)

	// Put terminal in raw mode to capture individual key presses
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to set terminal to raw mode: %v", err)))
		return
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Start goroutine to listen for key presses
	go func() {
		var b []byte = make([]byte, 1)
		for {
			n, err := os.Stdin.Read(b)
			if err != nil || n == 0 {
				continue
			}
			if b[0] == 'q' || b[0] == 'Q' || b[0] == 27 { // 27 is ESC
				stopChan <- true
				return
			}
		}
	}()

	// Removed initial info message as it gets immediately cleared and cannot be seen

	ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
	defer ticker.Stop()

	// Helper function to prepare and display status
	displayStatusForWatch := func() {
		// Prepare all data first before clearing screen
		statusOutput := prepareStatusOutput(colorOption)

		// Now clear screen and immediately display prepared content
		clearScreen()
		fmt.Print(statusOutput)
		fmt.Printf("\r\nUpdating Cluster Info every %d Seconds: Press Esc or Q to quit.\r\n", intervalSeconds)
	}

	// Display initial status
	displayStatusForWatch()

	for {
		select {
		case <-ticker.C:
			displayStatusForWatch()

		case <-stopChan:
			// Restore terminal before exiting
			term.Restore(int(os.Stdin.Fd()), oldState)
			log.Info("Exiting status watch mode.")
			return

		case <-sigChan:
			// Restore terminal before exiting
			term.Restore(int(os.Stdin.Fd()), oldState)
			log.Info("Received interrupt signal. Exiting status watch mode.")
			return
		}
	}
}

func clearScreen() {
	fmt.Print("\033[H\033[2J") // Clear screen and move cursor to home
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
