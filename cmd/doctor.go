package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

type TestResult struct {
	Test    string
	Status  string
	Details string
	Timeout time.Duration
}

func NewCliDoctorCmd() *cobra.Command {
	log := logger.GetLogger()

	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Test basic CLI functionality and connectivity",
		Long:  "Runs diagnostic tests to verify DNS resolution and API endpoint connectivity with progressive timeout retries",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running cli doctor command")

			_ = godotenv.Load()
			acpURL := os.Getenv("ACP_URL")
			aimlURL := os.Getenv("AIML_URL")

			// TODO: if these weren't found in ENV reporte as INFO
			if acpURL == "" {
				acpURL = "https://acp.prod.adviser.sh"
			}
			if aimlURL == "" {
				aimlURL = "https://aiml.prod.adviser.sh"
			}

			var results []TestResult

			// Environment Variable Tests
			fmt.Println(" - Checking Environment Variables...")
			results = append(results, testEnvironmentVariable("ACP_URL", "https://acp.prod.adviser.sh"))
			results = append(results, testEnvironmentVariable("AIML_URL", "https://aiml.prod.adviser.sh"))
			fmt.Println()

			// DNS Resolution Tests
			fmt.Println(" - Testing DNS Resolution...")
			results = append(results, testDNSResolution("ACP_URL", acpURL))
			results = append(results, testDNSResolution("AIML_URL", aimlURL))
			fmt.Println()

			// API Endpoint Tests with Progressive Timeouts
			fmt.Println(" - Testing API Endpoints...")
			timeouts := []time.Duration{1 * time.Second, 2 * time.Second, 5 * time.Second, 10 * time.Second, 15 * time.Second}

			docsEndpoint := acpURL + "/api/docs/"
			healthEndpoint := acpURL + "/api/health/"

			results = append(results, testEndpointWithTimeouts("ACP Docs", docsEndpoint, timeouts)...)
			results = append(results, testEndpointWithTimeouts("ACP Health", healthEndpoint, timeouts)...)

			// Summary Report
			fmt.Println()
			printSummaryReport(results)
		},
	}

	return doctorCmd
}

func testEnvironmentVariable(envVar, defaultValue string) TestResult {
	fmt.Printf("  - %s... ", envVar)

	value := os.Getenv(envVar)
	if value == "" {
		fmt.Printf("NOT SET (using default: %s)\n", defaultValue)
		return TestResult{
			Test:    fmt.Sprintf("Environment Variable - %s", envVar),
			Status:  "SUCCESS",
			Details: fmt.Sprintf("Not set, using default: %s", defaultValue),
		}
	}

	fmt.Printf("SET (%s)\n", value)
	return TestResult{
		Test:    fmt.Sprintf("Environment Variable - %s", envVar),
		Status:  "SUCCESS",
		Details: fmt.Sprintf("Set to: %s", value),
	}
}

func testDNSResolution(label, url string) TestResult {
	// Extract hostname from URL
	hostname := strings.TrimPrefix(url, "https://")
	hostname = strings.TrimPrefix(hostname, "http://")
	hostname = strings.Split(hostname, "/")[0]

	fmt.Printf("  Testing %s (%s)... ", label, hostname)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	addrs, err := net.DefaultResolver.LookupHost(ctx, hostname)
	if err != nil {
		fmt.Printf("FAILED\n")
		return TestResult{
			Test:    fmt.Sprintf("DNS Resolution - %s", label),
			Status:  "FAILED",
			Details: err.Error(),
		}
	}

	fmt.Printf("SUCCESS (%s)\n", strings.Join(addrs, ", "))
	return TestResult{
		Test:    fmt.Sprintf("DNS Resolution - %s", label),
		Status:  "SUCCESS",
		Details: fmt.Sprintf("Resolved to: %s", strings.Join(addrs, ", ")),
	}
}

func testEndpointWithTimeouts(label, endpoint string, timeouts []time.Duration) []TestResult {
	var results []TestResult

	fmt.Printf("  - Testing %s (%s)...\n", label, endpoint)

	for _, timeout := range timeouts {
		fmt.Printf("    - Timeout %v... ", timeout)

		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
		if err != nil {
			cancel()
			fmt.Printf(" ! FAILED (request creation error)\n")
			results = append(results, TestResult{
				Test:    fmt.Sprintf("%s (%v timeout)", label, timeout),
				Status:  "FAILED",
				Details: fmt.Sprintf("Request creation error: %v", err),
				Timeout: timeout,
			})
			continue
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		cancel()

		if err != nil {
			fmt.Printf(" ! FAILED\n")
			results = append(results, TestResult{
				Test:    fmt.Sprintf("%s (%v timeout)", label, timeout),
				Status:  "FAILED",
				Details: err.Error(),
				Timeout: timeout,
			})
			continue
		}

		resp.Body.Close()
		fmt.Printf(" + SUCCESS (HTTP %d)\n", resp.StatusCode)
		results = append(results, TestResult{
			Test:    fmt.Sprintf("%s (%v timeout)", label, timeout),
			Status:  "SUCCESS",
			Details: fmt.Sprintf("HTTP %d", resp.StatusCode),
			Timeout: timeout,
		})
		// If successful, break out of timeout loop
		break
	}

	return results
}

func printSummaryReport(results []TestResult) {
	fmt.Println("Adviser CLI Doctor Results")
	fmt.Println("==========================")

	successCount := 0
	failCount := 0

	for _, result := range results {
		status := "PASS"
		if result.Status == "FAILED" {
			status = "FAIL"
			failCount++
		} else {
			successCount++
		}

		timeoutInfo := ""
		if result.Timeout > 0 {
			timeoutInfo = fmt.Sprintf(" [%v]", result.Timeout)
		}

		fmt.Printf("[%s] %s%s - %s\n", status, result.Test, timeoutInfo, result.Details)
	}

	fmt.Println()
	fmt.Printf("Total: %d tests, %d passed, %d failed\n", len(results), successCount, failCount)

	if failCount == 0 {
		fmt.Println(" + All tests passed! CLI connectivity is healthy.")
	} else {
		fmt.Printf(" ! %d test(s) failed. Check network connectivity and endpoint availability.\n", failCount)
	}
}
