from utils.load_credentials import load_credentials
from utils.logger import LoggerSingleton
import requests
import os

def ls(args):
    logger = LoggerSingleton.get_logger()
    credentials = load_credentials()

    BACKEND_URL = os.getenv('BACKEND_URL', 'http://adviser-prod-alb-635970149.us-east-2.elb.amazonaws.com')

    response = requests.get(f"{BACKEND_URL}/api/v1/users/jobs", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error("Failed to list jobs")
        if (response.status_code == 401):
            logger.error("Please log in to list jobs")
        return

    jobs = response.json()
    logger.info("Here are the jobs you have created:")
    for job in jobs:
        print(f"Job ID: {job['id']}, Status: {job['status']}, Created at {job['created_at']}")