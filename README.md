# User Age API

A REST API built with GoFiber, PostgreSQL, SQLC, go-playground/validator, and
Uber Zap. It stores each user's date of birth and calculates age at read time,
so age is never persisted or allowed to become stale.

## Features

- Create, fetch, update, delete, and list users
- Dynamic age calculation using Go's `time` package
- PostgreSQL access generated from SQL with SQLC
- Structured validation and JSON errors
- Structured Zap request and action logging
- Request ID response header and request-duration logging
- Pagination on `GET /users`
- Graceful shutdown
- `.env` configuration for a local or cloud PostgreSQL database
- Unit tests for age calculation, including birthday boundaries

## Project Structure

```text
cmd/server/          application entry point
config/              environment configuration
db/migrations/       PostgreSQL migrations
db/queries/          SQLC query definitions
db/sqlc/             checked-in SQLC generated code
internal/handler/    Fiber HTTP handlers
internal/repository/ PostgreSQL repository
internal/service/    business logic and age calculation
internal/routes/     route registration
internal/middleware/ request ID and request logging
internal/models/     domain and API models
internal/logger/     Zap configuration
```

## Setup

Requirements:

- Go 1.23+
- A PostgreSQL database, local or cloud-hosted
- SQLC only if regenerating `db/sqlc`

Create `.env` from the example and set your cloud PostgreSQL connection URL:

```bash
cp .env.example .env
```

```dotenv
PORT=8080
DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DATABASE?sslmode=require
LOG_LEVEL=info
```

The application loads `.env` automatically. The file is ignored by Git so the
database credentials are not committed.

The server applies the idempotent `users` table migration on startup. The SQL
file remains available in `db/migrations` for manual migration workflows.

Run the server:

```bash
go run ./cmd/server
```

Check the service:

```bash
curl http://localhost:8080/health
```

## API

### Create a User

```bash
curl -i -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

Returns `201 Created`:

```json
{"id":1,"name":"Alice","dob":"1990-05-10"}
```

### Get a User

```bash
curl -i http://localhost:8080/users/1
```

Returns `200 OK`, with age calculated when the request is handled:

```json
{"id":1,"name":"Alice","dob":"1990-05-10","age":36}
```

### Update a User

```bash
curl -i -X PUT http://localhost:8080/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

### Delete a User

```bash
curl -i -X DELETE http://localhost:8080/users/1
```

Returns `204 No Content`.

### List Users

```bash
curl -i 'http://localhost:8080/users?page=1&limit=20'
```

The response remains a JSON array. Pagination metadata is returned in the
`X-Page` and `X-Limit` headers. `limit` defaults to 20 and is capped at 100.

Every response also includes `X-Request-ID`. An incoming `X-Request-ID` is
preserved; otherwise, the API generates one.

## Error Format

Errors use a consistent envelope:

```json
{
  "error": {
    "code": "validation_error",
    "message": "request validation failed",
    "details": {
      "dob": "must use YYYY-MM-DD format"
    }
  }
}
```

The API returns `400` for malformed input, `404` for an unknown user, and `500`
for unexpected server or database failures.

## SQLC

The generated package is checked in so consumers can build immediately.
After editing a query or schema, regenerate it with:

```bash
sqlc generate
```

## Tests

```bash
go test ./...
```

To collect coverage:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```
