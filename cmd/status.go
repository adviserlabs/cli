package cmd

import (
	"bufio"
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

func NewStatusCmd() *cobra.Command {
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Display cluster and job status as cards",
		Long:  "Display cluster and job status information formatted as visual cards with optional watch mode",
		Run: func(cmd *cobra.Command, args []string) {
			watchInterval, _ := cmd.Flags().GetInt("watch")

			if watchInterval > 0 {
				runStatusWatch(watchInterval)
			} else if cmd.Flags().Changed("watch") {
				// --watch was specified without a value, use default of 2 seconds
				runStatusWatch(2)
			} else {
				displayStatus()
			}
		},
	}

	statusCmd.Flags().Int("watch", 0, "Run repeatedly every N seconds until Q or ESC is pressed (default: 2 seconds if no value specified)")

	return statusCmd
}

func prepareStatusOutput() string {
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

		// Filter DELETED clusters - only show if deleted within last 30 minutes
		if strings.ToUpper(status) == "DELETED" {
			deletedAt, exists := cluster["deleted_at"]
			if exists && deletedAt != nil {
				deletedAtStr := fmt.Sprintf("%v", deletedAt)
				if deletedTime, err := time.Parse(time.RFC3339, deletedAtStr); err == nil {
					// Only show if deleted within last 30 minutes
					if time.Since(deletedTime) > 30*time.Minute {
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

	// Render cards to string
	renderStatusCardsToString(&output, cards, maxJobs, maxNodes)

	return output.String()
}

func displayStatus() {
	log := logger.GetLogger()

	// Get clusters using existing ListClusters function
	filter := ClusterFilter{
		ShowingAllStatuses: true, // Show all statuses including deleted
	}

	clusters, err := ListClusters(filter)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to get clusters: %v", err)))
		return
	}

	// Get job counts for each cluster
	jobCounts, err := getJobCounts()
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to get job counts: %v", err)))
		return
	}

	// Convert clusters to card data
	cards := make([]StatusCardData, 0, len(clusters))
	maxJobs := 0
	maxNodes := 0

	for _, cluster := range clusters {
		clusterID := fmt.Sprintf("%v", cluster["id"])
		status := fmt.Sprintf("%v", cluster["status"])

		// Filter DELETED clusters - only show if deleted within last 30 minutes
		if strings.ToUpper(status) == "DELETED" {
			deletedAt, exists := cluster["deleted_at"]
			if exists && deletedAt != nil {
				deletedAtStr := fmt.Sprintf("%v", deletedAt)
				if deletedTime, err := time.Parse(time.RFC3339, deletedAtStr); err == nil {
					// Only show if deleted within last 30 minutes
					if time.Since(deletedTime) > 30*time.Minute {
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

	// Render cards
	renderStatusCards(cards, maxJobs, maxNodes)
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

	// Try to get cluster progress from .env file first (read directly from file to get latest values)
	progressKey := fmt.Sprintf("CLUSTER_%s_PROGRESS", clusterID)
	progressStr := envutil.GetEnvValueFromFile(progressKey)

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
			fmt.Printf("[DEBUG] Cluster %s: No .env value found, using default %d%% for status %s\n", clusterID, progress, status)
		}
	}

	return progress
}

func getLatestJobProgress(clusterID string) int {
	// Read the entire .env file to find all job progress variables for this cluster
	envFile := ".env"
	file, err := os.Open(envFile)
	if err != nil {
		return -1 // No .env file
	}
	defer file.Close()

	pattern := fmt.Sprintf("CLUSTER_%s_JOB_", clusterID)
	maxJobID := -1
	maxJobProgress := -1

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, pattern) && strings.Contains(line, "_PROGRESS=") {
			// Extract job ID from CLUSTER_nnn_JOB_jjj_PROGRESS=p
			parts := strings.Split(line, "=")
			if len(parts) != 2 {
				continue
			}

			// Extract job ID from the key
			key := parts[0]
			progressStr := parts[1]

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
		output.WriteString("No clusters found\r\n")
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
		renderCardRowToString(output, cards[i:min(i+columns, len(cards))], maxNodes)
		if i+columns < len(cards) {
			output.WriteString("\r\n") // Empty line between rows
		}
	}
}

func renderStatusCards(cards []StatusCardData, maxJobs, maxNodes int) {
	if len(cards) == 0 {
		fmt.Println("No clusters found")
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

func renderCardRowToString(output *strings.Builder, cards []StatusCardData, maxNodes int) {
	const reset = "\033[0m"
	const green = "\033[32m"
	const yellow = "\033[33m"
	const cardWidth = 39    // Full card width
	const contentWidth = 37 // Content width inside cards

	// Print headers (39 characters wide)
	for i, card := range cards {
		statusColor := getStatusColor(card.Status)
		headerText := fmt.Sprintf("%s %s", card.ID, card.Status)
		headerDashes := cardWidth - len(headerText) - 6 // Account for --[ ] format
		header := fmt.Sprintf("%s--[%s %s%s%s %s%s%s ]%s%s", green, yellow, card.ID, reset, statusColor, card.Status, reset, green, strings.Repeat("-", headerDashes), reset)
		output.WriteString(header)

		// Add spacing between cards
		if i < len(cards)-1 {
			output.WriteString("  ")
		}
	}
	output.WriteString("\r\n")

	// Print status line
	for i, card := range cards {
		// Format without colors first to ensure exact 39 chars
		statusBar := generateBarPlain(card.StatusProgress, 25)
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

		output.WriteString(coloredLine)
		if i < len(cards)-1 {
			output.WriteString("  ")
		}
	}
	output.WriteString("\r\n")

	// Print jobs line
	for i, card := range cards {
		// Format without colors first to ensure exact 39 chars
		jobBar := generateCountBarPlain(card.JobCount, 25)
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
		plainBar := generateCountBarPlain(card.JobCount, 25)
		barContent := strings.TrimRight(plainBar, " ")
		if barContent != "" {
			coloredLine = strings.Replace(coloredLine, barContent, barColor+barContent+reset, 1)
		}

		output.WriteString(coloredLine)
		if i < len(cards)-1 {
			output.WriteString("  ")
		}
	}
	output.WriteString("\r\n")

	// Print nodes line
	for i, card := range cards {
		// Format without colors first to ensure exact 39 chars
		nodeBar := generateCountBarPlain(card.NodeCount, 25)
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
		plainBar := generateCountBarPlain(card.NodeCount, 25)
		barContent := strings.TrimRight(plainBar, " ")
		if barContent != "" {
			coloredLine = strings.Replace(coloredLine, barContent, barColor+barContent+reset, 1)
		}

		output.WriteString(coloredLine)
		if i < len(cards)-1 {
			output.WriteString("  ")
		}
	}
	output.WriteString("\r\n")

	// Two blank lines after each card row
	output.WriteString("\r\n")
}

func renderCardRow(cards []StatusCardData, maxNodes int) {
	const reset = "\033[0m"
	const green = "\033[32m"
	const yellow = "\033[33m"
	const cardWidth = 39    // Full card width
	const contentWidth = 37 // Content width inside cards

	// Print headers (39 characters wide)
	for i, card := range cards {
		statusColor := getStatusColor(card.Status)
		headerText := fmt.Sprintf("%s %s", card.ID, card.Status)
		headerDashes := cardWidth - len(headerText) - 6 // Account for --[ ] format
		header := fmt.Sprintf("%s--[%s %s%s%s %s%s%s ]%s%s", green, yellow, card.ID, reset, statusColor, card.Status, reset, green, strings.Repeat("-", headerDashes), reset)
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
		statusBar := generateBarPlain(card.StatusProgress, 25)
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
		jobBar := generateCountBarPlain(card.JobCount, 25)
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
		plainBar := generateCountBarPlain(card.JobCount, 25)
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
		nodeBar := generateCountBarPlain(card.NodeCount, 25)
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
		plainBar := generateCountBarPlain(card.NodeCount, 25)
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

func generateBarPlain(percentage, maxWidth int) string {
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

	return strings.Repeat("•", filledWidth) + strings.Repeat(" ", maxWidth-filledWidth)
}

func generateCountBarPlain(count, maxWidth int) string {
	if count <= 0 {
		return strings.Repeat(" ", maxWidth) // Empty bar (spaces only)
	}

	if count <= maxWidth {
		// Show one • per count
		filledWidth := count
		return strings.Repeat("•", filledWidth) + strings.Repeat(" ", maxWidth-filledWidth)
	} else {
		// Too many to show, use (+) suffix
		dotsWidth := maxWidth - 3 // Reserve 3 chars for "(+)"
		if dotsWidth < 1 {
			dotsWidth = 1
		}
		return strings.Repeat("•", dotsWidth) + "(+)" + strings.Repeat(" ", maxWidth-dotsWidth-3)
	}
}

func runStatusWatch(intervalSeconds int) {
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

	log.Info(fmt.Sprintf("Status watch mode started (updating every %d seconds). Press 'Q' or 'ESC' to exit.", intervalSeconds))

	ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
	defer ticker.Stop()

	// Helper function to prepare and display status
	displayStatusForWatch := func() {
		// Prepare all data first before clearing screen
		statusOutput := prepareStatusOutput()

		// Now clear screen and immediately display prepared content
		clearScreen()
		fmt.Print(statusOutput)
		fmt.Print("\r\nPress 'Q' or 'ESC' to exit watch mode...\r\n")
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
