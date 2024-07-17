import argparse
from commands.signup import signup
from commands.login import login
from commands.test_protected import test_protected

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
    test_protected_parser = subparsers.add_parser('test_protected')
    test_protected_parser.set_defaults(func=test_protected)

    return parser