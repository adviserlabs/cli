from utils.logger import LoggerSingleton
import argparse
import sys
import importlib
import inspect

from commands.cluster_commands.create import create
from commands.cluster_commands.list import list
from commands.cluster_commands.delete import delete

def cluster(args):
    logger = LoggerSingleton.get_logger()
    logger.debug(f"Running cluster command with args: {args}")

    no_cmd_help = (
        "adviser cluster [-h] command [args ...]\n"
        "Commands include:\n"
        "    create - create a cluster by ID\n"
        "    delete - delete a cluster by ID\n"
        "    list   - list clusters, optionally including deleted/used ones\n"
        "To get help on any of those, run:\n"
        "    adviser cluster <command> --help\n"
    )
    parser = argparse.ArgumentParser(description="Commands related to clusters", usage=no_cmd_help)
    parser.add_argument('command', help="Commands: create, delete, list")
    parser.add_argument("args", nargs=argparse.REMAINDER, help="typically --id <CLUSTER_ID>")
    args = parser.parse_args(args)

    try:
        command_module = importlib.import_module(f"commands.cluster_commands.{args.command}")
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
