package regionutil

// GetDefaultRegion returns the appropriate default region based on the cloud provider
func GetDefaultRegion(cloud string) string {
	// Default regions for different cloud providers
	// TODO: If user is logged in, check the cluster table to see what is the most common
	// region used, and return that. Failing that, return the values here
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
