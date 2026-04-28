# Notes REST API (Go)

A REST API for managing notes, built in Go using a clean architecture approach.

Project architecture: handler → service → repository.  
By default, the application uses file-based storage. PostgreSQL support is available via configuration.

---

## Features

- CRUD operations for notes
- Clean architecture with layered separation
- Thread-safe file storage (sync.RWMutex)
- Graceful shutdown
- Middleware: logging and recovery
- PostgreSQL support (pgx)

---

## Tech Stack

- Go 1.22+
- net/http
- PostgreSQL (optional)
- Docker

---

## Getting Started

### Run with file storage (default)

bash git clone https://github.com/Vasilysg/notes-api-go.git cd notes-api-go go run cmd/api/main.go 

Server will start at:

http://localhost:8080

---

## Running with PostgreSQL

### 1. Start PostgreSQL

bash docker run --name notes-postgres \   -e POSTGRES_PASSWORD=mysecretpassword \   -e POSTGRES_DB=notes_db \   -p 5432:5432 \   -d postgres 

---

### 2. Create schema

#### Option A: using migrate

bash migrate -path migrations \   -database "postgres://postgres:mysecretpassword@localhost:5432/notes_db?sslmode=disable" up 

#### Option B: manually

bash docker exec -it notes-postgres psql -U postgres -d notes_db 

sql CREATE TABLE notes (     id SERIAL PRIMARY KEY,     content TEXT NOT NULL ); 

---

### 3. Run application

bash export DB_DSN="postgres://postgres:mysecretpassword@localhost:5432/notes_db?sslmode=disable" go run cmd/api/main.go 

If DB_DSN is not set, the application falls back to file storage.

---

## API

Base URL:

http://localhost:8080

---

### Create note

bash curl -X POST http://localhost:8080/notes \   -H "Content-Type: application/json" \   -d '{"content":"Buy bread"}' 

---

### Get all notes

bash curl -X GET http://localhost:8080/notes 

---

### Get note by ID

bash curl -X GET http://localhost:8080/notes/1 

---

### Update note

bash curl -X PUT http://localhost:8080/notes/1 \   -H "Content-Type: application/json" \   -d '{"content":"Buy baguette"}' 

---

### Delete note

bash curl -X DELETE http://localhost:8080/notes/1 

---

### Delete all notes

bash curl -X DELETE http://localhost:8080/notes 

---

## Project Structure

cmd/api        # application entry point internal/   handler/     # HTTP layer   service/     # business logic   repository/  # data access layer

---

## License

MIT