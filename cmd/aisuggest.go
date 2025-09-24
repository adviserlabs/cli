package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

// InfraRecommendationRequest represents the request body for the infraRecommendation API
type InfraRecommendationRequest struct {
	Libraries   string `json:"libraries"`
	WorkdirSize int64  `json:"workdir_size"`
	DatasetSize int64  `json:"dataset_size"`
	CodeSize    int64  `json:"code_size"`
	CPUEst      int    `json:"CPU_est"`
	GPUEst      int    `json:"GPU_est"`
	RAMEst      int    `json:"RAM_est"`
	NETEst      int    `json:"NET_est"`
	StorageEst  int    `json:"storage_est"`
	Location    string `json:"location"`
	Cloud       string `json:"cloud"`
	MinTime     string `json:"min_time,omitempty"`
	MaxTime     string `json:"max_time,omitempty"`
	MinCost     string `json:"min_cost,omitempty"`
	MaxCost     string `json:"max_cost,omitempty"`
	GPU         *int   `json:"gpu,omitempty"`
	CPU         *int   `json:"cpu,omitempty"`
	RAM         *int   `json:"ram,omitempty"`
}

// InfraRecommendationResponse represents the response from the infraRecommendation API
type InfraRecommendationResponse struct {
	Cloud         string `json:"cloud"`
	Region        string `json:"region"`
	InstanceType  string `json:"instance_type"`
	InstanceCount int    `json:"instance_count"`
	StorageType   string `json:"storage_type"`
	StorageSize   string `json:"storage_size"`
}

// analyzeWorkdir calculates the size of the workdir, detects datasets, and identifies libraries in the code
// Returns:
// - workdirSize: total size of the workdir in bytes
// - datasetSize: total size of files >100KB in bytes
// - codeSize: total size of code files in bytes
// - libraries: comma-separated list of detected libraries
func analyzeWorkdir(workDir string) (int64, int64, int64, string, error) {
	var workdirSize, datasetSize, codeSize int64
	librariesMap := make(map[string]bool)

	// Expand tilde to home directory if present
	if strings.HasPrefix(workDir, "~") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return 0, 0, 0, "", fmt.Errorf("failed to get home directory: %v", err)
		}
		workDir = filepath.Join(homeDir, workDir[1:])
	}

	// Get absolute path if possible (resolves "." to absolute path)
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("failed to get absolute path: %v", err)
	}
	workDir = absWorkDir

	// Common library import patterns for different languages
	libraryPatterns := map[string]*regexp.Regexp{
		// Python
		"python": regexp.MustCompile(`(?:from|import)\s+([\w\.]+)`),
		// JavaScript/TypeScript
		"js": regexp.MustCompile(`(?:import|require)\s+(?:.*?from\s+)?['"]([^'"]+)['"]`),
		// Go
		"go": regexp.MustCompile(`import\s+(?:\([^)]*\)|[".]?([^\s"]+)[".]?)`),
		// Java/Scala
		"java": regexp.MustCompile(`import\s+([\w\.]+)`),
		// R
		"r": regexp.MustCompile(`library\(\s*["']?([^)"']+)["']?\s*\)`),
		// Julia
		"julia": regexp.MustCompile(`using\s+([\w\.]+)`),
	}

	// Standard libraries to exclude (partial list, can be expanded)
	standardLibs := map[string]bool{
		// Python standard libs
		"os": true, "sys": true, "math": true, "random": true, "datetime": true, "time": true,
		"json": true, "csv": true, "collections": true, "re": true, "pathlib": true,
		// JS standard libs
		"fs": true, "path": true, "http": true, "url": true, "util": true, "stream": true,
		// Go standard libs
		"fmt": true, "io": true, "net": true, "strings": true,
		"strconv": true, "encoding/json": true, "bytes": true, "context": true,
	}

	err = filepath.WalkDir(workDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip .git directory and hidden files
		if d.IsDir() && (d.Name() == ".git" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}

		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}

			fileSize := info.Size()
			workdirSize += fileSize

			// Files larger than 100KB are considered datasets
			if fileSize > 100*1024 {
				datasetSize += fileSize
			} else {
				ext := strings.ToLower(filepath.Ext(path))

				// Check for code files and detect libraries
				isCodeFile := false
				var pattern *regexp.Regexp

				switch ext {
				case ".py":
					pattern = libraryPatterns["python"]
					isCodeFile = true
				case ".js", ".ts", ".jsx", ".tsx":
					pattern = libraryPatterns["js"]
					isCodeFile = true
				case ".go":
					pattern = libraryPatterns["go"]
					isCodeFile = true
				case ".java", ".scala":
					pattern = libraryPatterns["java"]
					isCodeFile = true
				case ".r":
					pattern = libraryPatterns["r"]
					isCodeFile = true
				case ".jl":
					pattern = libraryPatterns["julia"]
					isCodeFile = true
				}

				if isCodeFile {
					codeSize += fileSize

					// Read file and extract libraries
					content, err := os.ReadFile(path)
					if err == nil {
						matches := pattern.FindAllStringSubmatch(string(content), -1)
						for _, match := range matches {
							if len(match) > 1 {
								// Extract the library name (first part before dots)
								libName := strings.Split(match[1], ".")[0]
								// Skip standard libraries and empty strings
								if libName != "" && !standardLibs[libName] {
									librariesMap[libName] = true
								}
							}
						}
					}
				}
			}
		}

		return nil
	})

	// Convert library map to comma-separated string (maximum 20 libraries)
	var libraries []string
	for lib := range librariesMap {
		libraries = append(libraries, lib)
		if len(libraries) >= 20 {
			break
		}
	}

	return workdirSize, datasetSize, codeSize, strings.Join(libraries, ","), err
}

