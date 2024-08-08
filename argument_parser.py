import argparse
from commands.signup import signup
from commands.login import login
from commands.test_protected import test_protected
from commands.run import run
from commands.download import download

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

    # Create subparser for the "run" command
    run_parser = subparsers.add_parser('run')
    run_parser.add_argument('--setup', type=str, help='Setup command to run before the main command')
    run_parser.add_argument('--run', type=str, help='Main command to run')
    run_parser.add_argument('--workdir', type=str, help='Working directory')
    run_parser.add_argument('--mount', type=str, help='Working directory')
    run_parser.set_defaults(func=run)

    # Create subparser for the "download" command
    run_parser = subparsers.add_parser('download')
    run_parser.add_argument('--destination', type=str, help='Destination directory')
    run_parser.set_defaults(func=download)

    return parser