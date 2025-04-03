# adviser CLI

A Python CLI packaged into a single zipfile using Pyinstaller+Zip.

## Dev Env Getting Started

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

pip install -r requirements.txt

cd private_skypilot
pip install -e ".[aws]"
pip install -e ".[azure]"
```

## Building CLI
```bash
# Build standard CLI
make

# On Mac/Linux
export PATH=${path_to_cli_folder}/dist/adviser:$PATH

# Now you can run `adviser -h` to test

# Alternatively, build Docker container
make containercli
# Run the containerized CLI
cd ${dir_where_your_project_is}    # DO THIS! Run the dockerfile from the workdir of your simulation/project
docker run --hostname=vandyhack -v .:/app/homedir -it adviser-cli:latest
```

## Deploying the Containerised CLI
```bash
aws ecr-public get-login-password --region us-east-1 | docker login --username AWS --password-stdin  public.ecr.aws/h0v7t0b7/vandyhack
docker tag adviser-cli:latest  public.ecr.aws/h0v7t0b7/vandyhack/adviser-cli:latest
docker push  public.ecr.aws/h0v7t0b7/vandyhack/adviser-cli:latest
```

## Deploying the CLI
```bash
zipFileName="Adviser-CLI-$(git rev-parse --short HEAD).zip"
( cd dist/ && rm $zipFileName ; zip -r $zipFileName adviser/ )
aws s3 cp dist/$zipFileName s3://adviser-public-bucket/Adviser-CLI-latest.zip
# optionally, copy up the version with the hash included if you need
# to let a customer use some particular commit version
```

Now update the website to point to the Zipfile you just copied to the S3 bucket.

## AWS Cloud Account setup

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

## Access child account on AWS from admin account

1. Click top right dropdown and then click "Switch Role"
   ![step 1](assets/switch-role-step-1.png)
2. Input the account id of the child account and then `OrganizationAccountAccessRole` for IAM role name
   ![alt text](assets/switch-role-step-2.png)
3. Click "Switch Role"

## Azure

Install dependencies:

```
conda activate sky
brew install az
pip install -e ".[azure]"
az login
# subscription ID comes from Azure subscriptions page
az account set -s a32a7eeb-328a-4a8f-ac17-5f5073175305
```

## Supported Instance types with Intel CPU:

### AWS:

```
General Purpose: T2, T3, M4, M5zn, M5n, M5, M6in, M6i, Mac, M7i-flex, M7i
Compute Optimized: C4, C5n, C5, C6in, C6i, C7i-flex, C7i
Memory Optimized: z1d, X1e, X1, X2iezn, X2iedn, X2idn, R4, R5b, R5n, R5, R6in, R6i, R7iz, R7i,
Accelerated Computing: VT1, F1, DL2q, DL1, Inf1, Trn1, G3, G4dn, P2, P3, P4
Storage Optimized: H1, D2, D3en, D3, I3en, I3, I4i
HPC Optimized: Hpc6id
```

### Azure

```
General purpose compute (D-series): Dv3, Dv4, Ddv4, Dv5, Ddv5
Optimized for in-memory applications (E-series): Ev4, Edv4, Ev5, Edv5
Compute optimized VMs (F-series): Fsv2-series
Memory and storage optimized VMs (G-series): All G-series VMs
HPC VMs (H-series): HC VMs
Storage optimized VMs (Ls-Series): Ls-series VMs
Memory optimized VMs (M-series):
Largest memory optimized VMs (Mv2-Series): Mv2-series VMs
GPU enabled VMs (N-Series): -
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

## Demo

```
# if cluster does not already exist...
adviser  cluster  create  --cloud=azure

# pay attention to the cluster ID, say it's 5...

# now run a job on it:
adviser  run  --cluster=5 --cloud=azure  "ls -al"
```

## Generating the Documenation
```bash
export PYTHONPATH=`pwd`
sphinx-build  -M  html  docs/   docs/
# view them locally
open docs/html/index.html
# or send them somewhere?
rsync      -e "ssh -i ~/.adviser/Adviser-Website.pem"     -atuv  docs/html/  ubuntu@3.131.97.209:/usr/local/lsws/Example/html/clidocs/
```

