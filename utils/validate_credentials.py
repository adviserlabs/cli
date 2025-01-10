import requests
import os
from dotenv import load_dotenv
from datetime import datetime, timezone
from utils.logger import LoggerSingleton
from utils.load_credentials import load_credentials
from utils.save_credentials import save_credentials

def validate_credentials():
    logger = LoggerSingleton.get_logger()
    credentials = load_credentials()
    # Check if user is logged in
    logger.debug("Checking if user logged in")
    if not credentials:
        return "user is not logged in"
    
    # Check if AWS credentials exists in config file
    logger.debug("Checking AWS credentials")
    if not ('AWS_ACCESS_KEY_ID' and 'AWS_SECRET_ACCESS_KEY' and 'AWS_SESSION_TOKEN' and 'expiration' in credentials):
        response = get_access_key()
        if "error" in response:
            return response
        credentials = response
    
    # Check if AWS credentials are expired
    logger.debug("Checking expiry of AWS credentials")
    expiration_time = credentials["expiration"]
    expiration_time = datetime.fromisoformat(expiration_time.replace('Z', '+00:00'))
    current_time = datetime.now(timezone.utc)
    if expiration_time < current_time:
        logger.debug("Credentials were expired. Getting new access key")
        response = get_access_key()
        if "error" in response:
            logger.debug(f"Response had an error! {response}")
            return response
        credentials = response
    return True

def get_access_key():
    logger = LoggerSingleton.get_logger()
    credentials = load_credentials()
    load_dotenv()
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')

    headers = {
        "Authorization": f"Bearer {credentials['accessToken']}"
    }
    logger.debug(f"Getting access key")
    response = requests.get(f"{BACKEND_URL}/api/v1/access-key", headers=headers)
    
    if response.status_code == 200:
        logger.debug(f"Access key retrieval API call successful, getting info")
        response_data = response.json()
        save_credentials(response_data['accessKeyId'], 'AWS_ACCESS_KEY_ID')
        save_credentials(response_data['secretAccessKey'], 'AWS_SECRET_ACCESS_KEY')
        save_credentials(response_data['sessionToken'], 'AWS_SESSION_TOKEN')
        save_credentials(response_data['expiration'], 'expiration')
        credentials = load_credentials()
        return credentials
    else:
        logger.debug(f"Access key retrieval API call FAILED! Dying.")
        return {
            "error": f"Failed to connect to {BACKEND_URL}/api/v1/access-key",
            "status_code": response.status_code,
            "response_text": response.text
        }
