package cloudtypes

import (
	"strings"
)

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
	CPU []*Instance
	GPU []*Instance
	RAM []*Instance
}

// Instance represents a cloud instance type with its details
type Instance struct {
	Type          string
	Description   string
	CPU           int
	GPU           int
	RAM           float64
	IsRecommended bool
}

func (i Instance) IsSupersetOf(other Instance) bool {
	return i.CPU >= other.CPU && i.GPU >= other.GPU && i.RAM >= other.RAM
}

// GetCloudInstanceTypes returns the static mapping of cloud instance types
// if Default: true, then it will say "recommended" during cluster/run creation
func GetCloudInstanceTypes() CloudInstanceTypes {
	return CloudInstanceTypes{
		AWS: InstanceTypesByCategory{
			CPU: []*Instance{
				{
					Type:        "t2.medium",
					Description: "2 vCPU, 4 GiB RAM",
					CPU:         2,
					RAM:         4,
				},
				{
					Type:        "c5.large",
					Description: "2 vCPU, 4 GiB RAM, compute-optimized",
					CPU:         2,
					RAM:         4,
				},
				{
					Type:        "c5.xlarge",
					Description: "4 vCPU, 8 GiB RAM, compute-optimized",
					CPU:         4,
					RAM:         8,
				},
			},
			GPU: []*Instance{
				{
					Type:        "g4dn.xlarge",
					Description: "1 NVIDIA T4 GPU, 4 vCPU, 16 GiB RAM",
					CPU:         4,
					GPU:         1,
					RAM:         16,
				},
				{
					Type:        "g5.xlarge",
					Description: "1 NVIDIA A10G GPU, 4 vCPU, 16 GiB RAM",
					CPU:         4,
					GPU:         1,
					RAM:         16,
				},
				{
					Type:        "g4dn.12xlarge",
					Description: "4 NVIDIA T4 GPUs, 48 vCPU, 192 GiB RAM",
					CPU:         48,
					GPU:         4,
					RAM:         192,
				},
			},
			RAM: []*Instance{
				{
					Type:        "i3.large",
					Description: "2 vCPU, 15.25 GiB RAM, NVMe SSD",
					CPU:         2,
					RAM:         15.25,
				},
				{
					Type:        "i3.xlarge",
					Description: "4 vCPU, 30.5 GiB RAM, NVMe SSD",
					CPU:         4,
					RAM:         30.5,
				},
				{
					Type:        "d2.xlarge",
					Description: "4 vCPU, 30.5 GiB RAM, HDD storage-optimized",
					CPU:         4,
					RAM:         30.5,
				},
			},
		},
		Azure: InstanceTypesByCategory{
			CPU: []*Instance{
				{
					Type:        "Standard_B2ms",
					Description: "2 vCPU, 8 GiB RAM, burstable performance",
					CPU:         2,
					RAM:         8,
				},
				{
					Type:        "Standard_D2s_v5",
					Description: "2 vCPU, 8 GiB RAM, general purpose",
					CPU:         2,
					RAM:         8,
				},
				{
					Type:        "Standard_F4s_v2",
					Description: "4 vCPU, 8 GiB RAM, compute-optimized",
					CPU:         4,
					RAM:         8,
				},
			},
			GPU: []*Instance{
				{
					Type:        "Standard_NC4as_T4_v3",
					Description: "1 NVIDIA T4 GPU, 4 vCPU, 28 GiB RAM",
					GPU:         1,
					CPU:         4,
					RAM:         28,
				},
				{
					Type:        "Standard_NC8as_T4_v3",
					Description: "1 NVIDIA T4 GPU, 8 vCPU, 56 GiB RAM",
					GPU:         1,
					CPU:         8,
					RAM:         56,
				},
				{
					Type:        "Standard_NC16as_T4_v3",
					Description: "1 NVIDIA T4 GPU, 16 vCPU, 110 GiB RAM",
					GPU:         1,
					CPU:         16,
					RAM:         110,
				},
			},
			RAM: []*Instance{
				{
					Type:        "Standard_L8s_v3",
					Description: "8 vCPU, 64 GiB RAM, NVMe SSD storage-optimized", IsRecommended: true,
					CPU: 8,
					RAM: 64,
				},
				{
					Type:        "Standard_L16s_v3",
					Description: "16 vCPU, 128 GiB RAM, NVMe SSD storage-optimized",
					CPU:         16,
					RAM:         128,
				},
				{
					Type:        "Standard_L8as_v3",
					Description: "8 vCPU, 64 GiB RAM, NVMe SSD storage-optimized (AMD)",
					CPU:         8,
					RAM:         64,
				},
			},
		},
		GCP: InstanceTypesByCategory{
			CPU: []*Instance{
				{
					Type:        "n2-standard-2",
					Description: "2 vCPU, 8 GiB RAM",
					CPU:         2,
					RAM:         8,
				},
				{
					Type:        "c2-standard-4",
					Description: "4 vCPU, 16 GiB RAM, compute-optimized",
					CPU:         4,
					RAM:         16,
				},
				{
					Type:        "c2-standard-8",
					Description: "8 vCPU, 32 GiB RAM, compute-optimized",
					CPU:         8,
					RAM:         32,
				},
			},
			GPU: []*Instance{
				{
					Type:        "n1-standard-4-nvidia-tesla-t4",
					Description: "1 NVIDIA T4 GPU, 4 vCPU, 15 GiB RAM",
					CPU:         4,
					GPU:         1,
					RAM:         15,
				},
				{
					Type:        "n1-standard-8-nvidia-tesla-v100",
					Description: "1 NVIDIA V100 GPU, 8 vCPU, 30 GiB RAM",
					CPU:         8,
					GPU:         1,
					RAM:         30,
				},
				{
					Type:        "a2-highgpu-1g",
					Description: "1 NVIDIA A100 GPU, 12 vCPU, 85 GiB RAM",
					CPU:         12,
					GPU:         1,
					RAM:         85,
				},
			},
			RAM: []*Instance{
				{
					Type:        "n2-highmem-2",
					Description: "2 vCPU, 16 GiB RAM, memory-optimized",
					CPU:         2,
					RAM:         16,
				},
				{
					Type:        "n2-highmem-4",
					Description: "4 vCPU, 32 GiB RAM, memory-optimized",
					CPU:         4,
					RAM:         32,
				},
				{
					Type:        "n1-megamem-4",
					Description: "4 vCPU, 64 GiB RAM, memory-optimized",
					CPU:         4,
					RAM:         64,
				},
			},
		},
	}
}