// parseCostValue validates that cost input contains at least some digits and passes it through
func parseCostValue(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	// Basic sanity check: must contain at least one digit
	hasDigit := false
	for _, char := range input {
		if char >= '0' && char <= '9' {
			hasDigit = true
			break
		}
	}

	if !hasDigit {
		return "", fmt.Errorf("invalid cost format '%s': must contain at least one digit", input)
	}

	// Pass through whatever the user typed
	return input, nil
}

// generateRunCommand creates a sample 'adviser run' command based on the recommendation
func generateRunCommand(recommendation InfraRecommendationResponse) string {
	cmd := "adviser run"

	// Add cloud provider
	if recommendation.Cloud != "" {
		cmd += fmt.Sprintf(" --cloud %s", recommendation.Cloud)
	}

	// Add region
	if recommendation.Region != "" {
		cmd += fmt.Sprintf(" --region %s", recommendation.Region)
	}

	// Add instance type
	if recommendation.InstanceType != "" {
		cmd += fmt.Sprintf(" --instance-type %s", recommendation.InstanceType)
	}

	// Add instance count (if more than 1)
	if recommendation.InstanceCount > 1 {
		cmd += fmt.Sprintf(" --instance-count %d", recommendation.InstanceCount)
	}

	// Add storage type
	if recommendation.StorageType != "" {
		cmd += fmt.Sprintf(" --storage-type %s", recommendation.StorageType)
	}

	// Add storage size
	if recommendation.StorageSize != "" {
		cmd += fmt.Sprintf(" --storage-size %s", recommendation.StorageSize)
	}

	return cmd
}

