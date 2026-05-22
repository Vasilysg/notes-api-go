# Notes REST API (Go)

A REST API for managing notes, built in Go using a clean architecture approach.

Architecture: Handler → Service → Repository (Clean Architecture approach).

By default, the application uses file-based storage. PostgreSQL support is available via configuration.

---

## Features

- CRUD operations for notes
- Clean architecture with layered separation
- Thread-safe file storage (`sync.RWMutex`)
- Graceful shutdown
- Middleware: logging and recovery
- PostgreSQL support (`pgx`)

---

## Tech Stack

- Go 1.22+
- net/http
- PostgreSQL (optional)
- Docker

---

## Getting Started

### Run with file storage (default)

```bash
git clone https://github.com/Vasilysg/notes-api-go.git
cd notes-api-go
go run cmd/api/main.go
```

Server will start at:

```text
http://localhost:8080
```

---

## Running with PostgreSQL

### 1. Start PostgreSQL

```bash
docker run --name notes-postgres \
  -e POSTGRES_PASSWORD=mysecretpassword \
  -e POSTGRES_DB=notes_db \
  -p 5432:5432 \
  -d postgres
```

---

### 2. Create schema

#### Option A: using migrate

```bash
migrate -path migrations \
  -database "postgres://postgres:mysecretpassword@localhost:5432/notes_db?sslmode=disable" up
```

#### Option B: manually

```bash
docker exec -it notes-postgres psql -U postgres -d notes_db
```

```sql
CREATE TABLE notes (
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL
);
```

---

### 3. Run application

```bash
export DB_DSN="postgres://postgres:mysecretpassword@localhost:5432/notes_db?sslmode=disable"

go run cmd/api/main.go
```

If `DB_DSN` is not set, the application falls back to file storage.

---

## Run with Docker Compose

You can run the application together with PostgreSQL using Docker Compose.

### Prerequisites

- Docker installed
- Docker Compose installed
- `.env` file in the project root

Example `.env`:

```env
POSTGRES_PASSWORD=mysecretpassword
POSTGRES_DB=notes_db
```

### Steps

Clone the repository:

```bash
git clone https://github.com/Vasilysg/notes-api-go.git
cd notes-api-go
```

Create a `.env` file (if it does not exist):

```bash
echo "POSTGRES_PASSWORD=mysecretpassword" > .env
echo "POSTGRES_DB=notes_db" >> .env
```

Build and run containers:

```bash
docker-compose up --build
```

The API will be available at:

```text
http://localhost:8080
```

To stop the application:

```bash
docker-compose down
```

---

## API

Base URL:

```text
http://localhost:8080
```

---

### Create note

```bash
curl -X POST http://localhost:8080/notes \
  -H "Content-Type: application/json" \
  -d '{"content":"Buy bread"}'
```

### Get all notes

```bash
curl -X GET http://localhost:8080/notes
```

### Get note by ID

```bash
curl -X GET http://localhost:8080/notes/1
```

### Update note

```bash
curl -X PUT http://localhost:8080/notes/1 \
  -H "Content-Type: application/json" \
  -d '{"content":"Buy baguette"}'
```

### Delete note

```bash
curl -X DELETE http://localhost:8080/notes/1
```

### Delete all notes

```bash
curl -X DELETE http://localhost:8080/notes
```

---

## Project Structure

## Project Structure

```text
cmd/
└── api/                 # application entry point

internal/
├── handlers/            # HTTP layer
├── middleware/          # logging, recovery
├── models/              # data structures
├── repository/          # data access layer
├── service/             # business logic
└── storage/             # low-level file operations
```

---

## Testing

Run all tests:

```bash
go test ./... -v
```

To see test coverage:

```bash
go test ./... -cover
```

For a detailed coverage report:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## Quick API Test Script

A bash script `test.sh` is provided to automatically test API endpoints.

**Note:** The script uses hardcoded IDs (e.g. `1`, `2`). After several runs, IDs will increase.

You can edit the script and adjust the IDs accordingly, or replace them with dynamic ID extraction.

Run:

```bash
chmod +x test.sh
./test.sh
```

---

## Logging

The application uses structured logging (`log/slog`).

Log level can be changed via the environment variable `LOG_LEVEL`:

```bash
export LOG_LEVEL=debug
go run cmd/api/main.go
```

Available levels:

- `debug`
- `info`
- `warn`
- `error`

By default, the level is `info`.

Logs are written to `stdout` in text format.

To use JSON format, modify the logger handler in `main.go`.

---

## License

MIT