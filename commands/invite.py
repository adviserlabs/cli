import requests
import os
from dotenv import load_dotenv
from email_validator import validate_email, EmailNotValidError
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from utils.logger import LoggerSingleton
import argparse

def invite(args):
    logger = LoggerSingleton.get_logger()
    load_dotenv()

    # Get BACKEND_URL from environment or use default
    BACKEND_URL = os.environ.get('BACKEND_URL', 'http://adviser-prod-alb-635970149.us-east-2.elb.amazonaws.com')

    # Validate user credentials
    if validate_credentials() != True:
        logger.error("Please log in to invite users")
        return

    # Load user credentials to get access token
    credentials = load_credentials()
    access_token = credentials.get('accessToken')

    # Parse command-line arguments
    parser = argparse.ArgumentParser(description="Invite a user to the organization")
    parser.add_argument("--name", required=False, help="Name of the user to invite")
    parser.add_argument("--email", required=False, help="Email of the user to invite")
    parsed_args = parser.parse_args(args)

    # Get name and email from arguments or prompt the user
    if parsed_args.name:
        name = parsed_args.name
    else:
        name = input("Enter the name of the user to invite: ")

    if parsed_args.email:
        email = parsed_args.email
    else:
        while True:
            email = input("Enter the email of the user to invite: ")
            try:
                email_info = validate_email(email, check_deliverability=False)
                email = email_info.normalized
                break
            except EmailNotValidError as e:
                print(f"Invalid email address: {str(e)}")

    # Prepare the payload
    invite_payload = {
        "name": name,
        "email": email
    }

    # Send the POST request to invite the user
    try:
        response = requests.post(
            f"{BACKEND_URL}/api/v1/invite",
            json=invite_payload,
            headers={
                "Authorization": f"Bearer {access_token}"
            }
        )

        # Handle the response
        if response.status_code == 200:
            invited_user = response.json().get('user', {})
            message = response.json().get('message', 'User invited successfully.')
            logger.info(f"Invitation sent successfully to {invited_user.get('email')}.")
            logger.info(f"Message: {message}")
        else:
            logger.error(f"Failed to invite user. Status code: {response.status_code}")
            logger.error(f"Error: {response.json()}")
    except Exception as e:
        logger.error(f"An error occurred while sending the invitation: {str(e)}")