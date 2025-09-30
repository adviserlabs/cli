package cluster

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/adviserlabs/cli/golang/utils/cloudtypes"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/clusterutil"
	utils "github.com/adviserlabs/cli/golang/utils/input"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/regionutil"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/adviserlabs/cli/golang/utils/storageutil"
	"github.com/adviserlabs/cli/golang/utils/validation"
	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create",
		Short:   "Create a cluster",
		Long:    "Create a new cluster on the specified Cloud, Region, with optional workdir and setup commands to help configure the cluster",
		Example: "adviser cluster create --store my-input --store https://account.blob.core.windows.net/my-output",
		Run:     create,
	}

	cmd.Flags().String("cloud", "", "Cloud provider (aws, azure, gcp)")
	cmd.Flags().String("region", "", "Region for the cluster")
	cmd.Flags().String("instance-type", "", "Instance type for the cluster")
	cmd.Flags().String("workdir", "", "Working directory to upload to the cluster")
	cmd.Flags().String("setup", "", "Setup command to run in the cluster")
	cmd.Flags().String("storage-size", "", "Size of storage to provision (e.g. '1TB', '500GB', '1MiB')")
	cmd.Flags().String("nodeos-image-id", "", "OS image ID for the instance (mainly for AWS)")
	cmd.Flags().String("short-name", "", "Short name for the cluster (up to 24 UTF-8 characters)")
	cmd.Flags().StringSlice("store", nil, "Adviser Stores or Azure Blob Storage URLs")
	cmd.Flags().Int("num-nodes", 1, "Number of nodes to provision")

	return cmd
}

