package job

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/adviserlabs/cli/golang/utils/cloudutil"
	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/adviserlabs/cli/golang/utils/dirutil"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/spf13/cobra"
)

func newDownloadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "download <job-id>",
		Short: "Download job results",
		Long:  "Download results from a completed job",
		Args:  cobra.ExactArgs(1),
		Run:   download,
	}

	cmd.Flags().String("destination", "output", "Destination directory to save downloaded files")

	return cmd
}

func download(cmd *cobra.Command, args []string) {
	log := logger.GetLogger()

	jobID := args[0]
	destination, _ := cmd.Flags().GetString("destination")

	// Create destination directory if it doesn't exist
	if !dirutil.IsValidDirectory(destination) {
		log.Info(fmt.Sprintf("Creating destination directory: %s", destination))
		err := os.MkdirAll(destination, os.ModePerm)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create destination directory: %v", err)))
			return
		}
	}

	// Check if the destination directory is empty
	isEmpty, err := dirutil.IsDirEmpty(destination)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to read destination directory: %v", err)))
		return
	}
	if !isEmpty {
		log.Error(requestid.FormatError(fmt.Sprintf("Destination directory '%s' on local workstation is not empty. Please set a different destination directory using the --destination flag or clear the existing directory.", destination)))
		return
	}

	// Get backend URL from environment or use default
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Load credentials
	if !config.IsSet(config.AccessToken) {
		log.Error(requestid.FormatError("Please log in to download job files"))
		return
	}

	// Verify if job_id is valid
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/jobs/%s/", backendURL, jobID), nil)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to create request: %v", err)))
		return
	}

	req.Header.Add("Authorization", "Bearer "+config.GetString(config.AccessToken))
	requestid.AddToRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to get job details: %v", err)))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Error(requestid.FormatError("Failed to get job details to download output files."))
		if resp.StatusCode == http.StatusUnauthorized {
			log.Error(requestid.FormatError("You probably need to log in."))
		}
		return
	}

	// Read and parse job details
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to read response: %v", err)))
		return
	}

	var job map[string]any
	err = json.Unmarshal(body, &job)
	if err != nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse job details: %v", err)))
		return
	}

	if job == nil {
		log.Error(requestid.FormatError(fmt.Sprintf("Job with ID %s not found", jobID)))
		return
	}

	// Check which cloud provider was used
	cloudRaw, ok := job["cloud"].(string)
	if !ok {
		log.Error(requestid.FormatError("Could not determine cloud provider for job"))
		return
	}

	// Normalize cloud provider
	cloud := cloudutil.NormalizeCloudProvider(cloudRaw)

	// Handle AWS cloud
	if cloud == "aws" {
		// Validate credentials to ensure AWS keys are available
		if err := config.ValidateCredentials(); err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("failed to validate credentials: %v", err)))
			return
		}

		// Set AWS environment variables
		os.Setenv("AWS_ACCESS_KEY_ID", config.GetString(config.AWSAccessKeyID))
		os.Setenv("AWS_SECRET_ACCESS_KEY", config.GetString(config.AWSSecretAccessKey))
		os.Setenv("AWS_SESSION_TOKEN", config.GetString(config.AWSSessionToken))

		// Download files from S3
		bucketName := fmt.Sprintf("%v", job["bucket_name"])

		log.Debug(fmt.Sprintf("Downloading from AWS S3 bucket: %s", bucketName))

		// Get the region from job details
		jobRegion := fmt.Sprintf("%v", job["region"])
		if jobRegion == "" || jobRegion == "<nil>" {
			jobRegion = "us-west-2" // Fallback to default region
		}

		// Create an AWS session using the job's region
		sess, err := session.NewSession(&aws.Config{
			Region: aws.String(jobRegion),
		})
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create AWS session: %v", err)))
			return
		}

		// Create S3 service client
		svc := s3.New(sess)

		log.Info(fmt.Sprintf("Downloading files from S3 bucket: %s (region: %s) to %s", bucketName, jobRegion, destination))

		// Try to list objects in the bucket, with retry logic for region errors
		var objectNames []string
		err = svc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
			Bucket: aws.String(bucketName),
		}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
			log.Debug(fmt.Sprintf("S3 page contains %d objects", len(page.Contents)))
			for _, obj := range page.Contents {
				// Get the relative path and create directories if needed
				key := *obj.Key

				// Skip files named exactly "Adviser_Output_Directory"
				if filepath.Base(key) == "Adviser_Output_Directory" {
					log.Debug(fmt.Sprintf("Skipping file: %s (exact match 'Adviser_Output_Directory')", key))
					continue
				}

				objectNames = append(objectNames, *obj.Key)

				destPath := fmt.Sprintf("%s/%s", destination, key)

				// Create parent directories if they don't exist
				dir := destPath[:strings.LastIndex(destPath, "/")]
				if dir != "" {
					if err := os.MkdirAll(dir, 0755); err != nil {
						log.Error(requestid.FormatError(fmt.Sprintf("Failed to create directory %s: %v", dir, err)))
						continue
					}
				}

				// Create a new file for downloading
				file, err := os.Create(destPath)
				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create file %s: %v", destPath, err)))
					continue
				}

				// Download the S3 object content to the file
				result, err := svc.GetObject(&s3.GetObjectInput{
					Bucket: aws.String(bucketName),
					Key:    aws.String(key),
				})

				// If object retrieval fails, log and continue with next object
				if err != nil {
					file.Close()
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to download %s: %v", key, err)))
					continue
				}

				// Copy the S3 object content to the local file
				_, err = io.Copy(file, result.Body)
				result.Body.Close()
				file.Close()

				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to save %s: %v", key, err)))
					continue
				}

				log.Debug(fmt.Sprintf("Downloaded: %s", key))
			}
			return true // Continue pagination
		})

		// Debug output to show what was found in the bucket
		log.Debug(fmt.Sprintf("S3 bucket scan complete. Found %d total objects: %v", len(objectNames), objectNames))
		if len(objectNames) == 0 {
			log.Warning(requestid.FormatWarning("No objects found in S3 bucket - the bucket appears to be empty"))
		}

		// Check for BucketRegionError and retry with correct region
		if err != nil {
			errStr := err.Error()

			// Look for BucketRegionError pattern: "bucket is in 'region' region"
			bucketRegionPattern := regexp.MustCompile(`bucket is in '([^']+)' region`)
			matches := bucketRegionPattern.FindStringSubmatch(errStr)

			if len(matches) >= 2 && strings.Contains(errStr, "BucketRegionError") {
				correctRegion := matches[1]
				log.Warning(requestid.FormatWarning(fmt.Sprintf("Job region '%s' was incorrect. Bucket is actually in '%s' region. Retrying with correct region.", jobRegion, correctRegion)))

				// Create new session with correct region
				retrySession, retryErr := session.NewSession(&aws.Config{
					Region: aws.String(correctRegion),
				})
				if retryErr != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to create AWS session with correct region %s: %v", correctRegion, retryErr)))
					return
				}

				// Create new S3 service client with correct region
				retrySvc := s3.New(retrySession)

				// Retry the operation
				var retryTotalObjects int
				var retryObjectNames []string
				err = retrySvc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
					Bucket: aws.String(bucketName),
				}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
					log.Debug(fmt.Sprintf("S3 retry page contains %d objects", len(page.Contents)))
					for _, obj := range page.Contents {
						retryTotalObjects++
						retryObjectNames = append(retryObjectNames, *obj.Key)
						// Get the relative path and create directories if needed
						key := *obj.Key
						destPath := fmt.Sprintf("%s/%s", destination, key)

						// Create parent directories if they don't exist
						dir := destPath[:strings.LastIndex(destPath, "/")]
						if dir != "" {
							if err := os.MkdirAll(dir, 0755); err != nil {
								log.Error(requestid.FormatError(fmt.Sprintf("Failed to create directory %s: %v", dir, err)))
								continue
							}
						}

						// Create a new file for downloading
						file, err := os.Create(destPath)
						if err != nil {
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to create file %s: %v", destPath, err)))
							continue
						}

						// Download the S3 object content to the file
						result, err := retrySvc.GetObject(&s3.GetObjectInput{
							Bucket: aws.String(bucketName),
							Key:    aws.String(key),
						})

						// If object retrieval fails, log and continue with next object
						if err != nil {
							file.Close()
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to download %s: %v", key, err)))
							continue
						}

						// Copy the S3 object content to the local file
						_, err = io.Copy(file, result.Body)
						result.Body.Close()
						file.Close()

						if err != nil {
							log.Error(requestid.FormatError(fmt.Sprintf("Failed to save %s: %v", key, err)))
							continue
						}

						log.Debug(fmt.Sprintf("Downloaded: %s", key))
					}
					return true // Continue pagination
				})

				// Debug output for retry operation
				log.Debug(fmt.Sprintf("S3 retry bucket scan complete. Found %d total objects: %v", retryTotalObjects, retryObjectNames))
				if retryTotalObjects == 0 {
					log.Warning(requestid.FormatWarning("No objects found in S3 bucket during retry - the bucket appears to be empty"))
				}

				if err != nil {
					log.Error(requestid.FormatError(fmt.Sprintf("Failed to list objects in bucket %s even with correct region %s: %v", bucketName, correctRegion, err)))
					return
				}
			} else {
				log.Error(requestid.FormatError(fmt.Sprintf("Failed to list objects in bucket %s: %v", bucketName, err)))
				return
			}
		}

		if len(objectNames) > 0 {
			log.Info(fmt.Sprintf("Received %d objects from AWS storage to local directory '%s'.", len(objectNames), destination))
		} else {
			log.Info(fmt.Sprintf("No files to download from S3 bucket %s - bucket is empty", bucketName))
		}
	} else if cloud == "azure" {
		// Get Azure credentials from backend
		azureReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/get-azure-credential/", backendURL), nil)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create Azure credentials request: %v", err)))
			return
		}

		azureReq.Header.Add("Authorization", "Bearer "+config.GetString(config.AccessToken))
		requestid.AddToRequest(azureReq)

		azureResp, err := client.Do(azureReq)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to get Azure credentials: %v", err)))
			return
		}
		defer azureResp.Body.Close()

		if azureResp.StatusCode != http.StatusOK {
			log.Error(requestid.FormatError("Failed to get Azure credentials from the backend"))
			if azureResp.StatusCode == http.StatusUnauthorized {
				log.Error(requestid.FormatError("Please log in again"))
			}
			return
		}

		azureBody, err := io.ReadAll(azureResp.Body)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to read Azure credentials response: %v", err)))
			return
		}

		var azureCred map[string]any
		err = json.Unmarshal(azureBody, &azureCred)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to parse Azure credentials: %v", err)))
			return
		}

		// Set Azure environment variables
		tenantID := fmt.Sprintf("%v", azureCred["azureTenantId"])
		clientID := fmt.Sprintf("%v", azureCred["azureClientId"])
		clientSecret := fmt.Sprintf("%v", azureCred["azureClientSecret"])
		subscriptionID := fmt.Sprintf("%v", azureCred["azureSubscriptionId"])

		os.Setenv("AZURE_TENANT_ID", tenantID)
		os.Setenv("AZURE_CLIENT_ID", clientID)
		os.Setenv("AZURE_CLIENT_SECRET", clientSecret)
		os.Setenv("AZURE_SUBSCRIPTION_ID", subscriptionID)

		storageAccount := fmt.Sprintf("%v", job["azure_storage_account"])
		bucketName := fmt.Sprintf("%v", job["bucket_name"])
		log.Debug(fmt.Sprintf("Downloading %s from Azure storage account: %s", bucketName, storageAccount))
		accountURL := fmt.Sprintf("https://%v.blob.core.windows.net", storageAccount)

		// Create a new service client with token credential
		credential, err := azidentity.NewDefaultAzureCredential(nil)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create Azure credential: %v", err)))

			// Debug log Azure credentials on failure
			log.Debug(fmt.Sprintf("Azure credentials used for failed credential creation:"))
			log.Debug(fmt.Sprintf("  AZURE_TENANT_ID: %s", tenantID))
			log.Debug(fmt.Sprintf("  AZURE_CLIENT_ID: %s", clientID))
			log.Debug(fmt.Sprintf("  AZURE_CLIENT_SECRET: %s", maskAzureSecret(clientSecret)))
			log.Debug(fmt.Sprintf("  AZURE_SUBSCRIPTION_ID: %s", subscriptionID))

			return
		}

		client, err := azblob.NewClient(accountURL, credential, nil)
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create Azure blob client: %v", err)))

			// Debug log Azure credentials on failure
			log.Debug(fmt.Sprintf("Azure credentials used for failed blob client creation:"))
			log.Debug(fmt.Sprintf("  AZURE_TENANT_ID: %s", tenantID))
			log.Debug(fmt.Sprintf("  AZURE_CLIENT_ID: %s", clientID))
			log.Debug(fmt.Sprintf("  AZURE_CLIENT_SECRET: %s", maskAzureSecret(clientSecret)))
			log.Debug(fmt.Sprintf("  AZURE_SUBSCRIPTION_ID: %s", subscriptionID))
			log.Debug(fmt.Sprintf("  Account URL: %s", accountURL))

			return
		}

		totalObjects := downloadAllBlobs(client, bucketName, destination)
		if totalObjects > 0 {
			log.Info(fmt.Sprintf("Received %d objects from Azure storage to local directory '%s'.", totalObjects, destination))
		}

	} else {
		log.Error(requestid.FormatError(fmt.Sprintf("Unsupported cloud provider: %s", cloud)))
		return
	}
}
