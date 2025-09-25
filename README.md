# Adviser CLI - Go Implementation

This is a Go implementation of the Adviser CLI, providing the same commands and
structure as the Python version.

## Structure

The Go implementation uses the [Cobra](https://github.com/spf13/cobra) library
for command-line interfaces.

## Building

Prerequisites:

```bash
go get github.com/adviserlabs/cli/golang
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

Use the provided Makefile to build the CLI:

```bash
make fmt           # Format the code
make lint          # Run linting
make test          # Run tests
make build         # Build the binary
  make mac         # Build only Mac binaries
  make linux       # Build only Linux binaries
  make win         # Build only Windows binaries
make sign          # Sign the built binaries
  make sign-darwin # Sign the Mac binaries
make clean         # Clean build artifacts
make all           # Run all tasks
```

The binary will be built in the `build/` directory. To run it:

```bash
./build/adviser-<yourOwnArch>
```

## Deploying to S3 for Public Downloads

From the main webpage for the repository in GitHub, navigate to
Actions -> Release a new CLI Version ->
Run workflow -> Run workflow.

One-click deploy! 🚀

## Development

Setup .env:

```bash
# this client
LOG_LEVEL=DEBUG

## localdev
#ACP_URL=http://localhost:8000
#AIML_URL=http://localhost:5019

## stage
#ACP_URL=https://acp.stage.adviser.sh
#AIML_URL=https://aiml.stage.adviser.sh

# prod
ACP_URL=https://acp.prod.adviser.sh
AIML_URL=https://aiml.prod.adviser.sh
```

Setup Stripe mock service for testing if needed: See docs [here](https://github.com/adviserlabs/adviser-fe/blob/3dbc7b206b6b0a86ed699ffd6d78ed7501cc577b/README.md?plain=1#L61-L86)

# CLI Documentation

The CLI generates its own documentation in Markdown format. Run:

```bash
adviser cli docs > clidocs.md
```

The results are as follows:

Adviser CLI

### Synopsis

Command line interface for the Adviser platform

```
adviser [flags]
```

### Options

```
  -h, --help   help for adviser
```

---

## aisuggest


Suggest infrastructure based on workdir analysis

### Synopsis

Analyze the workdir and suggest appropriate infrastructure for running tasks. You can specify a preferred cloud provider using the --cloud flag (aws, azure, gcp).

```
adviser aisuggest [flags]
```

### Options

```
      --cloud string       Cloud provider (AWS, Azure, GCP) (default "aws")
      --cpu-est int        CPU intensity estimate (0-100) (default 5)
      --gpu-est int        GPU intensity estimate (0-100) (default 5)
  -h, --help               help for aisuggest
      --libraries string   Comma-separated list of additional libraries
      --location string    Preferred location (default "Austin")
      --net-est int        Network intensity estimate (0-100) (default 5)
      --ram-est int        RAM intensity estimate (0-100) (default 5)
      --storage-est int    Storage intensity estimate (0-100) (default 5)
      --workdir string     Working directory to analyze
```

---

## billing


Commands related to billing

### Synopsis

Commands for managing payment methods and billing information

```
adviser billing [flags]
```

### Options

```
  -h, --help   help for billing
```

---

## billing create


Create a payment method

### Synopsis

Add a new payment method to your account

```
adviser billing create [flags]
```

### Options

```
  -h, --help   help for create
```

---

## billing list

List payment methods

### Synopsis

Display all payment methods associated with your account

```
adviser billing list [flags]
```

### Options

```
  -h, --help   help for list
```

---

## cli

CLI-related commands

### Synopsis

Commands related to the CLI itself, such as version, platform info, and updating

```
adviser cli [flags]
```

### Options

```
  -h, --help   help for cli
```

---

## cli docs

Generate documentation for all commands in Markdown format

### Synopsis

Generate comprehensive documentation for all commands and subcommands in Markdown format

```
adviser cli docs [flags]
```

### Options

```
  -h, --help   help for docs
```

---

## cli info


Adviser compiled for/running on.

### Synopsis

Info including platform (eg Mac/ARM64, Windows/AMD64) the binary was compiled for and is running on, version, and other info we deem useful.

```
adviser cli info [flags]
```

### Options

```
  -h, --help   help for info
```

---

## cli update

Update the CLI to the latest version

### Synopsis

Downloads and installs the latest version of the Adviser CLI

```
adviser cli update [flags]
```

### Options

```
  -h, --help   help for update
```

---

## cluster

Commands related to clusters

### Synopsis

Commands for creating, listing, and deleting clusters

```
adviser cluster [flags]
```

### Options

```
  -h, --help   help for cluster
```

---

## cluster create

Create a cluster

### Synopsis

Create a new cluster on the specified Cloud, Region, with optional workdir and setup commands to help configure the cluster

```
adviser cluster create [flags]
```

### Options

```
      --cloud string           Cloud provider (aws, azure, gcp)
  -h, --help                   help for create
      --instance-type string   Instance type for the cluster
      --region string          Region for the cluster
      --setup string           Setup command to run in the cluster
      --storage-size string    Size of storage to provision (e.g. '1TB', '500GB', '1MiB')
      --workdir string         Working directory to upload to the cluster
```

---

## cluster delete

Delete a cluster

### Synopsis

Delete a cluster by ID

```
adviser cluster delete [flags]
```

### Options

```
  -h, --help        help for delete
      --id string   Cluster ID to delete
```

---

## cluster list

List clusters

### Synopsis

List all clusters, optionally including deleted/used ones, with filtering options

```
adviser cluster list [flags]
```

### Options

```
      --cloud string           Filter clusters by cloud provider (substring match)
  -h, --help                   help for list
      --num-nodes int          Filter clusters by minimum number of nodes
      --instance-type string   Filter clusters by instance type (substring match)
      --output string          Output format: table, json, or csv (default: table) (default "table")
      --region string          Filter clusters by region (substring match)
      --status string          Filter clusters by status (comma-separated list for multiple statuses, eg 'ready,down', or 'all' to show all statuses)
```

---

## cluster status

Update cluster status (PENDING, INUSE, DELETED, READY)

### Synopsis

Update the status of a cluster.

Suggested statuses: PENDING, INUSE, DELETED, READY

Example: adviser cluster status --id=1234 READY

```
adviser cluster status --id=N STATUS [flags]
```

### Options

```
  -h, --help        help for status
      --id string   Cluster ID to update
```

---

## completion

Generate the autocompletion script for the specified shell

### Synopsis

Generate the autocompletion script for adviser for the specified shell.
See each sub-command's help for details on how to use the generated script.


### Options

```
  -h, --help   help for completion
```

---

## completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(adviser completion bash)

To load completions for every new session, execute once:

#### Linux:

	adviser completion bash > /etc/bash_completion.d/adviser

#### macOS:

	adviser completion bash > $(brew --prefix)/etc/bash_completion.d/adviser

You will need to start a new shell for this setup to take effect.

```
adviser completion bash
```

### Options

```
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
```

---

## completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	adviser completion fish | source

To load completions for every new session, execute once:

	adviser completion fish > ~/.config/fish/completions/adviser.fish

You will need to start a new shell for this setup to take effect.

```
adviser completion fish [flags]
```

### Options

```
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
```

---

## completion powershell

Generate the autocompletion script for powershell

### Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	adviser completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

```
adviser completion powershell [flags]
```

### Options

```
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
```

---

## completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(adviser completion zsh)

To load completions for every new session, execute once:

#### Linux:

	adviser completion zsh > "${fpath[1]}/_adviser"

#### macOS:

	adviser completion zsh > $(brew --prefix)/share/zsh/site-functions/_adviser

You will need to start a new shell for this setup to take effect.


```
adviser completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

---

## invite

Invite users to your organization

### Synopsis

Invite new users to join your organization on the Adviser platform

```
adviser invite [flags]
```

### Options

```
      --email string   Email of the user to invite
  -h, --help           help for invite
      --name string    Name of the user to invite
```

---

## job

Commands related to jobs

### Synopsis

Commands for listing and downloading jobs

```
adviser job [flags]
```

### Options

```
  -h, --help   help for job
```

---

## job download

Download job results

### Synopsis

Download results from a completed job

```
adviser job download [job_id] [flags]
```

### Options

```
      --destination string   Destination directory to save downloaded files
  -h, --help                 help for download
```

---

## job list

List jobs

### Synopsis

List all jobs

```
adviser job list [flags]
```

### Options

```
      --cluster string              Filter jobs by cluster name (substring match)
  -h, --help                        help for list
      --region string               Filter jobs by region (substring match)
      --since string                Show jobs from this far back (e.g., '8h30m', '1d16h', '2 days 18 hours'). Defaults to 24h if not specified
      --status string               Filter jobs by status ('all' or 'any' to show all statuses)
      --timestamps                  Show raw timestamps instead of relative time
  -z, --timezone string[="local"]   Timezone offset for timestamps (e.g., '+02:30', '-06:00'). Defaults to local timezone if flag is used without value
```

---

## login

Log in to Adviser

### Synopsis

Log in to the Adviser platform with your credentials

```
adviser login [flags]
```

### Options

```
  -h, --help   help for login
```

---

## run

Run a job

### Synopsis

Run a job on an available cluster

```
adviser run [command] [flags]
```

### Options

```
  -c, --clean                  Clean up (shut down) the cluster when job finishes
      --cloud string           Cloud provider (AWS, GCP, Azure)
  -f, --force-create           If existing clusters are all already in-use, create a new cluster
  -h, --help                   help for run
      --id string              Cluster ID of already-running cluster; without this a cluster will be chosen, or created if force-create was passed
      --instance-type string   Instance type to use if creating a cluster
      --mount string           Directory to mount for output of your job
      --region string          Region to use for cloud provider
      --setup string           Setup command to run on the cluster before the main command
      --storage-size string    Size of storage to provision (e.g. '1TB', '500GB', '1MiB')
      --storage-type string    Type of storage to provision
      --workdir string         Working directory for the task
```

---

## signup

Sign up for an Adviser account

### Synopsis

Create a new user account on the Adviser platform

```
adviser signup [flags]
```

### Options

```
  -h, --help   help for signup
```
