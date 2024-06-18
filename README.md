# adviser CLI

## Installing / Getting Started

After cloning the repository, run the commands below:
```
# Recommended: use a new conda env to avoid package conflicts.
# SkyPilot requires 3.7 <= python <= 3.11.
conda create -y -n sky python=3.10
conda activate sky

cd private-skypilot
pip install -e ".[aws]"
```

## Verifying cloud access

After installation, run `sky check` to verify that credentials are correctly set up:
```
sky check
```

## Skypilot code access test

Navigate to the root of the repository and run `python3 skytest.py` to ensure that we have access to functions within skypilot's codebase:
```
# To perform this test, navigate to private-skypilot/sky/task.py and uncomment the test function on lines 46-47
python3 skytest.py
```