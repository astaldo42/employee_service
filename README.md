# Employee Service (Go)

Simple REST service to create and list employees (full name, phone, city) backed by PostgreSQL. Runs via Docker Compose.

## Endpoints
- POST `/employees/` create an employee
- GET `/employees/` list employees
- GET `/healthz` health check

## Run with Docker
```bash
docker compose up --build
# Server: http://localhost:8080
```

## Local dev (Go installed)
```bash
go run ./cmd/server
```

## Tests
- Unit/handler tests (no DB):
```bash
go test ./...
```
- Repository integration test:
```bash
# Start a local postgres or use docker and set TEST_DATABASE_URL, e.g.:
# TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/employees?sslmode=disable
TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/employees?sslmode=disable go test ./internal/repository -run TestRepositoryCRUD -v
```

## Config
- `PORT` (default 8080)
- `DATABASE_URL` (default `postgres://postgres:postgres@db:5432/employees?sslmode=disable`)
- `MIGRATIONS_DIR` (default `migrations`)


