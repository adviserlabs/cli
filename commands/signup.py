import argparse
import getpass
import requests
import os
import re
import json
from dotenv import load_dotenv
from email_validator import validate_email, EmailNotValidError
from utils.validate_password import validate_password
from utils.logger import LoggerSingleton

def signup(args):
    logger = LoggerSingleton.get_logger()
    load_dotenv()
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    # BACKEND_URL = "http://localhost:3000"
    user_signup_info = {}

    print ("1. Personal Information")
    user_signup_info['name'] = input("Enter your name: ")

    while True:
        email = input("Enter your email: ")
        try:
            emailinfo = validate_email(email, check_deliverability=False)
            user_signup_info['email'] = emailinfo.normalized
            break
        except EmailNotValidError as e:
            print(str(e))

    print ("\n2. Password")
    print ("Create a password. Use Uppercase, Lowercase, Numbers, and Special Characters")
    while True:
        password = getpass.getpass("New Password: ")
        if validate_password(password):
            user_signup_info['password'] = password
            password = getpass.getpass("Type the password again: ")
            if user_signup_info['password'] == password:
                user_signup_info['passwordConfirmation'] = password
                break
            print("Passwords do not match")

    print ("\n3. Organization")
    print ("Your organization is likely the name of your company or team within the company.")
    print ("If your company/team is already set up, you should instead ask your Adviser admninistrator for an invite.")
    print ("Organization name must be 32 or fewer characters, letters, numbers, and a few punctuation marks.")
    org_name_fail = True
    while org_name_fail:
        user_signup_info['organization'] = input("Enter your organization: ")
        org_name_fail = False
        if (len(user_signup_info['organization']) > 32):
            print ("32 or fewer characters, please!")
            org_name_fail = True
        if not (re.match(r"^[a-zA-Z0-9\ \-\,\.\"\'\(\)\!\:]*$", user_signup_info['organization'])):
            print ("Letters, Numbers, Dashes, Quotes, Dots, and Commas only, please!")
            org_name_fail = True

    print ("\n4. Finalizing your Signup")
    #signup_json = json.dumps(user_signup_info)
    # yes json=[] takes a dict not JSON. If you JSON-encode it, this will actually cause problems
    response = requests.post(f"{BACKEND_URL}/api/v1/signup", json=user_signup_info)
    if response.status_code == 200:
        logger.info("Signup Initiated. Check your email to validate it and complete the signup process.")
        return response.text
    else:
        logger.error("Back-end Signup Initiation Failure. Please contact your Adviser technical support team. Reference your email address.")
        logger.debug(f"Failure on {BACKEND_URL}/api/v1/signup " + str(response.status_code) + " " + str(response.text))
        return f"Failed to connect to {BACKEND_URL}/api/v1/signup " + str(response.status_code) + " " + str(response.text)

parser = argparse.ArgumentParser(description="Signup to the Adviser platform.")
