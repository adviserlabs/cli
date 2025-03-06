import requests
import os

from utils.logger import LoggerSingleton
from datetime import datetime, timezone
import math
from dotenv import load_dotenv

# TODO: Refactor this to do the logic in the backend
def validate_payment_methods(credentials):
    load_dotenv()
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    logger = LoggerSingleton.get_logger()

    # Get user profile
    response = requests.get(f"{BACKEND_URL}/api/v1/user/profile", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error(f"Failed to get user profile: {response.json()}")
        return
    user = response.json()
    logger.debug(f"User profile: {user}")

    if (user["email"].endswith("@adviser.sh")):
        return True

    # Get payment methods
    response = requests.get(f"{BACKEND_URL}/api/v1/payment/org", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })
    if (response.status_code != 200):
        logger.error(f"Failed to get payment methods: {response.json()['error']}")
        return False
    payment_methods = response.json()
    logger.debug(f"Payment methods: {payment_methods}")

    # Get clusters
    response = requests.get(f"{BACKEND_URL}/api/v1/clusters/org", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })
    if (response.status_code != 200):
        logger.error(f"Failed to get clusters: {response}")
        return False
    clusters = response.json()
    totalClusterMinutes = 0
    logger.debug(f"Clusters: {clusters}")
    for cluster in clusters:
        startTime = cluster['created_at']
        endTime = cluster['deleted_at']
        if endTime is None:
            endTime = datetime.now(timezone.utc)
        else:
            endTime = datetime.fromisoformat(endTime.replace('Z', '+00:00'))

        startTime = datetime.fromisoformat(startTime.replace('Z', '+00:00'))
        logger.info(f"Start time: {startTime}, End time: {endTime}")
        timeDiff = endTime - startTime
        totalClusterMinutes += timeDiff.total_seconds() / 60
    logger.info(f"You have used {math.floor(totalClusterMinutes)} minutes of cluster time.")
    if (len(payment_methods) == 0 and totalClusterMinutes >= 300):
        logger.error("You have reached the maximum number of clusters allowed for free trial. Please set up a payment method using command `adviser billing create` before running a job.")
        return False
    return True