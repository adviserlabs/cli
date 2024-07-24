import requests
from utils.load_credentials import load_credentials
from private_skypilot.sky import Task, Resources, AWS, launch

def run(args):
    setup_command = args.setup if args.setup else None
    run_command = args.run if args.run else None
    workdir = args.workdir if args.workdir else None

    task = Task(setup=setup_command, run=run_command, workdir=workdir)
    task.set_resources(
        Resources(cloud=AWS(), instance_type='t2.medium', region='us-west-2'))
    launch(task, cluster_name='cli-cluster')
