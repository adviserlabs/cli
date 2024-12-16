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
        print ("Create a password. Use Uppercase, Lowercase, Numbers, and Special Characters")
        password = getpass.getpass("New Password: ")
        if validate_password(password):
            user_signup_info['password'] = password
            password = getpass.getpass("Type the password again: ")
            if user_signup_info['password'] == password:
                user_signup_info['passwordConfirmation'] = password
                break
            print("Passwords do not match")

    print ("Your organization is likely the name of your company or team within the company.")
    print ("If your company/team is already set up, you should instead ask your Adviser admninistrator for an invite.")
    user_signup_info['organization'] = input("Enter your organization: ")

    response = requests.post(f"{BACKEND_URL}/api/v1/signup", json=user_signup_info)

    if response.status_code == 200:
        print ("Signup Initiated. Check your email to validate it and complete the signup process.")
        return response.text
    else:
        print ("Back-end Signup Initiation Failure. Please contact your Adviser technical support team. Reference your email address.")
        return f"Failed to connect to {BACKEND_URL}/api/v1/signup " + str(response.status_code) + " " + str(response.text)
