from utils.logger import LoggerSingleton
from utils.validate_credentials import validate_credentials
import argparse
from private_skypilot.sky import Task, AWS, Azure, Resources, launch, down
import os
import requests
from utils.load_credentials import load_credentials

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
        region = 'us-west-2'          # TODO: add a flag --region
        cloud = AWS()
    elif (cloud_provider.lower() == "azure"):
        if instance_type == None:
            instance_type = 'Standard_D2s_v3'
        region = 'eastus'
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

    # Get payment methods
    response = requests.get(f"{BACKEND_URL}/api/v1/payment/org", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })
    if (response.status_code != 200):
        logger.error(f"Failed to get payment methods: {response}")
        return
    payment_methods = response.json()

    # Get clusters
    response = requests.get(f"{BACKEND_URL}/api/v1/clusters/org", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })
    if (response.status_code != 200):
        logger.error(f"Failed to get clusters: {response}")
        return
    clusters = response.json()
    if (len(clusters) >= 3 and len(payment_methods) == 0):
        logger.error("You have reached the maximum number of clusters allowed for free trial. Please set up a payment method using command `adviser billing create` before running a job.")
        return

    # Azure login
    if cloud_provider.lower() == "azure":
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

    # Send an API request to backend that creates a new cluster
    response = requests.post(f"{BACKEND_URL}/api/v1/clusters", json={
        "cloud": cloud_provider,
        "instanceType": instance_type,
        "region": region,
        "workDir": workdir,
        "setup": setup_command,
    }, headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error(f"Failed to create cluster: {response.json()}")
        return
    created_cluster = response.json()["cluster"]

    try:
        task = Task(setup=setup_command, workdir=workdir)
        task.set_resources(
            Resources(cloud=cloud, instance_type=instance_type, region=region))
        launch(task, cluster_name=created_cluster['name'])
    except Exception as e:
        logger.error(f"Failed to launch cluster")
        logger.exception(f"Exception found here")
        down(cluster_name=created_cluster["name"])
        
        # Update the cluster status to 'FAILED' via PATCH request
        cluster_status_url = f"{BACKEND_URL}/api/v1/clusters/{created_cluster['id']}/status"
        response = requests.patch(
            cluster_status_url,
            json={"status": "FAILED"},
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
parser.add_argument("--setup", required=False, help="Setup command to run after the cluster is created")
parser.add_argument("--workdir", required=False, help="Working directory to run setup command")
