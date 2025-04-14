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
# Format the code
make fmt

# Run linting
make lint

# Run tests
make test

# Build the binary
make build

# Clean build artifacts
make clean

# Run all tasks
make all
```

The binary will be built in the `build/` directory. To run it:

```bash
./build/adviser [cmd]
```

## Development

This is a stub implementation with placeholder functions. Each command has a
TODO comment summarizing what it should do, and will print a debug message to
the console during runtime.

To implement a command, fill in the code in the corresponding file in the `cmd/` directory.

