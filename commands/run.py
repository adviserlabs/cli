import requests
import os
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from private_skypilot.sky import Task, Resources, AWS, launch

def run(args):
    if validate_credentials() != True:
        return validate_credentials()
    credentials = load_credentials()
    os.environ['AWS_ACCESS_KEY_ID'] = credentials['AWS_ACCESS_KEY_ID']
    os.environ['AWS_SECRET_ACCESS_KEY'] = credentials['AWS_SECRET_ACCESS_KEY']
    os.environ['AWS_SESSION_TOKEN'] = credentials['AWS_SESSION_TOKEN']
    setup_command = args.setup if args.setup else None
    run_command = args.run if args.run else None
    workdir = args.workdir if args.workdir else None

    task = Task(setup=setup_command, run=run_command, workdir=workdir)
    task.set_resources(
        Resources(cloud=AWS(), instance_type='t2.medium', region='us-west-2'))
    launch(task, cluster_name='cli-cluster', down=True)
