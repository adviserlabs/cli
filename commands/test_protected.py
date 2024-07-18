import requests
from utils.load_credentials import load_credentials

def test_protected(args):
    token = load_credentials("accessToken")
    if token:
        headers = {
            "Authorization": f"Bearer {token}"
        }
        response = requests.get('http://localhost:3000/api/v1/setup-intent', headers=headers)
        
        if response.status_code == 200:
            return response.json()
        else:
            return {
                "error": "Failed to connect to the server",
                "status_code": response.status_code,
                "response_text": response.text
            }
    else:
        return {"error": "No access token found"}