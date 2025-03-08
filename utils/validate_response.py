from utils.logger import LoggerSingleton

def validate_response(response):
    logger = LoggerSingleton.get_logger()
    if (response.status_code >= 200 and response.status_code < 300):
        return True
    
    if (response.status_code == 402):
        error = response.json()
        logger.error(f"Payment required: {error['error']}")
    elif (response.status_code == 401 or response.status_code == 403):
        logger.error("Unauthorized. Please log in and try again.")
    elif (response.status_code == 404):
        logger.error(f"Resource not found")
    else:
        logger.error("Server reported an error. Please try again later or contact support.")
    return False