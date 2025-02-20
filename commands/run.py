import json
import requests
import os
import sys
import argparse
from commands.cluster_commands import create, delete
from utils.add_store_with_retries import add_store_with_retries
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from utils.save_credentials import save_credentials
from utils.is_valid_directory import is_valid_directory
from utils.logger import LoggerSingleton
from private_skypilot.sky import Task, Resources, AWS, Azure, exec, Storage, StoreType, StorageMode
import boto3
from azure.identity import AzureCliCredential
from azure.mgmt.resource import ResourceManagementClient

# The run command begins by calling validate_credentials() to check if the user is
# logged in, AWS credentials exist, and are not expired. If these checks pass,
# validated credentials are loaded into the environment variables. Users do not
# need to manually set these variables; the system manages AWS credentials automatically.
def run(args):
    logger = LoggerSingleton.get_logger()
    logger.debug("Time to run!")

    logger.debug("Validating Credentials")
    if validate_credentials() != True:
        logger.error("Please log in to run a job")
        return

    credentials = load_credentials()
    os.environ['AWS_ACCESS_KEY_ID'] = credentials['AWS_ACCESS_KEY_ID']
    os.environ['AWS_SECRET_ACCESS_KEY'] = credentials['AWS_SECRET_ACCESS_KEY']
    os.environ['AWS_SESSION_TOKEN'] = credentials['AWS_SESSION_TOKEN']

    logger.debug("Setting up CLI help for Run command")
    args = parser.parse_args(args)
    logger.debug(f"args: {args}")

    run_command = ' '.join(args.run_command) if args.run_command else None
    logger.debug(f"run_command: {run_command}")

    setup_command = args.setup
    workdir = args.workdir if args.workdir else "." #TODO: set default to current dir of user
    if (setup_command is None and os.path.exists(os.path.join(workdir, "requirements.txt"))):
        setup_command = f"pip install -r requirements.txt"
    else:
        # this should work on Windows, Linux, Mac
        setup_command = f"echo SetupNone"

    cloud_provider = args.cloud.lower() if args.cloud else "aws"
    cluster_id = args.cluster if args.cluster else None
    logger.debug(f"setup_command={setup_command}, cloud_provider={cloud_provider}, cluster_id={cluster_id}")

    mount = None
    if (args.mount == None):
        mount = "output"
        logger.info("Mount directory not specified. Defaulting to 'output'. Please make sure the job output is saved in this directory.")
    else:
        mount = args.mount

    # Check if mount directory exists in the workdir and it is empty
    if not is_valid_directory(workdir, mount):
        # Create a new directory in workdir named mount
        os.makedirs(f"{workdir}/{mount}", exist_ok=True)

    if os.listdir(f"{workdir}/{mount}"):
        logger.error(f"{mount} is not empty. Please set a valid output directory using the --mount flag.")
        return

    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')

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
    if (len(clusters) >= 2 and len(payment_methods) == 0):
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

        # Create a bucket for job comms for CLI
        bucket_name = f"adviser-{client_id.lower()}"
    elif cloud_provider.lower() == "aws":
        # Create a bucket for job comms for CLI
        bucket_name = f"adviser-{credentials['AWS_ACCESS_KEY_ID'].lower()}"

    if (cluster_id):
        # Ensure the cluster exists
        response = requests.get(f"{BACKEND_URL}/api/v1/users/clusters/{cluster_id}", headers={
            "Authorization": f"Bearer {credentials['accessToken']}"
        })

        if (response.status_code != 200):
            logger.error(f"Cluster with id {cluster_id} does not exist")
            return
        cluster = response.json()['cluster']

        if (cluster['status'] == "INUSE"):
            logger.error(f"Cluster with id {cluster_id} is already in use")
            return
    else:
        logger.info("No cluster ID given, checking for existing, or creating new.")
        # Query the backend to see if there's any available cluster
        response = requests.get(f"{BACKEND_URL}/api/v1/users/clusters", headers={
            "Authorization": f"Bearer {credentials['accessToken']}"
        })
        #logger.debug(f"Existing clusters={response.json()}")

        if response.status_code != 200:
            error_message = response.json().get('message', 'Unknown error')
            logger.error(f"Failed to retrieve a list of clusters due to {error_message}. Either pass an ID manually, or try again momentarily.")
            return

        if response.json() == []:
            logger.info("There are no clusters, building a new one! This may take a couple minutes.")
            logger.info("You can also set up a permanent cluster and give its ID to save building up and tearing down clusters.")
            create.create(args=['--cloud', 'aws'])
            # re-pull list of available clusters from backend
            response = requests.get(f"{BACKEND_URL}/api/v1/users/clusters", headers={
                "Authorization": f"Bearer {credentials['accessToken']}"
            })

        has_ready_status = False
        while (has_ready_status == False):
            has_ready_status = any(d.get('status') == 'READY' for d in response.json())
            if has_ready_status:
                logger.info("There are existing clusters, and one is ready/available. We are going to use it.")
                for d in response.json():
                    if d['status'] == 'READY':
                        cluster = d
                        cluster_id = d['id']
            else:
                logger.info("There are existing clusters, but none ready/available.")
                if args.force_create:
                    logger.info("Creating a new cluster anyway because --force-create was passed.")
                    create.create(args=['--cloud', 'aws'])
                    # re-pull list of available clusters from backend
                    response = requests.get(f"{BACKEND_URL}/api/v1/users/clusters", headers={
                        "Authorization": f"Bearer {credentials['accessToken']}"
                    })
                else:
                    logger.info("Re-run with --force-create to create a new cluster when all existing clusters are IN-USE.")
                    return

        logger.debug(f"Using cluster_id={cluster_id} since that one is READY.")

    # Mark the cluster as INUSE
    response = requests.patch(f"{BACKEND_URL}/api/v1/clusters/{cluster_id}/status", json={
        "status": "INUSE"
    }, headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })
    if (response.status_code != 200):
        logger.error(f"Failed to mark cluster with id {cluster_id} as INUSE")
        return

    # Send a POST request to the backend to create a job
    response = requests.post(f"{BACKEND_URL}/api/v1/jobs", json={
        "setup": setup_command,
        "run": run_command,
        "workDir": workdir,
        "mount": mount,
        "cloud": cloud_provider,
        "clusterId": cluster['id']
    }, headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error(f"Failed to create job")
        if (response.status_code == 401):
            logger.error("Please log in to create a job.")
        return
    created_job = response.json()

    job_id = created_job['job']['id']
    cluster_name = cluster['name']
    # on AWS bucket must be <63char and all lowercase!
    # TODO: bucket gets created in us-east-1 on AWS. why? should be us-west-2 (or us-east-2)
    bucket_name += f".c{cluster['id']}.j{job_id}"

    logger.debug(f"Job created: {created_job}")
    logger.info(f"Successfully created job with id {job_id}")

    instance_type = args.instance_type
    logger.debug(f"Instance type passed in: {instance_type}")

    # TODO: either select an existing cluster that matches these criteria, or
    # create a new one if none exist
    if (cloud_provider.lower() == "aws"):
        storage_type = StoreType.S3
        if instance_type == None:
            instance_type = 't2.medium'
        region = 'us-west-2'
        cloud = AWS()
    elif (cloud_provider.lower() == "azure"):
        storage_type = StoreType.AZURE
        if instance_type == None:
            instance_type = 'Standard_D2s_v3'
        region = 'eastus'
        cloud = Azure()
    else:
        logger.error("Sorry. The cloud provider you specified is not yet supported. Please try again with AWS or Azure.")
        return

    try:
        storage = Storage(name=bucket_name, mode=StorageMode.MOUNT)
        # storage.add_store(storage_type)  # Transfers data from local to S3
        add_store_with_retries(storage, storage_type)
        if (cloud_provider.lower() == "azure"):
            storage_account_name = storage.stores[StoreType.AZURE].storage_account_name
            resource_group_name = storage.stores[StoreType.AZURE].resource_group_name
            created_job['job']['azure_storage_resource_group'] = resource_group_name
            response = requests.patch(f"{BACKEND_URL}/api/v1/jobs/{job_id}/azure-storage", json={
                "azureStorageAccount": storage_account_name,
                "azureStorageResourceGroup": resource_group_name
            }, headers={
                "Authorization": f"Bearer {credentials['accessToken']}"
            })
            if (response.status_code != 200):
                logger.error(f"Failed to update job with Azure storage account")
                raise Exception("Failed to update job with Azure storage account")
        task = Task(setup_command=setup_command, run=run_command, workdir=workdir)
        if mount:
            task.set_storage_mounts({
            f'~/adviser_workdir/{mount}': storage
            })
        task.set_resources(
            Resources(cloud=cloud, instance_type=instance_type, region=region))
        logger.info(f"Job {job_id} starts running")

        exec(task, cluster_name=cluster_name)

        # Update access token using refresh token
        response = requests.post(f"{BACKEND_URL}/api/v1/refresh-token", json={
            "refreshToken": credentials['refreshToken']
        })

        if (response.status_code != 200):
            logger.error("Failed to refresh token")
            raise Exception("Failed to refresh token")

        new_credentials = response.json()
        logger.debug(f"New credentials: {new_credentials}")
        save_credentials(new_credentials['accessToken'], "accessToken")
        save_credentials(new_credentials['refreshToken'], "refreshToken")

        # Update job status
        response = requests.patch(f"{BACKEND_URL}/api/v1/jobs/{job_id}/status", json={
            "status": "COMPLETED"
        }, headers={
            "Authorization": f"Bearer {new_credentials['accessToken']}"
        })

        # Update cluster status
        response = requests.patch(f"{BACKEND_URL}/api/v1/clusters/{cluster['id']}/status", json={
            "status": "READY"
        }, headers={
            "Authorization": f"Bearer {new_credentials['accessToken']}"
        })

        # cluster auto-cleanup
        if args.clean:
            logger.info(f"Job completed successfully, and --clean argument passed. Shutting down the cluster {cluster_name}.")
            try:
                delete.delete(args=['--id', cluster['id']])
            except:
                logger.error("Cluster could not be cleaned/deleted.")
        else:
            logger.info(f"Cluster {cluster_name} has been left running, since no --clean flag was passed. You can manually delete it with 'adviser cluster delete'")

    except Exception as e:
        logger.error(f"Job failed to run")
        logger.exception(f"Found exception here")
        requests.patch(f"{BACKEND_URL}/api/v1/jobs/{job_id}/status", json={
            "status": "ERROR"
        }, headers={
            "Authorization": f"Bearer {credentials['accessToken']}"
        })

        if (cloud_provider.lower() == "aws"):
            s3_client = boto3.client('s3')
            s3_client.delete_bucket(Bucket=bucket_name)
        elif (cloud_provider.lower() == "azure"):
            credential = AzureCliCredential()
            resource_client = ResourceManagementClient(credential, azure_sub_id)
            _ = resource_client.resource_groups.begin_delete(created_job['job']['azure_storage_resource_group'])


parser = argparse.ArgumentParser(description="Run a job", usage="adviser run [-h] run_command [--setup SETUP] [--workdir WORKDIR] [--mount MOUNT]")
parser.add_argument("run_command", nargs='+', help="Command to run on the cluster.")
parser.add_argument("--setup",required=False, help="Setup command to run on the cluster before the run_command.")
parser.add_argument("--workdir", required=False, help="Working directory for the task.")
parser.add_argument("--mount", required=False, help="Directory to mount for output of your job.")
parser.add_argument("--cloud", required=False, help="Cloud provider (AWS, GCP, Azure).")
parser.add_argument("--instance_type", required=False, help="Instance type to use if creating a cluster. Default AWS: t2.medium. Default Azure: Standard_D2s_v3.")
parser.add_argument("--cluster", required=False, help="Cluster ID of already-runnning cluster.")
parser.add_argument("-c", "--clean", required=False, action="store_true", help="Clean up (shut down) whichever cluster we use when job finishes.")
parser.add_argument("-f", "--force-create", required=False, action="store_true", help="If existing clusters are all already in-use, create a new cluster.")

