import argparse
import getpass
import requests
import os
from dotenv import load_dotenv
from utils.validate_password import validate_password
import boto3

def download(args):
    parser = argparse.ArgumentParser(description="Download output files from S3")
    parser.add_argument("--destination", required=False, help="Destination directory to save downloaded files")
    args = parser.parse_args(args)

    destination_dir = args.destination if args.destination else "~/Downloads" #TODO: set default to user's Output dir

    #initiate s3 resource
    # s3 = boto3.resource('s3')

    # # select bucket
    # my_bucket = s3.Bucket('adviser-test-bucket-creation')

    # #TODO: delete after demo
    # destination_dir = "/Users/jiashuhuang/Documents/Vanderbilt/Research/Hyde-lab/Handwritten-Digit-Recognition-using-Deep-Learning/Outputs"

    # # download file into current directory
    # for s3_object in my_bucket.objects.all():
    #     # Need to split s3_object.key into path and file name, else it will give error file not found.
    #     path, filename = os.path.split(s3_object.key)
    #     local_file_path = os.path.join(destination_dir, filename)
    #     my_bucket.download_file(s3_object.key, local_file_path)
    return f"Downloaded output files to {destination_dir}"