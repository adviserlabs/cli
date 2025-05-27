import re

def validate_password(password):
    """Validate password for a minimum length and complexity."""
    password_complexity_failure = False
    messages = []

    if len(password) < 8:
        messages.append("Password must be at least 8 characters long.")
        password_complexity_failure = True
    if not re.search(r'[A-Z]', password):
        messages.append("Password must contain at least one uppercase letter.")
        password_complexity_failure = True
    if not re.search(r'[a-z]', password):
        messages.append("Password must contain at least one lowercase letter.")
        password_complexity_failure = True
    if not re.search(r'[0-9]', password):
        messages.append("Password must contain at least one digit.")
        password_complexity_failure = True
    if not re.search(r'[\W_]', password):
        messages.append("Password must contain at least one special character.")
        password_complexity_failure = True

    if password_complexity_failure:
        for message in messages:
            print(message)
        return False
    
    return True