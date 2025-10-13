# clwd

[![Deploy API](https://github.com/jevon/clwd/actions/workflows/deploy-api.yml/badge.svg)](https://github.com/jevon/clwd/actions/workflows/deploy-api.yml)

Cloud development environments on demand.

## Overview

clwd is a command-line tool that provisions isolated cloud development environments on Hetzner Cloud. Each environment gets:

- Pre-configured Ubuntu LTS instance
- Automatic HTTPS via Caddy
- DNS at `<project>.clwd.run`
- Secure SSH access
- `/app` directory for your code

## Status

🚧 **Work in Progress** - Currently in early development (M0 milestone).

See [ROADMAP.md](ROADMAP.md) for detailed implementation plan.

## Architecture

This is a monorepo containing:

- **api/** - Control plane API server (Go)
- **cli/** - Command-line client (Go)
- **image/** - Packer configuration for golden image
- **infra/** - Infrastructure deployment configs

## Development

### Prerequisites

- Go 1.24 or later
- Packer (for image builds)
- Hetzner Cloud account and API token

### Building

```bash
# Build CLI
cd cli
go build -o clwd

# Build API
cd api
go build -o clwd-api
```

### Running

```bash
# Run API server
cd api
./clwd-api

# Use CLI (once implemented)
cd cli
./clwd init my-project
./clwd list
./clwd open my-project
./clwd destroy my-project
```

### Testing

```bash
# Run all tests
cd cli && go test -v ./...
cd api && go test -v ./...

# Run with coverage
go test -v -race -coverprofile=coverage.out ./...
```

### Linting

```bash
# Using golangci-lint
cd cli && golangci-lint run
cd api && golangci-lint run
```

## Project Structure

```
.
├── api/              # Control plane API
│   ├── main.go       # API server entry point
│   └── go.mod        # API dependencies
├── cli/              # CLI client
│   ├── main.go       # CLI entry point
│   └── go.mod        # CLI dependencies
├── image/            # Packer image definitions
├── infra/            # Infrastructure configs
├── .github/          # CI workflows and Dependabot
├── ROADMAP.md        # Implementation roadmap
└── CLAUDE.md         # Claude Code guidance
```

## Contributing

This is an early-stage project. See [ROADMAP.md](ROADMAP.md) for planned milestones.

## License

TBD
