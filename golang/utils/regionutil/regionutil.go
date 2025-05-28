package regionutil

// GetDefaultRegion returns the appropriate default region based on the cloud provider
func GetDefaultRegion(cloud string) string {
	// Default regions for different cloud providers
	// TODO: ask AIML for a default region. fallback on these dumb values if it times out in 1s.
	switch cloud {
	case "aws":
		return "us-west-2"
	case "azure":
		return "centralus"
	case "gcp":
		return "us-central1"
	default:
		return "us-west-2" // Default to AWS region if cloud is unknown
	}
}
