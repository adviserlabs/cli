import requests
import os
from dotenv import load_dotenv
from utils.load_credentials import load_credentials

def test_protected(args):
    load_dotenv()
    BACKEND_URL = os.getenv('BACKEND_URL')

    token = load_credentials("accessToken")
    if token:
        headers = {
            "Authorization": f"Bearer {token}"
        }
        response = requests.get(f"{BACKEND_URL}/api/v1/setup-intent", headers=headers)
        
        if response.status_code == 200:
            return response.json()
        else:
            return {
                "error": f"Failed to connect to {BACKEND_URL}/api/v1/setup-intent",
                "status_code": response.status_code,
                "response_text": response.text
            }
    else:
        return {"error": "No access token found"}