package cloudtypes

import "strings"

// TODO: To make this data structure dynamic and updated from cloud providers:
// 1. Create API clients for AWS, Azure, and GCP to fetch instance types programmatically
// 2. Implement caching mechanism with TTL to avoid frequent API calls
// 3. Add background refresh task that updates the data periodically (e.g., weekly)
// 4. Implement fallback to static data if API calls fail
// 5. Add filtering capabilities to query by features (vCPUs, memory, etc.)

// CloudInstanceTypes contains instance types for different cloud providers
// categorized by optimization type (compute, GPU, storage)
type CloudInstanceTypes struct {
	AWS   InstanceTypesByCategory
	Azure InstanceTypesByCategory
	GCP   InstanceTypesByCategory
}

// InstanceTypesByCategory groups instance types by their optimization category
type InstanceTypesByCategory struct {
	Compute []InstanceType
	GPU     []InstanceType
	Storage []InstanceType
}

// InstanceType represents a cloud instance type with its details
type InstanceType struct {
	Name        string
	Description string
	Default     bool
}

// GetCloudInstanceTypes returns the static mapping of cloud instance types
// if Default: true, then it will say "recommended" during cluster/run creation
func GetCloudInstanceTypes() CloudInstanceTypes {
	return CloudInstanceTypes{
		AWS: InstanceTypesByCategory{
			Compute: []InstanceType{
				{Name: "t2.medium", Description: "2 vCPU, 4 GiB RAM", Default: true},
				{Name: "c5.large", Description: "2 vCPU, 4 GiB RAM, compute-optimized"},
				{Name: "c5.xlarge", Description: "4 vCPU, 8 GiB RAM, compute-optimized"},
			},
			GPU: []InstanceType{
				{Name: "p3.2xlarge", Description: "1 NVIDIA V100 GPU, 8 vCPU, 16 GiB RAM", Default: true},
				{Name: "g4dn.xlarge", Description: "1 NVIDIA T4 GPU, 4 vCPU, 16 GiB RAM"},
				{Name: "g5.xlarge", Description: "1 NVIDIA A10G GPU, 4 vCPU, 16 GiB RAM"},
			},
			Storage: []InstanceType{
				{Name: "i3.large", Description: "2 vCPU, 15.25 GiB RAM, NVMe SSD", Default: true},
				{Name: "i3.xlarge", Description: "4 vCPU, 30.5 GiB RAM, NVMe SSD"},
				{Name: "d2.xlarge", Description: "4 vCPU, 30.5 GiB RAM, HDD storage-optimized"},
			},
		},
		Azure: InstanceTypesByCategory{
			Compute: []InstanceType{
				{Name: "Standard_B2ms", Description: "2 vCPU, 8 GiB RAM, burstable performance", Default: true},
				{Name: "Standard_D2s_v5", Description: "2 vCPU, 8 GiB RAM, general purpose"},
				{Name: "Standard_F4s_v2", Description: "4 vCPU, 8 GiB RAM, compute-optimized"},
			},
			GPU: []InstanceType{
				{Name: "Standard_NC4as_T4_v3", Description: "1 NVIDIA T4 GPU, 4 vCPU, 28 GiB RAM", Default: true},
				{Name: "Standard_NC8as_T4_v3", Description: "1 NVIDIA T4 GPU, 8 vCPU, 56 GiB RAM"},
				{Name: "Standard_NC16as_T4_v3", Description: "1 NVIDIA T4 GPU, 16 vCPU, 110 GiB RAM"},
			},
			Storage: []InstanceType{
				{Name: "Standard_L8s_v3", Description: "8 vCPU, 64 GiB RAM, NVMe SSD storage-optimized", Default: true},
				{Name: "Standard_L16s_v3", Description: "16 vCPU, 128 GiB RAM, NVMe SSD storage-optimized"},
				{Name: "Standard_L8as_v3", Description: "8 vCPU, 64 GiB RAM, NVMe SSD storage-optimized (AMD)"},
			},
		},
		GCP: InstanceTypesByCategory{
			Compute: []InstanceType{
				{Name: "n2-standard-2", Description: "2 vCPU, 8 GiB RAM", Default: true},
				{Name: "c2-standard-4", Description: "4 vCPU, 16 GiB RAM, compute-optimized"},
				{Name: "c2-standard-8", Description: "8 vCPU, 32 GiB RAM, compute-optimized"},
			},
			GPU: []InstanceType{
				{Name: "n1-standard-4-nvidia-tesla-t4", Description: "1 NVIDIA T4 GPU, 4 vCPU, 15 GiB RAM", Default: true},
				{Name: "n1-standard-8-nvidia-tesla-v100", Description: "1 NVIDIA V100 GPU, 8 vCPU, 30 GiB RAM"},
				{Name: "a2-highgpu-1g", Description: "1 NVIDIA A100 GPU, 12 vCPU, 85 GiB RAM"},
			},
			Storage: []InstanceType{
				{Name: "n2-highmem-2", Description: "2 vCPU, 16 GiB RAM, memory-optimized", Default: true},
				{Name: "n2-highmem-4", Description: "4 vCPU, 32 GiB RAM, memory-optimized"},
				{Name: "n1-megamem-4", Description: "4 vCPU, 64 GiB RAM, memory-optimized"},
			},
		},
	}
}

