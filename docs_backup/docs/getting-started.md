---
id: getting-started
title: Getting Started
---

# Getting Started with S4S Backend

This guide will help you set up and run the S4S Backend service locally for development.

## Prerequisites

- Go 1.19 or higher
- Docker and Docker Compose
- PostgreSQL 13+
- Git

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/ncodeGroup/s4s-backend.git
   cd s4s-backend
   ```

2. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

3. Update the `.env` file with your configuration.

## Running with Docker

The easiest way to run the application is using Docker Compose:

```bash
docker-compose up -d
```

This will start:
- PostgreSQL database
- S4S Backend service

## Running Locally

1. Start the database:
   ```bash
   docker-compose up -d postgres
   ```

2. Run database migrations:
   ```bash
   go run cmd/migrate/main.go
   ```

3. Start the server:
   ```bash
   go run cmd/server/main.go
   ```

The API will be available at `http://localhost:8080`

## Verifying the Installation

You can check if the service is running by making a request to the health check endpoint:

```bash
curl http://localhost:8080/api/v1/health
```

You should receive a response like:

```json
{
  "status": "ok",
  "time": "2023-11-20T10:30:00Z"
}
```

## Next Steps

- [API Reference](./api/authentication.md)
- [Deployment Guide](./deployment.md)
