from utils.logger import LoggerSingleton
import argparse
import sys
import importlib

from commands.job_commands.download import download
from commands.job_commands.ls import ls

def job(args):
    logger = LoggerSingleton.get_logger()
    logger.debug(f"Running job command with args: {args}")
    parser = argparse.ArgumentParser(description="Commands related to jobs", usage="adviser job [-h] command [args ...]")
    parser.add_argument('command', help="Subcommands for jobs. Example: ls, download")
    parser.add_argument("args", nargs=argparse.REMAINDER)

    args = parser.parse_args(args)

    try:
        command_module = importlib.import_module(f"commands.job_commands.{args.command}")
        command_function = getattr(command_module, args.command)
        command_function(args.args)

    except ModuleNotFoundError as error:
        logger.debug(error)
        logger.error(f"Command '{args.command}' not found.")
        sys.exit(1)

    except AttributeError as error:
        logger.debug(error)
        logger.error(f"Function '{args.command}' not found in module.")
        sys.exit(1)