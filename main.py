import argparse
import getpass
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

def signup(args):

    user_signup_info = {}
    user_signup_info['name'] = input("Enter your name: ")
    user_signup_info['email'] = input("Enter your email: ")
    user_signup_info['password'] = getpass.getpass("Enter your password: ")
    user_signup_info['organization'] = input("Enter your organization: ")
    user_signup_info['payment_info'] = input("Enter your payment information: ")

    return user_signup_info

def login(args):
    user_login_info = {}
    user_login_info['email'] = input("Enter your email: ")  # validate email
    user_login_info['password'] = getpass.getpass("Enter your password: ")  # validate password
    return user_login_info

def main():
    parser = create_parser()
    args = parser.parse_args()
    
    if hasattr(args, 'func'):
        result = args.func(args)
        print("Operation successful for:", result)
    else:
        parser.print_help()

def test():
    print(task.test())
    return task.test()


if __name__ == "__main__":
    test()
    main()