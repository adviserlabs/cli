# adviser CLI

A Python CLI packaged into a single binary with Pyoxidizer.

## Installing / Getting Started
To clone this repository along with the private-skypilot submodule, run this command:
```
git clone --recurse-submodules git@github.com:adviserlabs/cli.git
git submodule update --init --recursive
```

After cloning the repository, run the commands below:
```
# Recommended: use a new conda env to avoid package conflicts.
# SkyPilot requires 3.7 <= python <= 3.11.
conda create -y -n sky python=3.10
conda activate sky

cd private_skypilot
pip install -e ".[aws]"
```

## Building the Binary
Run this:
```
# if it asks for a password, this is you Github access token
# you generate that from your personal settings, developer section
pip install skypilot@git+https://github.com/adviserlabs/private_skypilot.git
pip install pyinstaller
pyinstaller cli.py

# to test the built CLI
./dist/cli/cli
```

## AWS cloud account setup
To get the **AWS access** key required by `aws configure`, please go to the
[AWS IAM Management Console](https://us-east-1.console.aws.amazon.com/iam/home?region=us-east-1#/security_credentials)
and click on the 'Access keys' dropdown (detailed instructions [here](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html#Using_CreateAccessKey)).
The **Default region name [None]:** and **Default output format [None]:** fields are optional and can be left blank to choose defaults.

```
# Install boto
pip install boto3

# Configure your AWS credentials
aws configure
```

To use AWS IAM Identity Center (AWS SSO), see [here](https://skypilot.readthedocs.io/en/latest/cloud-setup/cloud-auth.html#aws-sso) for instructions.

**Optional**: To create a new AWS user with minimal permissions for SkyPilot,
see [AWS User Creation](https://skypilot.readthedocs.io/en/latest/cloud-setup/cloud-permissions/aws.html#cloud-permissions-aws).

## Azure
Install dependencies:

```
conda activate sky
brew install az
pip install skypilot[azure]
az login
# subscription ID comes from Azure subscriptions page
az account set -s a32a7eeb-328a-4a8f-ac17-5f5073175305
```

## Verifying cloud access
After installation, run `sky check` to verify that credentials are correctly set up:
```
sky check
```

If you've done it right, you should see at the very end at least:
```
Enabled clouds
  AWS
  Azure
```

## Skypilot Code Access Test
Navigate to the root of the repository and run `python3 skytest.py` to ensure that we have access to functions within skypilot's codebase:
```
# To perform this test, navigate to private_skypilot/sky/task.py and uncomment the test function on lines 46-47
python3 skytest.py
```

## Proper git pull command
To pull this repository along with the private_skypilot submodule, run this command:
```
git pull --recurse-submodules
git submodule update --recursive --remote
```
