import argparse
import getpass
import requests
import os
from dotenv import load_dotenv
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from utils.validate_password import validate_password
from utils import azure_storage
import boto3
from utils.logger import LoggerSingleton
from utils.is_valid_directory import is_valid_directory
from azure.identity import DefaultAzureCredential, AzureCliCredential
from azure.storage.blob import BlobServiceClient


def download(args):
    logger = LoggerSingleton.get_logger()
    parser = argparse.ArgumentParser(description="Download output files from S3", usage="adviser job download [-h] job_id [--destination DESTINATION]")
    parser.add_argument("job_id", help="Job ID to download output files from")
    parser.add_argument("--destination", required=False, help="Destination directory to save downloaded files")
    args = parser.parse_args(args)

    destination_dir = args.destination if args.destination else "output" #TODO: set default to user's Output dir
    if not is_valid_directory("", destination_dir):
        # Create a new directory in current directory named destination_dir
        os.makedirs(destination_dir, exist_ok=True)
    
    BACKEND_URL = os.environ.get('BACKEND_URL', 'https://api.adviser.sh')

    # Verify if the job_id is valid
    credentials = load_credentials()
    response = requests.get(f"{BACKEND_URL}/api/v1/users/jobs/{args.job_id}", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })
    if (response.status_code != 200):
        logger.error("Failed to download output files")
        if (response.status_code == 401):
            logger.error("Please log in to download output files")
        return
    job = response.json()
    if (job == None):
        logger.error(f"Job with ID {args.job_id} not found")
        return
    
    if (job['cloud'].lower() == "aws"):
        # select bucket
        bucket_name = f"adviser-{credentials['AWS_ACCESS_KEY_ID'].lower()}-c{job["cluster_id"]}-j{job["id"]}"

        validate_credentials()
        credentials = load_credentials()
        os.environ['AWS_ACCESS_KEY_ID'] = credentials['AWS_ACCESS_KEY_ID']
        os.environ['AWS_SECRET_ACCESS_KEY'] = credentials['AWS_SECRET_ACCESS_KEY']
        os.environ['AWS_SESSION_TOKEN'] = credentials['AWS_SESSION_TOKEN']
        
        s3 = boto3.resource('s3')
        my_bucket = s3.Bucket(bucket_name)
        # download file into current directory
        for s3_object in my_bucket.objects.all():
            # Need to split s3_object.key into path and file name, else it will give error file not found.
            path, filename = os.path.split(s3_object.key)
            local_file_path = os.path.join(destination_dir, filename)
            my_bucket.download_file(s3_object.key, local_file_path)
        logger.info(f"Downloaded output files to {destination_dir}")

    elif (job['cloud'].lower() == "azure"):
        response = requests.get(f"{BACKEND_URL}/api/v1/get-azure-credential",
                        headers={
                            "Authorization": f"Bearer {credentials['accessToken']}"
                        })

        if (response.status_code != 200):
            logger.error(f"Failed to get Azure credentials from the backend")
            if (response.status_code == 401):
                logger.error("Please log in again")
            return
        azure_cred = response.json()

        client_id = azure_cred['azureClientId']
        client_secret = azure_cred['azureClientSecret']
        tenant_id = azure_cred['azureTenantId']
        azure_sub_id = azure_cred['azureSubscriptionId']

        bucket_name = f"adviser-{client_id.lower()}-c{job['cluster_id']}-j{job['id']}"

        # Export to environment
        os.environ['AZURE_TENANT_ID'] = tenant_id
        os.environ['AZURE_CLIENT_ID'] = client_id
        os.environ['AZURE_CLIENT_SECRET'] = client_secret
        os.environ['AZURE_SUBSCRIPTION_ID'] = azure_sub_id
        token_credential = DefaultAzureCredential()
        account_url = f"https://{job['azure_storage_account']}.blob.core.windows.net"
        blob_service_client = BlobServiceClient(account_url=account_url, credential=token_credential)
        azure_storage.download_all_blobs(blob_service_client, bucket_name, destination_dir)
