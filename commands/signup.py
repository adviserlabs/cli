import getpass
import requests
import os
from dotenv import load_dotenv
from email_validator import validate_email, EmailNotValidError
from utils.validate_password import validate_password

def signup(args):
    load_dotenv()
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    # BACKEND_URL = "http://localhost:3000"
    user_signup_info = {}
    user_signup_info['name'] = input("Enter your name: ")

    while True:
        email = input("Enter your email: ")
        try:
            emailinfo = validate_email(email, check_deliverability=False)
            user_signup_info['email'] = emailinfo.normalized
            break
        except EmailNotValidError as e:
            print(str(e))

    while True:
        password = getpass.getpass("Enter your password: ")
        if validate_password(password):
            user_signup_info['password'] = password
            password = getpass.getpass("Enter your password again: ")
            if user_signup_info['password'] == password:
                user_signup_info['passwordConfirmation'] = password
                break
            print("Passwords do not match")

    user_signup_info['organization'] = input("Enter your organization: ")

    response = requests.post(f"{BACKEND_URL}/api/v1/signup", json=user_signup_info)

    if response.status_code == 200:
        return response.text
    else:
        return f"Failed to connect to {BACKEND_URL}/api/v1/signup " + str(response.status_code) + " " + str(response.text)