func create(cmd *cobra.Command, args []string) {
	log := logger.GetLogger()

	// Get values from flags if provided
	cloudRaw, _ := cmd.Flags().GetString("cloud")
	// Normalize cloud immediately
	cloud := cloudutil.NormalizeCloudProvider(cloudRaw)
	region, _ := cmd.Flags().GetString("region")
	instanceType, _ := cmd.Flags().GetString("instance-type")
	workDir, _ := cmd.Flags().GetString("workdir")
	setup, _ := cmd.Flags().GetString("setup")
	storageSizeStr, _ := cmd.Flags().GetString("storage-size")
	nodeOSImageID, _ := cmd.Flags().GetString("nodeos-image-id")
	shortName, _ := cmd.Flags().GetString("short-name")
	stores, _ := cmd.Flags().GetStringSlice("store")
	numNodes, _ := cmd.Flags().GetInt("num-nodes")

	// Only prompt for values that weren't provided as flags
	fields := []utils.Field{}

	// First, collect the cloud provider if it wasn't provided as a flag
	cloudValue := cloud
	if cloudValue == "" {
		// If cloud wasn't provided as a flag, collect it interactively first
		cloudFields := []utils.Field{
			{
				Key:    "cloud",
				Prompt: "Cloud provider",
				Validator: func(input string) bool {
					normalized := cloudutil.NormalizeCloudProvider(input)
					return normalized == "aws" || normalized == "azure" || normalized == "gcp"
				},
				Default:     "aws",
				ErrorPrompt: "Please choose between aws, azure, and gcp.",
			},
		}

		cloudInfo := utils.CollectInputFields(cloudFields)
		cloudValue = cloudutil.NormalizeCloudProvider(cloudInfo["cloud"])
	}

	// Now prompt for region with appropriate default based on selected cloud provider
	if region == "" {
		fields = append(fields, utils.Field{
			Key:     "region",
			Prompt:  fmt.Sprintf("Region for %s", cloudValue),
			Default: regionutil.GetDefaultRegion(cloudValue),
		})
	}

	if instanceType == "" {
		// Use the cloud value we already collected

		// Get all instance types for the selected cloud
		instancesForCloud := cloudtypes.GetInstanceTypesForCloud(cloudValue)

		// Get default instance type for the cloud
		defaultInstanceType := cloudtypes.GetDefaultInstanceType(cloudValue)

		// Create a formatted list of available instance types
		var instanceTypesList string
		for _, instance := range instancesForCloud {
			defaultMark := ""
			if instance.Default {
				defaultMark = " (recommended)"
			}
			instanceTypesList += fmt.Sprintf("\n - %s: %s%s",
				instance.Name, instance.Description, defaultMark)
		}

		// Create the input field with cloud-specific instance types
		fields = append(fields, utils.Field{
			Key:        "instanceType",
			Prompt:     "Instance type",
			PreMessage: fmt.Sprintf("Suggestions for %s:%s", cloudValue, instanceTypesList),
			Validator: func(input string) bool {
				// Prevent tiny instances using centralized validation
				return !cloudtypes.IsInstanceTypeTooSmall(cloudValue, input)
			},
			Default:     defaultInstanceType,
			ErrorPrompt: "Invalid instance type. Small instances (AWS: nano/micro, Azure: A0/A1/B0/B1, GCP: e2-micro/e2-small/f1-micro) have insufficient resources to function properly.",
		})
	}

	if workDir == "" {
		fields = append(fields, utils.Field{
			Key:     "workDir",
			Prompt:  "Working directory",
			Default: ".",
		})
	}

	if setup == "" {
		// Check if working directory contains requirements.txt and run command contains python
		workDirValue := workDir
		if workDirValue == "" {
			workDirValue = "." // Default if not provided
		}

		// I think Sky needs setup cmd on cluster create so make it a no-op
		defaultSetup := "echo 'Adviser Empty Cluster Setup'"

		// Check for Python
		_, reqTxtErr := os.Stat(filepath.Join(workDirValue, "requirements.txt"))
		// Check for Rust
		_, cargoTomlErr := os.Stat(filepath.Join(workDirValue, "Cargo.toml"))
		// Check for Ruby
		_, gemfileErr := os.Stat(filepath.Join(workDirValue, "Gemfile"))
		// Check for Golang
		_, goModErr := os.Stat(filepath.Join(workDirValue, "go.mod"))

		if reqTxtErr == nil {
			defaultSetup = "pip install -r requirements.txt"
		} else if cargoTomlErr == nil {
			defaultSetup = "cargo build"
		} else if gemfileErr == nil {
			defaultSetup = "bundle install"
		} else if goModErr == nil {
			defaultSetup = "go mod download"
		}

		fields = append(fields, utils.Field{
			Key:     "setup",
			Prompt:  "Cluster Setup Cmd",
			Default: defaultSetup,
		})
	}

	// Collect any missing values interactively
	clusterCreateInfo := make(map[string]string)
	if len(fields) > 0 {
		clusterCreateInfo = utils.CollectInputFields(fields)
	}

	// Set values from flags that were provided
	if cloud != "" {
		clusterCreateInfo["cloud"] = cloud
	}
	if region != "" {
		clusterCreateInfo["region"] = region
	}
	// No else needed - region was already collected with the appropriate default
	if instanceType != "" {
		clusterCreateInfo["instanceType"] = instanceType
	}
	if workDir != "" {
		clusterCreateInfo["workDir"] = workDir
	}
	if setup != "" {
		clusterCreateInfo["setup"] = setup
	}
	if nodeOSImageID != "" {
		clusterCreateInfo["nodeos_image_id"] = nodeOSImageID
	}

	// Check if setup command from input is empty and substitute with echo command
	if setupFromInput, exists := clusterCreateInfo["setup"]; exists && setupFromInput == "" {
		clusterCreateInfo["setup"] = "echo 'Adviser Empty Cluster Setup'"
		log.Info("Cluster setup command cannot be blank. Using simple echo command which is quick and has no side-effects.")
	}

	// Validate storage size if provided and convert to GiB
	var storageSizeGiB int64
	if storageSizeStr != "" {
		storageBytes, err := storageutil.ParseStorageSize(storageSizeStr)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Invalid storage size format: %v", err)))
			return
		}
		storageSizeGiB = storageBytes / (1024 * 1024 * 1024) // Convert bytes to GiB
		log.Debug(fmt.Sprintf("Storage-Size of %d GiB (%d bytes) should be allocated per node.", storageSizeGiB, storageBytes))
	}

	// Validate short-name if provided (max 24 UTF-8 characters)
	if shortName != "" {
		shortNameRunes := []rune(shortName)
		if len(shortNameRunes) > 24 {
			log.Error(requestid.FormatError(fmt.Sprintf("Short name must be 24 UTF-8 characters or less. Current length: %d characters", len(shortNameRunes))))
			return
		}
	}

	// we cannot support tiniest of instances
	instanceType = clusterCreateInfo["instanceType"]
	cloud = clusterCreateInfo["cloud"]
	region = clusterCreateInfo["region"]
	setup = clusterCreateInfo["setup"]

	// Validate setup command for common issues
	validation.ValidateSetupCommand(setup)

	// Validate region is valid for the specified cloud provider
	if !regionutil.IsValidRegion(cloud, region) {
		validRegions := regionutil.GetValidRegionsString(cloud)
		log.Error(requestid.FormatError(fmt.Sprintf("Invalid region '%s' for %s. Valid regions are: %s", region, cloud, validRegions)))
		return
	}

	// Check for tiny instances across all cloud providers
	if cloudtypes.IsInstanceTypeTooSmall(cloud, instanceType) {
		log.Error(requestid.FormatError(fmt.Sprintf("Small instances have insufficient resources to function properly. You specified instance type of %v for %v.", instanceType, cloud)))
		return
	}

	// clusterCreateInfo["workDir"] may need ~ interpolation
	workDir = clusterCreateInfo["workDir"]
	if workDir != "" && workDir[0] == '~' {
		// Get the home directory
		home, err := os.UserHomeDir()
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Error getting homedir from os to fix ~ in %v", workDir)))
			return
		}
		// Replace ~ with home directory
		workDir = filepath.Join(home, workDir[1:])

		// Convert workDir to absolute path
		absWorkDirPath, err := filepath.Abs(workDir)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Error getting absolute path from %v", workDir)))
			return
		}
		workDir = absWorkDirPath

		clusterCreateInfo["workDir"] = workDir
	}

	// Use the CreateCluster function to create the cluster
	cloud = clusterCreateInfo["cloud"]
	region = clusterCreateInfo["region"]
	instanceType = clusterCreateInfo["instanceType"]
	workDir = clusterCreateInfo["workDir"]
	setup = clusterCreateInfo["setup"]

	// Call CreateCluster with all the validated parameters
	clusterID, err := clusterutil.CreateCluster(cloud, region, instanceType, workDir, setup, storageSizeStr, nodeOSImageID, shortName, stores, numNodes)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to create cluster: %v", err)))
		return
	}

	log.Info(fmt.Sprintf("Cluster created successfully with ID: %s", clusterID))
}