// GetDefaultInstanceType returns the default instance type for a given cloud provider
func GetDefaultInstanceType(cloud string) string {
	types := GetCloudInstanceTypes()

	switch cloud {
	case "aws":
		return types.AWS.Compute[0].Name
	case "azure":
		return types.Azure.Compute[0].Name
	case "gcp":
		return types.GCP.Compute[0].Name
	default:
		return types.AWS.Compute[0].Name
	}
}

// GetInstanceTypesForCloud returns all instance types for a given cloud provider
func GetInstanceTypesForCloud(cloud string) []InstanceType {
	types := GetCloudInstanceTypes()
	var result []InstanceType

	switch cloud {
	case "aws":
		result = append(result, types.AWS.Compute...)
		result = append(result, types.AWS.GPU...)
		result = append(result, types.AWS.Storage...)
	case "azure":
		result = append(result, types.Azure.Compute...)
		result = append(result, types.Azure.GPU...)
		result = append(result, types.Azure.Storage...)
	case "gcp":
		result = append(result, types.GCP.Compute...)
		result = append(result, types.GCP.GPU...)
		result = append(result, types.GCP.Storage...)
	default:
		result = append(result, types.AWS.Compute...)
		result = append(result, types.AWS.GPU...)
		result = append(result, types.AWS.Storage...)
	}

	return result
}

// IsInstanceTypeTooSmall checks if an instance type is too small for proper operation
// (less than 1GB RAM and 2 CPUs). Returns true if the instance is too small.
func IsInstanceTypeTooSmall(cloud, instanceType string) bool {
	cloud = strings.ToLower(cloud)
	instanceType = strings.ToLower(instanceType)

	switch cloud {
	case "aws":
		// AWS tiny instances (less than 1GB RAM or 1 CPU)
		return strings.Contains(instanceType, ".nano") || strings.Contains(instanceType, ".micro")
	case "azure":
		// Azure tiny instances (A0, A1, B0, B1 series have insufficient resources)
		return strings.Contains(instanceType, "_a0_") || strings.Contains(instanceType, "_a1_") ||
			strings.Contains(instanceType, "_b0_") || strings.Contains(instanceType, "_b1_")
	case "gcp":
		// GCP tiny instances (micro and small e2/f1 instances)
		return strings.Contains(instanceType, "e2-micro") || strings.Contains(instanceType, "e2-small") ||
			strings.Contains(instanceType, "f1-micro")
	default:
		// Default to AWS validation
		return strings.Contains(instanceType, ".nano") || strings.Contains(instanceType, ".micro")
	}
}
