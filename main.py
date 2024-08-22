import argparse
import sys
import importlib
from private_skypilot.sky import task
from utils.logger import LoggerSingleton
from dotenv import load_dotenv

def main():
    load_dotenv()
    logger = LoggerSingleton.get_logger()
    parser = argparse.ArgumentParser(description="Adviser CLI", usage="adviser [-h] command [args ...]")
    parser.add_argument('command', help="The command to run")
    parser.add_argument("args", nargs=argparse.REMAINDER)
  
    args = parser.parse_args()

    try:
        command_module = importlib.import_module(f"commands.{args.command}")
        command_function = getattr(command_module, args.command)
        command_function(args.args)
    except ModuleNotFoundError as error:
        logger.debug(error.msg)
        logger.error(f"Command '{args.command}' not found.")
        sys.exit(1)
    except AttributeError as error:
        logger.debug(error.msg)
        logger.error(f"Function '{args.command}' not found in module.")
        sys.exit(1)

def test():
    print(task.test())
    return task.test()

if __name__ == "__main__":
    # test()
    main()