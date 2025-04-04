from utils.logger import LoggerSingleton
from utils.validate_credentials import validate_credentials
import argparse
from private_skypilot.sky import Task, AWS, Azure, Resources, launch, down
import os
import requests
from utils.load_credentials import load_credentials
from utils.validate_response import validate_response
from utils.cloud_os_lookup import fuzzy_search_os

def create(args):
    logger = LoggerSingleton.get_logger()
    # Parse the arguments to get the cluster ID
    args = parser.parse_args(args)

    if validate_credentials() != True:
        logger.error("Please log in to run a job")
        return

    workdir = args.workdir if args.workdir else "."
    cloud_provider = args.cloud if args.cloud else "aws"
    setup_command = args.setup
    if (setup_command is None and os.path.exists(os.path.join(workdir, "requirements.txt"))):
        setup_command = f"pip install -r requirements.txt"
    elif (setup_command is None):
        logger.info("No setup command or requirements.txt file found. Creating cluster with no special libraries or prerequisites installed.")
        # this should work on Windows, Linux, Mac
        setup_command = f"echo SetupNone"

    instance_type = args.instance_type
    logger.debug(f"Instance type passed in: {instance_type}")

    if (cloud_provider.lower() == "aws"):
        if instance_type == None:
            instance_type = 't2.medium'
        # Use provided region or default to us-west-2
        region = args.region if args.region else 'us-west-2'
        cloud = AWS()
    elif (cloud_provider.lower() == "azure"):
        if instance_type == None:
            instance_type = 'Standard_D2s_v3'
        # Use provided region or default to eastus
        region = args.region if args.region else 'eastus'
        cloud = Azure()
    else:
        logger.error("Sorry. The cloud provider you specified is not yet supported.")
        return

    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    credentials = load_credentials()
    os.environ['AWS_ACCESS_KEY_ID'] = credentials['AWS_ACCESS_KEY_ID']
    os.environ['AWS_SECRET_ACCESS_KEY'] = credentials['AWS_SECRET_ACCESS_KEY']
    os.environ['AWS_SESSION_TOKEN'] = credentials['AWS_SESSION_TOKEN']
    os.environ['AWS_DEFAULT_REGION'] = region

    # Azure login
    if cloud_provider.lower() == "azure":
        response = requests.get(f"{BACKEND_URL}/api/v1/get-azure-credential",
                                headers={
                                    "Authorization": f"Bearer {credentials['accessToken']}"
                                })
        if not validate_response(response):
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

    # Determine image_id early for API request
    image_id = args.image_id
    cloud_os = args.cloud_os

    # Validate that image_id and cloud_os are not both provided
    if image_id and cloud_os:
        logger.error("You cannot specify both --image_id and --cloud_os. Please choose one.")
        return

    # If cloud_os is provided, do a fuzzy search
    if cloud_os:
        logger.info(f"Searching for images matching {cloud_os}...")
        matches = fuzzy_search_os(cloud_os, cloud=cloud_provider)

        if not matches:
            logger.error(f"No OS matching '{cloud_os}' found for {cloud_provider}.")
            return

        if len(matches) > 1:
            print(f"Multiple OS options found for '{cloud_os}':")
            for i, match in enumerate(matches):
                print(f"  {i+1}. {match['description']} (--image_id {match['image_id']})")
            print("Please specify a more precise OS description or use --image_id directly.")
            return

        # Exactly one match found
        image_id = matches[0]["image_id"]
        logger.info(f"Using OS: {matches[0]['description']} (image_id: {image_id})")

    # If neither is provided, use the default
    if not image_id:
        image_id = "ami-075686beab831bb7f"  # Default to Ubuntu 24.04 in AWS us-west-2

    # Send an API request to backend that creates a new cluster
    response = requests.post(f"{BACKEND_URL}/api/v1/clusters", json={
        "cloud": cloud_provider,
        "instanceType": instance_type,
        "region": region,
        "workDir": workdir,
        "setup": setup_command,
        "imageId": image_id,
    }, headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if not validate_response(response):
        return

    if (response.status_code != 200):
        logger.error(f"Failed to create cluster: {response.json()}")
        return
    created_cluster = response.json()["cluster"]

    try:
        task = Task(setup=setup_command, workdir=workdir)
        task.set_resources(
            Resources(cloud=cloud, instance_type=instance_type, region=region, image_id=image_id))
        launch(task, cluster_name=created_cluster['name'])
    except Exception as e:
        logger.error(f"Failed to launch cluster")
        logger.exception(f"Exception found here")
        down(cluster_name=created_cluster["name"])

        # Update the cluster status to 'DELETED' via PATCH request
        cluster_status_url = f"{BACKEND_URL}/api/v1/clusters/{created_cluster['id']}/status"
        response = requests.patch(
            cluster_status_url,
            json={"status": "DELETED"},
            headers={
                "Authorization": f"Bearer {credentials['accessToken']}"
            }
        )

        if response.status_code != 200:
            logger.error(f"Failed to update cluster status: {response.json()}")
            return

        logger.info(f"Cluster {created_cluster['name']} status updated to FAILED")
        return
    logger.info(f"Cluster {created_cluster['name']} with id {created_cluster['id']} created successfully")

    # Update cluster status to READY
    response = requests.patch(f"{BACKEND_URL}/api/v1/clusters/{created_cluster['id']}/status", json={
        "status": "READY"
    }, headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error(f"Failed to update cluster status: {response.json()}")
        return


no_cmd_help = (
    "adviser cluster create [args...]\n"
)
parser = argparse.ArgumentParser(description="Create a cluster on specified cloud", usage=no_cmd_help)
parser.add_argument("--cloud", required=False, help="Cloud provider to create cluster on")
parser.add_argument("--instance_type", required=False, help="Instance type to use. Default AWS: t2.medium. Default Azure: Standard_D2s_v3.")
parser.add_argument("--region", required=False, help="Region to create the cluster in. Common regions: AWS: us-west-2, Azure: eastus, GCP: us-central1")
parser.add_argument("--setup", required=False, help="Setup command to run after the cluster is created")
parser.add_argument("--workdir", required=False, help="Working directory to run setup command")
parser.add_argument("--image_id", required=False, help="Specific image ID (e.g., AMI ID for AWS or a name in GCP)")
parser.add_argument("--cloud_os", required=False, help="OS description to search for (e.g., 'Ubuntu 24.04')")
