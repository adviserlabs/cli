from utils.logger import LoggerSingleton
from utils.validate_credentials import validate_credentials
import argparse
import os
import requests
from utils.load_credentials import load_credentials
from private_skypilot.sky import down

def delete(args):
    logger = LoggerSingleton.get_logger()

    # Parse the arguments to get the cluster ID
    parsed_args = parser.parse_args(args)
    cluster_id = parsed_args.id

    # Validate user credentials
    if validate_credentials() != True:
        logger.error("Please log in to delete clusters")
        return
    # Load credentials
    credentials = load_credentials()
    access_token = credentials['accessToken']

    # API endpoint to get cluster details
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    cluster_url = f"{BACKEND_URL}/api/v1/users/clusters/{cluster_id}"
    try:
        response = requests.get(
            cluster_url,
            headers={
                "Authorization": f"Bearer {access_token}"
            }
        )

        if response.status_code != 200:
            logger.error(f"Failed to retrieve cluster details: {response.json()}")
            return
        cluster = response.json()['cluster']
        cluster_name = cluster['name']
        cloud_provider = cluster['cloud']
        region = cluster['region']

    except Exception as e:
        logger.error(f"An error occurred while retrieving cluster details: {str(e)}")
        return

    # Set cloud provider environment variables
    if cloud_provider.lower() == 'aws':
        if not all(key in credentials for key in ('AWS_ACCESS_KEY_ID', 'AWS_SECRET_ACCESS_KEY', 'AWS_SESSION_TOKEN')):
            logger.error("AWS credentials are missing. Please check your credentials.")
            return
        os.environ['AWS_ACCESS_KEY_ID'] = credentials['AWS_ACCESS_KEY_ID']
        os.environ['AWS_SECRET_ACCESS_KEY'] = credentials['AWS_SECRET_ACCESS_KEY']
        os.environ['AWS_SESSION_TOKEN'] = credentials['AWS_SESSION_TOKEN']
        os.environ['AWS_DEFAULT_REGION'] = region
    elif cloud_provider.lower() == 'azure':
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

        # Export to environment
        os.environ['AZURE_TENANT_ID'] = tenant_id
        os.environ['AZURE_CLIENT_ID'] = client_id
        os.environ['AZURE_CLIENT_SECRET'] = client_secret
        os.environ['AZURE_SUBSCRIPTION_ID'] = azure_sub_id
    else:
        logger.error(f"Unsupported cloud provider: {cloud_provider}")
        return

    # Use sky's 'down' function to shut down the cluster
    try:
        down(cluster_name=cluster_name)
        logger.info(f"Cluster {cluster_name} with ID {cluster_id} has been shut down successfully")
    except Exception as e:
        if 'does not exist' not in str(e):
            logger.error(f"Failed to shut down cluster {cluster_name}: {str(e)}")
            return

        # we will continue if "doest not exist" is there, because it means Skypilot does not
        # know about the cluster, so it's OK to delete it from the database
        logger.debug(f"Continuing to DELETE from database due to cluster not existing in backend")

    # Update the cluster status to 'DELETED' via PATCH request
    cluster_status_url = f"{BACKEND_URL}/api/v1/clusters/{cluster_id}/status"
    try:
        response = requests.patch(
            cluster_status_url,
            json={"status": "DELETED"},
            headers={
                "Authorization": f"Bearer {access_token}"
            }
        )

        if response.status_code != 200:
            logger.error(f"Failed to update cluster status: {response.json()}")
            return

        logger.info(f"Cluster {cluster_name} status updated to DELETED")
    except Exception as e:
        logger.error(f"An error occurred while updating cluster status: {str(e)}")
        return


no_cmd_help = (
    "adviser cluster delete --id <CLUSTER_ID>\n"
)
parser = argparse.ArgumentParser(description="Delete a cluster by ID", usage=no_cmd_help)
parser.add_argument("--id", required=True, help="ID of the cluster to delete")

