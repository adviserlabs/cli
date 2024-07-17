import argparse
import getpass
import re
from email_validator import validate_email, EmailNotValidError, EmailUndeliverableError
import requests
import importlib
import os
import json

from private_skypilot.sky import task, launch


def create_parser():
    parser = argparse.ArgumentParser(description="Adviser")
    subparsers = parser.add_subparsers(dest='command')

    # Create subparser for the "signup" command
    signup_parser = subparsers.add_parser('signup')
    signup_parser.set_defaults(func=signup)

    # Create subparser for the "login" command
    login_parser = subparsers.add_parser('login')
    login_parser.set_defaults(func=login)

    # Create subparser for the "test_protected" command
    test_protected = subparsers.add_parser('test_protected')
    test_protected.set_defaults(func=test_protected)

    return parser
    
def validate_password(password):
    """Validate password for a minimum length and complexity."""
    password_complexity_failure = False
    messages = []

    if len(password) < 8:
        messages.append("Password must be at least 8 characters long.")
        password_complexity_failure = True
    if not re.search(r'[A-Z]', password):
        messages.append("Password must contain at least one uppercase letter.")
        password_complexity_failure = True
    if not re.search(r'[a-z]', password):
        messages.append("Password must contain at least one lowercase letter.")
        password_complexity_failure = True
    if not re.search(r'[0-9]', password):
        messages.append("Password must contain at least one digit.")
        password_complexity_failure = True
    if not re.search(r'[\W_]', password):
        messages.append("Password must contain at least one special character.")
        password_complexity_failure = True

    if password_complexity_failure:
        for message in messages:
            print(message)
        return False
    
    return True

def signup(args):

    user_signup_info = {}
    user_signup_info['name'] = input("Enter your name: ")

    while True:
        email = input("Enter your email: ")
        try:

            # Check that the email address is valid. Turn on check_deliverability
            # for first-time validations like on account creation pages (but not
            # login pages).
            emailinfo = validate_email(email, check_deliverability=False)

            # After this point, use only the normalized form of the email address,
            # especially before going to a database query.
            # email = emailinfo.normalized
            user_signup_info['email'] = emailinfo.normalized

            break

        except EmailNotValidError as e:

            # The exception message is human-readable explanation of why it's
            # not a valid (or deliverable) email address.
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

    response = requests.post('http://localhost:3000/api/v1/signup', json=user_signup_info)

    if response.status_code == 200:
        return response.text
    else:
        return "Failed to connect to the server: " + str(response.status_code) + " " + str(response.text)

def login(args):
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


    response = requests.post('http://localhost:3000/api/v1/login', json=user_login_info)

    response_data = None
    if response.status_code == 200:
        response_data = response.json()
        save_credentials(response_data["accessToken"], "accessToken")
    else:
        response_data = {
            "error": "Failed to connect to the server",
            "status_code": response.status_code,
            "response_text": response.text
        }

    return response_data

def test_protected(args):
    token = load_credentials()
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

def save_credentials(data, field):
    home_dir = os.path.expanduser("~")
    adviser_dir = os.path.join(home_dir, ".adviser")

    if not os.path.exists(adviser_dir):
        os.makedirs(adviser_dir)

    credentials_path = os.path.join(adviser_dir, "config")

    # Read the existing JSON file if it exists
    if os.path.exists(credentials_path):
        with open(credentials_path, 'r') as credentials_file:
            credentials = json.load(credentials_file)
            if not isinstance(credentials, dict):
                credentials = {}
    else:
        credentials = {}
    credentials[field] = data
    
    with open(credentials_path, 'w') as credentials_file:
        json.dump(credentials, credentials_file, indent=4)

def load_credentials():
    home_dir = os.path.expanduser("~")
    credentials_path = os.path.join(home_dir, ".adviser", "config")

    if os.path.exists(credentials_path):
        with open(credentials_path, 'r') as credentials_file:
            data = json.load(credentials_file)
            return data
    else:
        return None



def main():
    parser = create_parser()
    args = parser.parse_args()
    
    if hasattr(args, 'func'):
        result = args.func(args)
        print(result)
    else:
        parser.print_help()

def test():
    print(task.test())
    return task.test()


if __name__ == "__main__":
    test()
    main()