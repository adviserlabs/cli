import requests
import os
from dotenv import load_dotenv
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials

def test_protected(args):
    return validate_credentials()