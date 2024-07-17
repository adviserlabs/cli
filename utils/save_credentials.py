import os
import json

def save_credentials(data, field):
    home_dir = os.path.expanduser("~")
    adviser_dir = os.path.join(home_dir, ".adviser")

    if not os.path.exists(adviser_dir):
        os.makedirs(adviser_dir)

    credentials_path = os.path.join(adviser_dir, "config")

    # Read the existing JSON file if it exists
    if os.path.exists(credentials_path):
        with open(credentials_path, 'r') as credentials_file:
            credentials = json.load(credentials_file)
            if not isinstance(credentials, dict):
                credentials = {}
    else:
        credentials = {}
    credentials[field] = data
    
    with open(credentials_path, 'w') as credentials_file:
        json.dump(credentials, credentials_file, indent=4)