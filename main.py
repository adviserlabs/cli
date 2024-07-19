from argument_parser import create_parser
from private_skypilot.sky import task, launch

def main():
    parser = create_parser()
    args = parser.parse_args()
    
    if hasattr(args, 'func'):
        result = args.func(args)
        print(result)
    else:
        parser.print_help()

def test():
    print(task.test())
    return task.test()

if __name__ == "__main__":
    test()
    main()