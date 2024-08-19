import getpass
import requests
import os
from dotenv import load_dotenv
from email_validator import validate_email, EmailNotValidError
from utils.save_credentials import save_credentials

def login(args):
    load_dotenv()
    # BACKEND_URL = os.getenv('BACKEND_URL')
    BACKEND_URL = "http://localhost:3000"

    user_login_info = {}
    while True:
        email = input("Enter your email: ")
        try:
            emailinfo = validate_email(email, check_deliverability=False)
            user_login_info['email'] = emailinfo.normalized
            break
        except EmailNotValidError as e:
            print(str(e))

    user_login_info['password'] = getpass.getpass("Enter your password: ")

    response = requests.post(f"{BACKEND_URL}/api/v1/login", json=user_login_info)

    response_data = None
    if response.status_code == 200:
        save_credentials(response.json()["accessToken"], "accessToken")
        response_data = "Successfully logged in"
    else:
        response_data = {
            "error": f"Failed to connect to {BACKEND_URL}/api/v1/login",
            "status_code": response.status_code,
            "response_text": response.text
        }

    return response_data