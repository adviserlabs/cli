from utils.logger import LoggerSingleton
import argparse
from private_skypilot.sky import Task, AWS, Azure, Resources, launch

def create(args):
    logger = LoggerSingleton.get_logger()
    parser = argparse.ArgumentParser(description="Create a cluster on specified cloud", usage="adviser cluster create [-h] [--cloud CLOUD]")
    parser.add_argument("--cloud", required=False, help="Cloud provider to create cluster on")
    parser.add_argument("--setup", required=False, help="Setup command to run after the cluster is created")
    parser.add_argument("--workdir", required=False, help="Working directory to run setup command")
    args = parser.parse_args(args)

    cloud_provider = args.cloud if args.cloud else "aws"
    setup_command = args.setup if args.setup else "pip install -r requirements.txt"
    workdir = args.workdir if args.workdir else "."

    if (cloud_provider.lower() == "aws"):
        instance_type = 't2.medium'
        region = 'us-west-2'
        cloud = AWS()
    elif (cloud_provider.lower() == "azure"):
        instance_type = 'Standard_D2s_v3'
        region = 'eastus'
        cloud = Azure()
    else:
        logger.error("Sorry. The cloud provider you specified is not yet supported. Please try again with AWS or Azure.")
        return

    # Send an API reques to backend that creates a new cluster
    
    # task = Task(setup=setup_command, workdir=workdir)
    # task.set_resources(
    #     Resources(cloud=cloud, instance_type=instance_type, region=region))
    # launch(task, cluster_name="test", down=True)