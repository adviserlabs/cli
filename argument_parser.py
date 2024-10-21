import argparse
from commands.signup import signup
from commands.login import login
from commands.test_protected import test_protected
from commands.run import run
from commands.invite import invite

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
    run_parser.add_argument('run', type=str, nargs=argparse.REMAINDER, help='Main command to run')
    run_parser.add_argument('--workdir', type=str, help='Working directory')
    run_parser.add_argument('--mount', type=str, help='Directory to mount')
    run_parser.set_defaults(func=run)

    # Create subparser for the "download" command
    download_parser = subparsers.add_parser('download')
    download_parser.add_argument('job_id', type=str, help='Job ID for the download')
    download_parser.add_argument('--destination', type=str, help='Destination directory for downloads')
    download_parser.set_defaults(func=download)

    # Create subparser for the "invite" command
    invite_parser = subparsers.add_parser('invite')
    invite_parser.add_argument('--name', type=str, help='Name of the user to invite')
    invite_parser.add_argument('--email', type=str, help='Email of the user to invite')
    invite_parser.set_defaults(func=invite)

    return parser