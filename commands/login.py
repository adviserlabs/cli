import getpass
import requests
from email_validator import validate_email, EmailNotValidError
from utils.save_credentials import save_credentials

def login(args):
    user_login_info = {}
    while True:
        email = input("Enter your email: ")
        try:
            emailinfo = validate_email(email, check_deliverability=False)
            user_login_info['email'] = emailinfo.normalized
            break
        except EmailNotValidError as e:
            print(str(e))

    user_login_info['password'] = getpass.getpass("Enter your password: ")

    response = requests.post('http://localhost:3000/api/v1/login', json=user_login_info)

    response_data = None
    if response.status_code == 200:
        response_data = response.json()
        save_credentials(response_data["accessToken"], "accessToken")
    else:
        response_data = {
            "error": "Failed to connect to the server",
            "status_code": response.status_code,
            "response_text": response.text
        }

    return response_data