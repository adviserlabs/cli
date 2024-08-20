import argparse
import sys
import importlib
from private_skypilot.sky import task

def main():
    parser = argparse.ArgumentParser(description="Adviser CLI")
    parser.add_argument('command', help="The command to run")
    parser.add_argument("args", nargs=argparse.REMAINDER)

    args = parser.parse_args()
    print(args)

    try:
        command_module = importlib.import_module(f"commands.{args.command}")
        command_function = getattr(command_module, args.command)
        print(command_function)
        command_function(args.args)
    except ModuleNotFoundError as error:
        # TODO: Use logger.debug instead of print
        print(error)
        print(f"Command '{args.command}' not found.")
        sys.exit(1)
    except AttributeError as error:
        # TODO: Use logger.debug instead of print
        print(error)
        print(f"Function '{args.command}' not found in module.")
        sys.exit(1)

def test():
    print(task.test())
    return task.test()

if __name__ == "__main__":
    # test()
    main()