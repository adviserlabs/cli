import argparse
import getpass
import requests
import os
from dotenv import load_dotenv
from email_validator import validate_email, EmailNotValidError
from utils.validate_credentials import validate_credentials
from utils.load_credentials import load_credentials
from utils.save_credentials import save_credentials
from utils.logger import LoggerSingleton

def login(args):
    logger = LoggerSingleton.get_logger()
    load_dotenv()
    BACKEND_URL = os.environ.get('BACKEND_URL', 'https://api.adviser.sh')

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

    try:
        response = requests.post(f"{BACKEND_URL}/api/v1/login", json=user_login_info)
    except Exception as e:
        logger.error(f"Failed to Login due to error on login API call!")
        logger.debug(f"Failure was due to {e}")
        return

    if response.status_code == 200:
        credentials = load_credentials()
        if (credentials is not None and "refreshToken" in credentials.keys()):
            # Revoke the previous refresh token
            requests.post(f"{BACKEND_URL}/api/v1/revoke-refresh-token", json={
                "refreshToken": credentials["refreshToken"]
            })
        save_credentials(response.json()["accessToken"], "accessToken")
        save_credentials(response.json()["refreshToken"], "refreshToken")

        if validate_credentials() != True:
            logger.error(f"Identity provider login succeeded, but Adviser backend infra failed. Contact support for help.")
            return 

        # the reason I do nothing with this is really I just want to update the DB
        # with AWS account info
        logger.debug("Updating DB with AWS account info")
        response = requests.get(
            f"{BACKEND_URL}/api/v1/users/clusters",
            headers={
                "Authorization": f"Bearer {response.json()['accessToken']}"
            }
        )
    elif response.status_code == 404:
        logger.debug(f"Tried login with {user_login_info}")
        logger.error(f"Failed to login. Invalid Credentials supplied. Perhaps you need to sign up first?")
        return
    elif response.status_code == 403:
        logger.error(f"Failed to login. Invalid Credentials supplied. Check email and password, or contact support.")
        return
    elif response.status_code == 500:
        logger.error(f"Failed to login, but due to Adviser back-end server failure. Please try again in a few minutes, or contact support.")
        return
    else:
        logger.error(f"Failed to login, due to unknown server failure {response.status_code}. Please try again in a few minutes, or contact support.")
        return

    logger.info("Successfully logged in.")


parser = argparse.ArgumentParser(description="Login to the Adviser platform.")
