import requests
import os
from dotenv import load_dotenv
from datetime import datetime, timezone
from utils.load_credentials import load_credentials
from utils.save_credentials import save_credentials

def validate_credentials():
    credentials = load_credentials()
    # Check if user is logged in
    if not credentials:
        return "user is not logged in"
    
    # Check if AWS credentials exists in config file
    if not ('AWS_ACCESS_KEY_ID' and 'AWS_SECRET_ACCESS_KEY' and 'AWS_SESSION_TOKEN' and 'expiration' in credentials):
        response = get_access_key()
        if "error" in response:
            return response
        credentials = response
    
    # Check if AWS credentials are expired
    expiration_time = credentials["expiration"]
    expiration_time = datetime.fromisoformat(expiration_time.replace('Z', '+00:00'))
    current_time = datetime.now(timezone.utc)
    if expiration_time < current_time:
        response = get_access_key()
        if "error" in response:
            return response
        credentials = response
    return True

def get_access_key():
    credentials = load_credentials()
    
    load_dotenv()
    BACKEND_URL = os.getenv('BACKEND_URL', 'http://adviser-prod-alb-635970149.us-east-2.elb.amazonaws.com')

    headers = {
        "Authorization": f"Bearer {credentials['accessToken']}"
    }
    response = requests.get(f"{BACKEND_URL}/api/v1/access-key", headers=headers)
    
    if response.status_code == 200:
        response_data = response.json()
        save_credentials(response_data['accessKeyId'], 'AWS_ACCESS_KEY_ID')
        save_credentials(response_data['secretAccessKey'], 'AWS_SECRET_ACCESS_KEY')
        save_credentials(response_data['sessionToken'], 'AWS_SESSION_TOKEN')
        save_credentials(response_data['expiration'], 'expiration')
        credentials = load_credentials()
        return credentials
    else:
        return {
            "error": f"Failed to connect to {BACKEND_URL}/api/v1/access-key",
            "status_code": response.status_code,
            "response_text": response.text
        }