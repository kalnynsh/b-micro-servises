# Auth Service

Microservice for manage user's accounts. Used gRPC and Kafka.

## Quick start

### Go version

- Go 1.26+

### Download dependencies

```bash
make deps
```

### Environment setup

Make `.env` file from project's root:

```bash
cp .env.example .env
```

### Run

#### Local development

```bash
# Build and run
make run

# Or run only
make run-only
```

#### Docker

```bash
# Docker build
docker build -t account-service .

# Docker run
docker run -p 50051:50051 --env-file .env account-service
```

### Useful commands

```bash
# Code formatting
make fmt

# Linting
make lint

# Tests
make test

# Test coverage
make test-coverage

# Cleaning up build artifacts
make clean

# Show all available commands
make help
```
