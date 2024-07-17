import os
import json

def load_credentials():
    home_dir = os.path.expanduser("~")
    credentials_path = os.path.join(home_dir, ".adviser", "config")

    if os.path.exists(credentials_path):
        with open(credentials_path, 'r') as credentials_file:
            data = json.load(credentials_file)
            return data.get("accessToken")
    else:
        return None