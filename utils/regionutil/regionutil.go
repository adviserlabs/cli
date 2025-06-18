package regionutil

import "strings"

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

// GetValidRegions returns a list of valid regions for the specified cloud provider
func GetValidRegions(cloud string) []string {
	switch strings.ToLower(cloud) {
	case "aws":
		return []string{
			"us-east-1", "us-east-2", "us-west-1", "us-west-2",
			"ca-central-1", "ca-west-1",
			"eu-central-1", "eu-central-2", "eu-west-1", "eu-west-2", "eu-west-3",
			"eu-north-1", "eu-south-1", "eu-south-2",
			"ap-northeast-1", "ap-northeast-2", "ap-northeast-3",
			"ap-southeast-1", "ap-southeast-2", "ap-southeast-3", "ap-southeast-4",
			"ap-south-1", "ap-south-2", "ap-east-1",
			"sa-east-1", "af-south-1", "me-south-1", "me-central-1",
			"il-central-1",
		}
	case "azure":
		return []string{
			"eastus", "eastus2", "westus", "westus2", "centralus", "northcentralus", "southcentralus",
			"northeurope", "westeurope", "eastasia", "southeastasia", "japaneast", "japanwest",
			"australiaeast", "australiasoutheast", "brazilsouth", "canadacentral", "canadaeast",
			"uksouth", "ukwest", "koreacentral", "koreasouth", "francecentral", "southafricanorth",
		}
	case "gcp":
		return []string{
			"us-central1", "us-east1", "us-east4", "us-west1", "us-west2", "us-west3", "us-west4",
			"europe-north1", "europe-west1", "europe-west2", "europe-west3", "europe-west4", "europe-west6",
			"asia-east1", "asia-east2", "asia-northeast1", "asia-northeast2", "asia-northeast3",
			"asia-south1", "asia-southeast1", "asia-southeast2", "australia-southeast1",
			"northamerica-northeast1", "southamerica-east1",
		}
	default:
		return GetValidRegions("aws") // Default to AWS regions
	}
}

// IsValidRegion checks if a region is valid for the specified cloud provider
func IsValidRegion(cloud, region string) bool {
	validRegions := GetValidRegions(cloud)
	regionLower := strings.ToLower(region)
	
	for _, validRegion := range validRegions {
		if strings.ToLower(validRegion) == regionLower {
			return true
		}
	}
	return false
}

// GetValidRegionsString returns a comma-separated string of valid regions for the cloud provider
func GetValidRegionsString(cloud string) string {
	validRegions := GetValidRegions(cloud)
	return strings.Join(validRegions, ", ")
}
