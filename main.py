import argparse
import getpass
import re
from email_validator import validate_email, EmailNotValidError, EmailUndeliverableError
import requests
import importlib  

from private_skypilot.sky import task

def create_parser():
    parser = argparse.ArgumentParser(description="Adviser")
    subparsers = parser.add_subparsers(dest='command')

    # Create subparser for the "signup" command
    signup_parser = subparsers.add_parser('signup')
    signup_parser.set_defaults(func=signup)

    # Create subparser for the "login" command
    login_parser = subparsers.add_parser('login')
    login_parser.set_defaults(func=login)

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

    while True:
        password = getpass.getpass("Enter your password: ")
        if validate_password(password):
            user_login_info['password'] = password
            break
    return user_login_info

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