import argparse
import re
from wsgiref import headers
import requests
import os
from utils.logger import LoggerSingleton
from utils.load_credentials import load_credentials
from utils.validate_credentials import validate_credentials
from datetime import datetime
from private_skypilot.sky.utils import log_utils


def create(args):
    logger = LoggerSingleton.get_logger()
    logger.debug(f"Running billing command with args: {args}")

    parser = argparse.ArgumentParser(description="Billing command parser")
    args = parser.parse_args(args)
    if validate_credentials() != True:
        logger.error("Please log in to run a job")
        return
    
    BACKEND_URL = os.getenv('BACKEND_URL', 'https://api.adviser.sh')
    credentials = load_credentials()

    response = requests.get(f"{BACKEND_URL}/api/v1/payment/org", headers={
        "Authorization": f"Bearer {credentials['accessToken']}"
    })

    if (response.status_code != 200):
        logger.error(f"Failed to get payment methods: {response.json()}")
        return
    payment_methods = response.json()

    if len(payment_methods) > 0:
        logger.info("You already have payment methods set up.")
        logger.info("Here are your existing payment methods:")

        # Create table for clusters
        field_names = ["NAME", "EMAIL", "LAST FOUR NUMBER OF CARD", "EXP MONTH", "EXP YEAR"]
        table = log_utils.create_table(field_names)

        # Populate the table
        for payment_method in payment_methods:
            table.add_row([payment_method['name'], payment_method['email'], payment_method['last4'], payment_method['expMonth'], payment_method['expYear']])
        print(table)
        add_new_payment_method = input("Do you want to add a new payment method? (y/n) ")
        if add_new_payment_method.lower() != 'y':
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
    # Send an API request to backend that creates a new cluster
    response = requests.post(f"{BACKEND_URL}/api/v1/payment/org", json={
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