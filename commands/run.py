import requests
from utils.load_credentials import load_credentials
from private_skypilot.sky import Task, Resources, AWS, launch

def run(args):
    task = Task(run='echo hello SkyPilot')
    task.set_resources(
        Resources(cloud=AWS(), accelerators='V100:4'))
    launch(task, cluster_name='my-cluster')