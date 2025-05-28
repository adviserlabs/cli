import importlib
import sys
import inspect
import argparse

from utils.logger import LoggerSingleton
from commands.billing_commands.create import create

def billing(args):
    logger = LoggerSingleton.get_logger()
    logger.debug(f"Running billing command with args: {args}")

    args = parser.parse_args(args)

    try:
        command_module = importlib.import_module(f"commands.billing_commands.{args.command}")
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


no_cmd_help = (
    "adviser billing [-h] command [args ...]\n"
    "Commands include:\n"
    "    create - create a payment method\n"
    "To get help on any of those, run:\n"
    "    adviser billing <command> --help\n"
)
parser = argparse.ArgumentParser(description="Commands related to clusters", usage=no_cmd_help)
parser.add_argument('command', help="Commands: create, delete, list")
parser.add_argument("args", nargs=argparse.REMAINDER, help="typically --id <CLUSTER_ID>")