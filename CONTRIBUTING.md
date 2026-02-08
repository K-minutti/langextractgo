# Contributing to langextractgo

We love contributions! Please read this guide to get started.

## Development Setup

1.  **Fork and Clone**: Fork the repo and clone it locally.
2.  **Go Version**: Ensure you have Go 1.23+ installed.
3.  **Dependencies**: Run `go mod tidy` to install dependencies.

## Running Tests

To run the tests:

```bash
make test
# or
go test ./...
```

## Linting

We use `golangci-lint` to ensure code quality.

```bash
make lint
# or
golangci-lint run ./...
```

## Pull Requests

1.  Create a new branch for your feature or fix.
2.  Write tests for your changes.
3.  Ensure all tests and linters pass.
4.  Submit a Pull Request with a clear description of your changes.

## Coding Style

- Follow standard Go conventions (Effective Go).
- Use `gofmt` (or `goimports`) to format your code.