// GetCheapestInstanceType returns the default instance type for a given cloud provider
func GetCheapestInstanceType(instances []*Instance) string {
	return instances[0].Type
}

// GetFastestInstanceType naively returns the last instance type in the list, which likely will be fastest
func GetFastestInstanceType(instances []*Instance) string {
	return instances[len(instances)-1].Type
}

// GetMatchingInstances returns all instance types for a given cloud provider
func GetMatchingInstances(cloud string, filter Instance) []*Instance {
	types := GetCloudInstanceTypes()

	instanceTypesByCategory := types.AWS
	switch cloud {
	case "azure":
		instanceTypesByCategory = types.Azure
	case "gcp":
		instanceTypesByCategory = types.GCP
	}

	var instances []*Instance
	instances = append(instances, filterAndMarkRecommended(instanceTypesByCategory.CPU, filter)...)
	instances = append(instances, filterAndMarkRecommended(instanceTypesByCategory.RAM, filter)...)
	instances = append(instances, filterAndMarkRecommended(instanceTypesByCategory.GPU, filter)...)

	return instances
}

func filterAndMarkRecommended(input []*Instance, filter Instance) []*Instance {
	var output []*Instance
	isFirst := true

	for _, instance := range input {
		if instance.IsSupersetOf(filter) {
			output = append(output, instance)
			instance.IsRecommended = isFirst
			isFirst = false
		}
	}

	return output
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
