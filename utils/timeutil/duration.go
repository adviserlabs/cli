package timeutil

import (
	"fmt"
	"time"

	"github.com/adviserlabs/cli/golang/utils/logger"
)

// CalculateDuration computes the duration string from start and end timestamps
// This function is used for both cluster uptime and job duration calculations
func CalculateDuration(startVal, endVal interface{}) string {
	log := logger.GetLogger()

	// Parse start timestamp
	var startTime time.Time
	var err error

	switch v := startVal.(type) {
	case string:
		if v == "" {
			return "N/A"
		}
		// Try parsing common timestamp formats
		formats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05.000Z",
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
		}
		for _, format := range formats {
			startTime, err = time.Parse(format, v)
			if err == nil {
				break
			}
		}
		if err != nil {
			log.Debug(fmt.Sprintf("Could not parse start timestamp '%v': %v", v, err))
			return "N/A"
		}
	default:
		log.Debug(fmt.Sprintf("Unexpected type for start timestamp: %T", startVal))
		return "N/A"
	}

	// Determine end time (end timestamp or current time)
	var endTime time.Time
	if endVal == nil {
		endTime = time.Now()
	} else {
		switch v := endVal.(type) {
		case string:
			if v == "" || v == "null" {
				endTime = time.Now()
			} else {
				// Try parsing end timestamp
				formats := []string{
					time.RFC3339,
					"2006-01-02T15:04:05.000Z",
					"2006-01-02T15:04:05Z",
					"2006-01-02T15:04:05",
					"2006-01-02 15:04:05",
				}
				for _, format := range formats {
					endTime, err = time.Parse(format, v)
					if err == nil {
						break
					}
				}
				if err != nil {
					log.Debug(fmt.Sprintf("Could not parse end timestamp '%v': %v", v, err))
					endTime = time.Now()
				}
			}
		default:
			endTime = time.Now()
		}
	}

	// Calculate duration
	duration := endTime.Sub(startTime)
	if duration < 0 {
		return "N/A"
	}

	// Format duration based on requirements
	totalMinutes := int(duration.Minutes())

	if totalMinutes < 60 {
		return fmt.Sprintf("%dm", totalMinutes)
	}

	totalHours := totalMinutes / 60
	remainingMinutes := totalMinutes % 60

	if totalHours < 24 {
		return fmt.Sprintf("%dh %dm", totalHours, remainingMinutes)
	}

	totalDays := totalHours / 24
	remainingHours := totalHours % 24

	return fmt.Sprintf("%dd %dh %dm", totalDays, remainingHours, remainingMinutes)
}
