package job

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/adviserlabs/cli/pkg/cloudutil"
	"github.com/adviserlabs/cli/pkg/config"
	"github.com/adviserlabs/cli/pkg/dirutil"
	"github.com/adviserlabs/cli/pkg/logger"
	"github.com/adviserlabs/cli/pkg/requestid"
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

	cmd.Flags().String("destination", "adviser_output", "Destination directory to save downloaded files")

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
		bucketName := fmt.Sprintf("%v", job["cluster_name"])

		log.Debug(fmt.Sprintf("Downloading from AWS S3 bucket: %s", bucketName))

		sess, err := session.NewSession(&aws.Config{Region: aws.String("us-east-2")})
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create AWS session: %v", err)))
			return
		}

		s3Client := s3.New(sess)

		location, err := s3Client.GetBucketLocation(&s3.GetBucketLocationInput{Bucket: aws.String(bucketName)})
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to get bucket location: %v", err)))
			return
		}

		// The AWS SDK returns nil when region is us-east-1
		bucketRegion := "us-east-1"
		if location.LocationConstraint != nil && *location.LocationConstraint != "" {
			bucketRegion = *location.LocationConstraint
			log.Debug(fmt.Sprintf("Found bucket %s in region %s", bucketName, bucketRegion))
		}

		sess, err = session.NewSession(&aws.Config{Region: aws.String(bucketRegion)})
		if err != nil {
			log.Error(requestid.FormatError(fmt.Sprintf("Failed to create AWS session for region %s: %v", bucketRegion, err)))
			return
		}

		s3Client = s3.New(sess)

		log.Info(fmt.Sprintf("Downloading files from S3 bucket %s to %s", bucketName, destination))

		// Try to list objects in the bucket, with retry logic for region errors
		var objectNames []string
		err = s3Client.ListObjectsV2Pages(&s3.ListObjectsV2Input{Bucket: aws.String(bucketName)}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
			log.Debug(fmt.Sprintf("S3 page contains %d objects", len(page.Contents)))
			for _, obj := range page.Contents {
				// Get the relative path and create directories if needed
				key := *obj.Key

				// Only get results from current job, skip directories
				if !strings.HasPrefix(key, jobID) || strings.HasSuffix(key, "/") {
					continue
				}

				objectNames = append(objectNames, key)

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
				result, err := s3Client.GetObject(&s3.GetObjectInput{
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
		log.Debug(fmt.Sprintf("S3 bucket scan complete. Downloaded (%d) total objects: %v", len(objectNames), objectNames))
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
			log.Debug("Azure credentials used for failed credential creation:")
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
			log.Debug("Azure credentials used for failed blob client creation:")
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
