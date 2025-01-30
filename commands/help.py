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


def help(args):
    # TODO: something like this
    #main(args=['--help'])
    args = parser.parse_args(args)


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
parser.add_argument("--help_switch",required=True, help="Get help on any subcommand with the --help switch.")
parser.add_argument("args", nargs=argparse.REMAINDER)

