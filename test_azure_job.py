import os

output_dir = "test_output"
output_file = os.path.join(output_dir, "output.txt")

if not os.path.exists(output_dir):
  os.makedirs(output_dir)

with open(output_file, "w") as file:
  file.write("Hello, World!")