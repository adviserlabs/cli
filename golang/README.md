# Adviser CLI - Go Implementation

This is a Go implementation of the Adviser CLI, providing the same commands and
structure as the Python version.

## Structure

The Go implementation uses the [Cobra](https://github.com/spf13/cobra) library
for command-line interfaces, providing a similar structure to the Python
version but with idiomatic Go patterns.

## Commands

The CLI supports the following commands:

- `adviser cluster` - Create, list, or delete clusters
  - `adviser cluster create` - Create a new cluster
  - `adviser cluster list` - List all clusters
  - `adviser cluster delete` - Delete a cluster by ID
- `adviser job` - Commands related to jobs
  - `adviser job ls` - List all jobs
  - `adviser job download` - Download results from a job
- `adviser run` - Run a job on a cluster
- `adviser login` - Log in to the Adviser platform
- `adviser signup` - Create an account on the Adviser platform
- `adviser invite` - Invite users to your organization
- `adviser billing` - Commands related to billing
  - `adviser billing create` - Add a payment method

## Building

Prerequisites:

```bash
go get github.com/adviserlabs/cli/golang

go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

Use the provided Makefile to build the CLI:

```bash
make fmt        # Format the code
make lint       # Run linting
make test       # Run tests
make build      # Build the binary
  make mac        # Build only Mac binaries
  make linux      # Build only Linux binaries
  make win        # Build only Windows binaries
make clean      # Clean build artifacts
make all        # Run all tasks
```

The binary will be built in the `build/` directory. To run it:

```bash
./build/adviser [cmd]
```

## Deploying to S3 for Public Downloads

Will copy all Darwin/Linux/Windows binaries to s3://adviser-public-bucket/

```bash
# make sure you first did `make build`
make deploy
```

## Development

You can set debug mode by editing .env. This is also where you can specify the legacy API
and ACP API URLs.

```bash
LOG_LEVEL=DEBUG
#BACKEND_URL=http://localhost:3000
#ACP_URL=http://localhost:8000
#AIML_URL=http://localhost:5019
BACKEND_URL=https://api.adviser.sh
ACP_URL=https://acp.adviser.sh
AIML_URL=https://aiml.adviser.sh
```
