import requests
from utils.load_credentials import load_credentials
from private_skypilot.sky import Task, Resources, AWS, launch

def run(args):
    task = Task(run='echo hello SkyPilot')
    task.set_resources(
        Resources(cloud=AWS(), instance_type='t2.medium', region='us-west-2'))
    launch(task, cluster_name='adviser-cli-cluster')