import os

def is_valid_directory(parent_dir, directory_to_check):
    # Construct the absolute path of directory_to_check relative to parent_dir
    full_path_to_check = os.path.abspath(os.path.join(parent_dir, directory_to_check))
    
    # Get the absolute path of the parent directory
    parent_dir = os.path.abspath(parent_dir)

    # Check if full_path_to_check exists and is a directory
    if not os.path.isdir(full_path_to_check):
        return False

    # Check if full_path_to_check is within parent_dir
    return os.path.commonpath([parent_dir]) == os.path.commonpath([parent_dir, full_path_to_check])