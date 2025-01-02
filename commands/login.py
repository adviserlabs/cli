import getpass
import requests
import os
from dotenv import load_dotenv
from email_validator import validate_email, EmailNotValidError
from utils.load_credentials import load_credentials
from utils.save_credentials import save_credentials
from utils.logger import LoggerSingleton

def login(args):
    logger = LoggerSingleton.get_logger()
    load_dotenv()
    BACKEND_URL = os.environ.get('BACKEND_URL', 'http://adviser-prod-alb-635970149.us-east-2.elb.amazonaws.com')

    # in DEV mode we would want to do this
    # BACKEND_URL = "http://localhost:3000"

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

    if response.status_code == 200:
        credentials = load_credentials()
        if (credentials is not None and "refreshToken" in credentials.keys()):
            # Revoke the previous refresh token
            requests.post(f"{BACKEND_URL}/api/v1/revoke-refresh-token", json={
                "refreshToken": credentials["refreshToken"]
            })
        save_credentials(response.json()["accessToken"], "accessToken")
        save_credentials(response.json()["refreshToken"], "refreshToken")
    else:
        logger.error(f"Failed to login. Please check your email and password or contact support.")
        return

    logger.info("Successfully logged in.")