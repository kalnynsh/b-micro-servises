# Account Service

Microservice for managing user`s accounts with support gRPC and Kafka.

## Quick start

### Requirements

- Go 1.25+
- PostgreSQL
- Apache Kafka

### Install dependencies

```bash
make deps
```

### Environment

Copy existing .env.example into .env in root of project:

```bash
cp .env.example .env
```

### Run

#### Local development

```bash
make run

make run-only
```

#### Docker

```bash
docker build -t account-service .

docker run -p 50051:50051 --env-file .env account-service
```

### Developer cli commands

```bash
make fmt

make lint

make test

make test-coverage

make clean

make help
```
