import requests
import os
import sys
import argparse
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from utils.is_valid_directory import is_valid_directory
from private_skypilot.sky import Task, Resources, AWS, launch, Storage, StoreType, StorageMode, down

# The run command begins by calling validate_credentials() to check if the user is 
# logged in, AWS credentials exist, and are not expired. If these checks pass, 
# validated credentials are loaded into the environment variables. Users do not 
# need to manually set these variables; the system manages AWS credentials automatically.
def run(args):
    # if validate_credentials() != True:
    #     return validate_credentials()
    # credentials = load_credentials()
    # os.environ['AWS_ACCESS_KEY_ID'] = credentials['AWS_ACCESS_KEY_ID']
    # os.environ['AWS_SECRET_ACCESS_KEY'] = credentials['AWS_SECRET_ACCESS_KEY']
    # os.environ['AWS_SESSION_TOKEN'] = credentials['AWS_SESSION_TOKEN']

    parser = argparse.ArgumentParser(description="Run a task")
    parser.add_argument("run_command", nargs='+', help="Main command to run")
    parser.add_argument("--setup",required=False, help="Setup command to run before the main command")
    parser.add_argument("--run", required=False, nargs='+', help="Main command to run")
    parser.add_argument("--workdir", required=False, help="Working directory for the task")
    parser.add_argument("--mount", required=False, help="Directory to mount")
    args = parser.parse_args(args)
    print(args)

    setup_command = args.setup if args.setup else "pip install -r requirements.txt"
    run_command = args.run if args.run else None
    workdir = args.workdir if args.workdir else None #TODO: set default to current dir of user
    mount = args.mount if args.mount else "Outputs" #TODO: create output directory if doesn't exist

    #TODO: delete after demo
    workdir = "/Users/jiashuhuang/Documents/Vanderbilt/Research/Hyde-lab/Handwritten-Digit-Recognition-using-Deep-Learning"

    #TODO: modify after demo
    # run_command = run_command[0] + " " + run_command[1]

    # if mount:
    #     parent_directory = workdir
    #     directory = mount
    #     if not is_valid_directory(parent_directory, directory):
    #         print(f"{directory} is not a valid directory within {parent_directory}.")
    #         return
        
    #     storage_1 = Storage(name="adviser-test-bucket-creation", mode=StorageMode.MOUNT)
    #     storage_1.add_store(StoreType.S3)  # Transfers data from local to S3

    # try:
    #     task = Task(setup=setup_command, run=run_command, workdir=workdir)
    #     if mount:
    #         task.set_storage_mounts({
    #         f'~/adviser_workdir/{mount}': Storage(source="s3://adviser-test-bucket-creation/")
    #         })
    #     task.set_resources(
    #         Resources(cloud=AWS(), instance_type='t2.medium', region='us-west-2'))
    #     launch(task, cluster_name='cli-cluster', down=True)
    # except:
    #     down(cluster_name="cli-cluster")
    #     storage_1.delete(StoreType.S3)
