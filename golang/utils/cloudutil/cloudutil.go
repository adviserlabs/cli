package cloudutil

import (
	"strings"
)

// NormalizeCloudProvider normalizes cloud provider names to standardized formats
// Returns one of: "aws", "azure", "gcp", or the original input if not matching any known pattern
func NormalizeCloudProvider(cloud string) string {
	if cloud == "" {
		return "aws" // Default to AWS if not specified
	}

	// Convert to lowercase for case-insensitive matching
	cloud = strings.ToLower(cloud)

	// AWS variations
	if cloud == "aws" || strings.Contains(cloud, "aws") || 
	   strings.Contains(cloud, "amazon") {
		return "aws"
	}

	// Azure variations
	if cloud == "azure" || strings.Contains(cloud, "azure") || 
	   strings.Contains(cloud, "microsoft") {
		return "azure"
	}

	// GCP variations
	if cloud == "gcp" || strings.Contains(cloud, "gcp") || 
	   strings.Contains(cloud, "google") {
		return "gcp"
	}

	// Return the original input if not matching any known patterns
	return cloud
}