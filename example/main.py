import os

# Define the content to write to the file
content = 'print("hello skypilot")'

# Define the directory and filename
directory = 'src'
filename = 'output.py'

# Create the directory if it doesn't exist
os.makedirs(directory, exist_ok=True)

# Define the full path to the file
filepath = os.path.join(directory, filename)

# Write the content to the file
with open(filepath, 'w') as file:
    file.write(content)

print(f'Successfully wrote to {filepath}')