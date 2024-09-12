import time
def add_store_with_retries(storage, storage_type):
    max_retry = 10
    base_wait_time = 2  # Initial wait time in seconds

    for i in range(max_retry):
        try:
            storage.add_store(storage_type)  # Transfers data from local to S3
            break  # Exit loop if successful
        except Exception as e:
            wait_time = base_wait_time * (2 ** i)  # Exponential backoff
            print(f"Attempt {i + 1} failed: {e}. Retrying in {wait_time} seconds...")
            
            if i < max_retry - 1:  # Ensure wait only happens if there are retries left
                time.sleep(wait_time)
            else:
                print("Max retries reached. Exiting.")