func NewAISuggestCmd() *cobra.Command {
	log := logger.GetLogger()

	aiSuggestCmd := &cobra.Command{
		Use:   "aisuggest",
		Short: "Suggest infrastructure based on workdir analysis",
		Long: "Analyze the workdir and suggest appropriate infrastructure for running tasks. " +
			"You can specify a preferred cloud provider using the --cloud flag (aws, azure, gcp).",
		Hidden: true,
		Run: func(cmd *cobra.Command, args []string) {
			// Get values from flags
			workDir, _ := cmd.Flags().GetString("workdir")
			cpuEst, _ := cmd.Flags().GetInt("cpu-est")
			gpuEst, _ := cmd.Flags().GetInt("gpu-est")
			ramEst, _ := cmd.Flags().GetInt("ram-est")
			netEst, _ := cmd.Flags().GetInt("net-est")
			storageEst, _ := cmd.Flags().GetInt("storage-est")
			location, _ := cmd.Flags().GetString("location")
			cloud, _ := cmd.Flags().GetString("cloud")
			libraries, _ := cmd.Flags().GetString("libraries")
			minTime, _ := cmd.Flags().GetString("min-time")
			maxTime, _ := cmd.Flags().GetString("max-time")
			minCostRaw, _ := cmd.Flags().GetString("min-cost")
			maxCostRaw, _ := cmd.Flags().GetString("max-cost")
			gpu, _ := cmd.Flags().GetInt("gpu")
			cpu, _ := cmd.Flags().GetInt("cpu")
			ram, _ := cmd.Flags().GetInt("ram")

			// Set defaults
			if workDir == "" {
				workDir = "."
			}

			if cpuEst < 0 || cpuEst > 100 {
				cpuEst = 5
			}

			if gpuEst < 0 || gpuEst > 100 {
				gpuEst = 5
			}

			if ramEst < 0 || ramEst > 100 {
				ramEst = 5
			}

			if netEst < 0 || netEst > 100 {
				netEst = 5
			}

			if storageEst < 0 || storageEst > 100 {
				storageEst = 5
			}

			// Parse and validate cost parameters
			var minCost, maxCost string
			var err error
			if minCostRaw != "" {
				minCost, err = parseCostValue(minCostRaw)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid min-cost: %v", err)))
					return
				}
			}
			if maxCostRaw != "" {
				maxCost, err = parseCostValue(maxCostRaw)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Invalid max-cost: %v", err)))
					return
				}
			}

			// middle of the USA is a good compromise
			if location == "" {
				location = "Austin"
			}

			// Normalize cloud provider using the utility function
			cloud = cloudutil.NormalizeCloudProvider(cloud)

			// Analyze workdir to get sizes and detect libraries
			workdirSize, datasetSize, codeSize, detectedLibraries, err := analyzeWorkdir(workDir)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to analyze workdir: %v", err)))
				return
			}

			log.Info(fmt.Sprintf("Workdir analysis complete:"))
			log.Info(fmt.Sprintf("- Workdir size: %d KB", workdirSize/1024))
			log.Info(fmt.Sprintf("- Dataset size: %d KB", datasetSize/1024))
			log.Info(fmt.Sprintf("- Code size: %d KB", codeSize/1024))
			log.Info(fmt.Sprintf("- Detected libraries: %s", detectedLibraries))

			if minTime != "" {
				log.Info(fmt.Sprintf("- Min time: %s", minTime))
			}
			if maxTime != "" {
				log.Info(fmt.Sprintf("- Max time: %s", maxTime))
			}
			if minCost != "" || maxCost != "" {
				costRange := ""
				if minCost != "" && maxCost != "" {
					costRange = fmt.Sprintf("%s-%s", minCost, maxCost)
				} else if minCost != "" {
					costRange = fmt.Sprintf("min %s", minCost)
				} else if maxCost != "" {
					costRange = fmt.Sprintf("max %s", maxCost)
				}
				log.Info(fmt.Sprintf("- Cost range: %s", costRange))
			}
			if gpu > 0 {
				log.Info(fmt.Sprintf("- Required GPUs: %d", gpu))
			}
			if cpu > 0 {
				log.Info(fmt.Sprintf("- Required CPUs: %d", cpu))
			}
			if ram > 0 {
				log.Info(fmt.Sprintf("- Required RAM: %d GB", ram))
			}

			// Combine detected libraries with user-provided libraries
			finalLibraries := detectedLibraries
			if libraries != "" {
				if finalLibraries != "" {
					finalLibraries += ","
				}
				finalLibraries += libraries
			}

			// Make API call to infraRecommendation endpoint
			request := InfraRecommendationRequest{
				Libraries:   finalLibraries,
				WorkdirSize: workdirSize,
				DatasetSize: datasetSize,
				CodeSize:    codeSize,
				CPUEst:      cpuEst,
				GPUEst:      gpuEst,
				RAMEst:      ramEst,
				NETEst:      netEst,
				StorageEst:  storageEst,
				Location:    location,
				Cloud:       cloud,
				MinTime:     minTime,
				MaxTime:     maxTime,
			}

			// Only include cost parameters if user provided values
			if cmd.Flags().Changed("min-cost") && minCost != "" {
				request.MinCost = minCost
			}
			if cmd.Flags().Changed("max-cost") && maxCost != "" {
				request.MaxCost = maxCost
			}

			// Only include resource parameters if user provided them
			if cmd.Flags().Changed("gpu") {
				request.GPU = &gpu
			}
			if cmd.Flags().Changed("cpu") {
				request.CPU = &cpu
			}
			if cmd.Flags().Changed("ram") {
				request.RAM = &ram
			}

			log.Info("Calling AIML API to get infrastructure recommendations...")

			// Convert request to JSON
			requestBody, err := json.Marshal(request)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to marshal request: %v", err)))
				return
			}

			// log.Debug(fmt.Sprintf("Request: %s", requestBody))

			// Create HTTP request
			aimlURL := os.Getenv("AIML_URL")
			if aimlURL == "" {
				aimlURL = "https://aiml.prod.adviser.sh"
			}
			aimlURL = aimlURL + "/v1/infraRecommendation"

			req, err := http.NewRequest("POST", aimlURL, bytes.NewBuffer(requestBody))
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to create HTTP request: %v", err)))
				return
			}

			// Set headers
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json")
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.GetString(config.AccessToken)))

			// Send request
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to send request: %v", err)))
				return
			}
			defer resp.Body.Close()

			// Check response status
			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				log.Error(requestid.FormatError(fmt.Sprintf("API request failed with status %d: %s", resp.StatusCode, string(body))))
				return
			}

			// Parse response
			var recommendation InfraRecommendationResponse
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to read response body: %v", err)))
				return
			}

			err = json.Unmarshal(body, &recommendation)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse response: %v", err)))
				return
			}

			// log.Debug(fmt.Sprintf("Resp: %s", recommendation))

			log.Info("Successfully received infrastructure recommendation:")
			log.Info(fmt.Sprintf("- Cloud: %s", recommendation.Cloud))
			log.Info(fmt.Sprintf("- Region: %s", recommendation.Region))
			log.Info(fmt.Sprintf("- Instance Type: %s", recommendation.InstanceType))
			log.Info(fmt.Sprintf("- Instance Count: %d", recommendation.InstanceCount))
			log.Info(fmt.Sprintf("- Storage Type: %s", recommendation.StorageType))
			log.Info(fmt.Sprintf("- Storage Size: %s", recommendation.StorageSize))

			// Generate sample adviser run command based on the API response
			runCmd := generateRunCommand(recommendation)

			// Display the command
			fmt.Println("\nBased on the workdir analysis, here's a suggested command to run your job:")
			fmt.Println(runCmd + " <your_command>")
			fmt.Println("\nReplace <your_command> with the actual command you want to run.")
		},
	}

	// Add flags
	aiSuggestCmd.Flags().String("workdir", "", "Working directory to analyze")
	aiSuggestCmd.Flags().Int("cpu-est", 5, "CPU intensity estimate (0-100)")
	aiSuggestCmd.Flags().Int("gpu-est", 5, "GPU intensity estimate (0-100)")
	aiSuggestCmd.Flags().Int("ram-est", 5, "RAM intensity estimate (0-100)")
	aiSuggestCmd.Flags().Int("net-est", 5, "Network intensity estimate (0-100)")
	aiSuggestCmd.Flags().Int("storage-est", 5, "Storage intensity estimate (0-100)")
	aiSuggestCmd.Flags().String("location", "Austin", "Preferred location")
	aiSuggestCmd.Flags().String("cloud", "aws", "Cloud provider (AWS, Azure, GCP)")
	aiSuggestCmd.Flags().String("libraries", "", "Comma-separated list of additional libraries")
	aiSuggestCmd.Flags().String("min-time", "", "Minimum time estimate (e.g. '3d 8h 30m')")
	aiSuggestCmd.Flags().String("max-time", "", "Maximum time estimate (e.g. '3d 8h 30m')")
	aiSuggestCmd.Flags().String("min-cost", "", "Minimum cost estimate (e.g. '100', '$100/hr', '0.50/min')")
	aiSuggestCmd.Flags().String("max-cost", "", "Maximum cost estimate (e.g. '500', '$500/hr', '2.00/min')")
	aiSuggestCmd.Flags().Int("gpu", 0, "Get instance with N GPUs")
	aiSuggestCmd.Flags().Int("cpu", 0, "Get instance type with N CPUs")
	aiSuggestCmd.Flags().Int("ram", 0, "Instance with N GB RAM")

	return aiSuggestCmd
}
