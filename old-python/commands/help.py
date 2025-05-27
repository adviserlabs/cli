import sys
from utils.logger import LoggerSingleton


def help(args):
    # Manually trigger the help output that would be shown by --help
    # This executes the same code path as if --help was passed
    sys.argv.append('--help')
    from main import parser
    parser.print_help()
    sys.exit(0)

