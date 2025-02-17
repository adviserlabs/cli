import argparse
import re
import requests
import os
from utils.logger import LoggerSingleton
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from datetime import datetime


def create(args):
    logger = LoggerSingleton.get_logger()
    logger.debug(f"Running billing command with args: {args}")

    parser = argparse.ArgumentParser(description="Billing command parser")
    args = parser.parse_args(args)
    if validate_credentials() != True:
        logger.error("Please log in to run a job")
        return
    
    payment_method_info = {}
    

    def is_valid_card_number(card_number):
        return re.fullmatch(r"\d{13,19}", card_number) is not None

    def is_valid_expiry(month, year):
        current_year = datetime.now().year
        return month.isdigit() and year.isdigit() and 1 <= int(month) <= 12 and int(year) >= current_year

    def is_valid_cvc(cvc):
        return re.fullmatch(r"\d{3,4}", cvc) is not None

    def is_valid_email(email):
        return re.fullmatch(r"[^@\s]+@[^@\s]+\.[^@\s]+", email) is not None

    payment_method_info = {}
    while True:
        card_number = input("Enter your credit card number: ")
        if is_valid_card_number(card_number):
            payment_method_info['card_number'] = card_number
            break
        print("Invalid card number. It must be 13-19 digits long.")

    while True:
        exp_month = input("Enter expiration month (MM): ")
        exp_year = input("Enter expiration year (YYYY): ")
        if is_valid_expiry(exp_month, exp_year):
            payment_method_info['exp_month'] = exp_month
            payment_method_info['exp_year'] = exp_year
            break
        print("Invalid expiration date. Ensure the month is 1-12 and the year is not in the past.")

    while True:
        cvc = input("Enter CVC: ")
        if is_valid_cvc(cvc):
            payment_method_info['cvc'] = cvc
            break
        print("Invalid CVC. It must be 3 or 4 digits.")

    payment_method_info['name'] = input("Enter name on card: ")

    while True:
        email = input("Enter email: ")
        if is_valid_email(email):
            payment_method_info['email'] = email
            break
        print("Invalid email format. Please enter a valid email address.")

    print("Payment details collected successfully!")


    logger.debug(f"Payment method info: {payment_method_info}")

    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    credentials = load_credentials()
    # Send an API request to backend that creates a new cluster
    response = requests.post(f"{BACKEND_URL}/api/v1/user/payment", json={
        "cardNumber": payment_method_info['card_number'],
        "expMonth": payment_method_info['exp_month'],
        "expYear": payment_method_info['exp_year'],
        "cvc": payment_method_info['cvc'],
        "name": payment_method_info['name'],
        "email": payment_method_info['email']
    }, headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error(f"Failed to create payment method: {response.json()}")
        return
    payment_method = response.json()["paymentMethod"]

    logger.info(f"Payment method created successfully")
    logger.debug(f"Created payment method: {payment_method}")