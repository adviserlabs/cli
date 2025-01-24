from utils.logger import LoggerSingleton
from utils.validate_credentials import validate_credentials
from private_skypilot.sky.utils import log_utils
import argparse
import os
import requests
from utils.load_credentials import load_credentials

def list(args):
    logger = LoggerSingleton.get_logger()

    # Parse the arguments if any, though for listing clusters, not many arguments are needed
    no_cmd_help = (
        "adviser cluster list [--include-all]\n"
    )
    parser = argparse.ArgumentParser(description="List clusters", usage=no_cmd_help)
    parser.add_argument('--include-all', action='store_true', help='Include deleted or unavailable clusters')
    parsed_args = parser.parse_args(args)

    # Validate user credentials
    if validate_credentials() != True:
        logger.error("Please log in to list clusters")
        return
    # Load credentials
    credentials = load_credentials()
    access_token = credentials['accessToken']

    # API endpoint to list clusters
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    list_clusters_url = f"{BACKEND_URL}/api/v1/users/clusters"

    # Fetch the clusters from backend
    try:
        response = requests.get(
            list_clusters_url,
            headers={
                "Authorization": f"Bearer {access_token}"
            }
        )

        if response.status_code == 200:
            clusters = response.json()
            #logger.debug(f"Got clusters={clusters}")

            if not clusters:
                logger.info("No clusters found.")
                return
            
            # Create table for clusters
            field_names = ["ID", "CLUSTER NAME", "STATUS", "CLOUD", "INSTANCE_TYPE"]
            table = log_utils.create_table(field_names)

            # Populate the table
            for cluster in clusters:
                if parsed_args.include_all or (cluster['status'] != "DELETED" and cluster['status'] != "FAILED"):
                    table.add_row([cluster['id'], cluster['name'], cluster['status'], cluster['cloud'], cluster['instance_type']])

            if table.get_string() == "":
                logger.info("All clusters are deleted, failed, or otherwise not available. To see them, pass --include-all argument.")
            else:
                print(table)
        else:
            logger.error(f"Failed to retrieve clusters: {response.json()}")

    except Exception as e:
        logger.error(f"An error occurred: {str(e)}")
