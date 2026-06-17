# Go User Management API

A RESTful API built in Go for managing users with dynamic age calculation from date of birth.

## Tech Stack

| Component | Technology |
|---|---|
| HTTP Framework | [GoFiber](https://gofiber.io/) v2 |
| Database | PostgreSQL 16 |
| DB Access | [SQLC](https://sqlc.dev/) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Validation | [go-playground/validator](https://github.com/go-playground/validator) v10 |
| Containerization | Docker + Docker Compose |

## Project Structure

```
.
├── cmd/server/main.go          # Application entry point
├── config/config.go            # Environment configuration
├── db/
│   ├── migrations/             # SQL migration files
│   ├── query/query.sql         # SQLC query definitions
│   └── sqlc/                   # SQLC generated code
├── internal/
│   ├── handler/                # HTTP request handlers
│   ├── repository/             # Database access layer (interface + impl)
│   ├── service/                # Business logic + age calculation
│   ├── routes/                 # Route registration
│   ├── middleware/             # Request ID + request logger
│   ├── models/                 # Request/response DTOs
│   └── logger/                 # Zap logger initialization
├── docker-compose.yml
├── Dockerfile
├── sqlc.yaml
└── .env
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.23+
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose
- [SQLC](https://docs.sqlc.dev/en/latest/overview/install.html) (for regenerating DB code)

## Quick Start (Docker)

The easiest way to run the project:

```bash
# Start PostgreSQL + API server
docker-compose up --build

# The API will be available at http://localhost:3000
```

The database migration is auto-applied on startup via the init script in Docker Compose.

## Local Development

```bash
# 1. Start PostgreSQL (via Docker or locally)
docker-compose up db -d

# 2. Apply the migration
psql -h localhost -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql

# 3. Copy and configure environment
cp .env.example .env   # or just use the existing .env

# 4. Install dependencies
go mod tidy

# 5. Run the server
go run ./cmd/server
```

## API Endpoints

### Create User
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "dob": "1990-05-10"}'
```
**Response** (201 Created):
```json
{"id": 1, "name": "Alice", "dob": "1990-05-10"}
```

### Get User by ID
```bash
curl http://localhost:3000/users/1
```
**Response** (200 OK):
```json
{"id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36}
```

### List All Users (with pagination)
```bash
curl "http://localhost:3000/users?page=1&limit=10"
```
**Response** (200 OK):
```json
[
  {"id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36}
]
```

### Update User
```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Updated", "dob": "1991-03-15"}'
```
**Response** (200 OK):
```json
{"id": 1, "name": "Alice Updated", "dob": "1991-03-15"}
```

### Delete User
```bash
curl -X DELETE http://localhost:3000/users/1
```
**Response**: `204 No Content`

### Health Check
```bash
curl http://localhost:3000/health
```
**Response** (200 OK):
```json
{"status": "ok"}
```

## Running Tests

```bash
go test ./... -v
```

## Regenerating SQLC Code

```bash
sqlc generate
```

## Design Decisions

1. **Age calculated dynamically** — Not stored in the database. Computed on every GET request using Go's `time` package. Handles leap year birthdays correctly (Feb 29 → age increments on March 1 in non-leap years).

2. **Clean architecture** — Handler → Service → Repository layers with interface-based dependency injection. The service layer can be unit-tested without a database.

3. **Structured logging** — Every request is logged with a unique `X-Request-Id`, HTTP method, path, status code, and duration. Useful for debugging in production.

4. **Graceful shutdown** — On SIGINT/SIGTERM, the server stops accepting new connections and waits for in-flight requests to complete before shutting down.

5. **Input validation at the boundary** — All user input is validated at the handler layer using `go-playground/validator`. Invalid data never reaches the service or database.

6. **Consistent error responses** — All errors return structured JSON with `error` and `message` fields. Internal errors never leak implementation details.
