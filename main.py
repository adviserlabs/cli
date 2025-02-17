import argparse
from multiprocessing import freeze_support
import sys
import os
import importlib
from private_skypilot.sky import task
from utils.logger import LoggerSingleton
from dotenv import load_dotenv
import inspect

# For compilation
from commands.signup import signup
from commands.login import login
from commands.test_protected import test_protected
from commands.run import run
from commands.job import job
from commands.cluster import cluster
from commands.billing import billing


def main():
    load_dotenv()
    logger = LoggerSingleton.get_logger()

    # let engineers know how things are going
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    logger.debug(f"DEBUG MODE - Backend URL={BACKEND_URL}\n")

    # TODO: Move to module in the future
    # Define the path to the AWS credentials file
    credentials_paths = [os.path.expanduser('~/.aws/credentials'), 
                        os.path.expanduser('~/.azure/msal_token_cache.json'), 
                        os.path.expanduser('~/.azure/azureProfile.json'),
                        os.path.expanduser('~/.azure/clouds.config'),
                        os.path.expanduser('~/.azure/config')]
    for credentials_path in credentials_paths: 
        # Check if the credentials file exists
        if not os.path.exists(credentials_path):
            # Create the directory if it doesn't exist
            os.makedirs(os.path.dirname(credentials_path), exist_ok=True)
            # Create the credentials file and write a default structure
            with open(credentials_path, 'w') as credentials_file:
                credentials_file.write('\n')
            logger.debug(f"Created {credentials_path} with nothing in it.")
        else:
            logger.debug(f"{credentials_path} already exists, doing nothing.")

    try:
        command_module = importlib.import_module(f"commands.{args.command}")
        command_function = getattr(command_module, args.command)
        command_function(args.args)
    except ModuleNotFoundError as error:
        logger.exception(error)
        logger.error(f"Command '{args.command}' not found.")
        sys.exit(1)
    except AttributeError as error:
        frm = inspect.trace()[-1]
        mod = inspect.getmodule(frm[0])
        modname = mod.__name__ if mod else frm[1]
        logger.exception(f"Found exception in {modname} module")
        logger.error("Sorry an error occurred. Please contact support")
        sys.exit(1)

def test():
    print(task.test())
    return task.test()

no_cmd_help = ( 
    "adviser [-h] command [args ...]\n"
    "Commands include:\n"
    "    cluster  - create, list, or remove clusters\n"
    "    job      - list or remove jobs\n"
    "    run      - create a job\n"
    "    invite   - invite users into your Organization\n"
    "    login    - login to the Adviser platform\n"
    "    signup   - create an account on the Adviser platform\n"
    "To get help on any of those, run:\n"
    "    adviser <command> --help\n"
)
parser = argparse.ArgumentParser(description="Adviser CLI", usage=no_cmd_help)
parser.add_argument('command', help="Commands: job, invite, login, run, signup, cluster")
parser.add_argument("args", nargs=argparse.REMAINDER)

if __name__ == "__main__":
    freeze_support() # This MUST be called before any other function
    args = parser.parse_args()
    main()
