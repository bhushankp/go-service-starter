# Go Service Starter

[![Go CI](https://github.com/bhushankp/go-service-starter/actions/workflows/ci.yaml/badge.svg?branch=master)](https://github.com/bhushankp/go-service-starter/actions/workflows/ci.yaml)

A small task management REST API built with Go's standard `net/http` package. It focuses on HTTP routing, request validation, repository interfaces, safe access to shared data, and testing without external dependencies.

## Architecture

```mermaid
flowchart TD
    Client["HTTP client"] --> Middleware["Request logging middleware"]
    Middleware --> Router["net/http ServeMux"]
    Router --> Health["Health handler"]
    Health --> HealthService["Health service"]
    HealthService --> HealthRepository["Health repository"]
    Router --> Tasks["Task handler"]
    Tasks --> Repository["TaskRepository interface"]
    Repository --> Memory["In-memory task repository (sync.RWMutex)"]
```

The task handler depends on the `TaskRepository` interface instead of the concrete storage implementation. The in-memory repository protects the task slice and ID counter with `sync.RWMutex`. Its list operation returns a copy of the stored slice so callers cannot modify shared state directly.

## Requirements

- Go 1.25 or later
- Docker (optional, for running the service in a container)

## Run locally

```bash
go run .
```

The server listens on port `8080`. Check that it is running:

```bash
curl http://localhost:8080/health
```

## API endpoints

| Method | Endpoint | Success status | Purpose |
|---|---|---|---|
| GET | `/health` | 200 | Health check |
| POST | `/tasks` | 201 | Create a task |
| GET | `/tasks` | 200 | List tasks |
| GET | `/tasks/{id}` | 200 | Retrieve a task |
| PUT | `/tasks/{id}` | 200 | Update a task |
| DELETE | `/tasks/{id}` | 204 | Delete a task |

### Create and update a task

```bash
curl -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Learn Go REST APIs"}'

curl -X PUT http://localhost:8080/tasks/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Practice API testing","status":"in-progress"}'
```

Both create and update reject missing or whitespace-only titles. Task handlers return a consistent JSON error body for invalid requests and missing tasks:

```json
{"error":"title is required"}
```

## Run with Docker

```bash
docker build -t go-service-starter .
docker run --rm -p 8080:8080 go-service-starter
```

The multi-stage Dockerfile builds a Linux Go binary and runs it in a smaller Alpine image as a dedicated non-root user.

## Testing and CI

```bash
go test -v ./...
go test -race ./...
go vet ./...
gofmt -l .
```

The HTTP handler tests use `httptest` to exercise task CRUD, validation, JSON error responses, and HTTP status codes. GitHub Actions runs formatting checks, `go vet`, unit tests and the race detector for pushes and pull requests targeting `master`.

## Current limitations

Task data is stored in memory and is lost when the service restarts. Database persistence and authentication are outside the scope of this starter project. The service is intended as a small backend learning and development example, not a production deployment.
