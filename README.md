# myapi

Production-ready Go REST API with PostgreSQL, JWT auth, and structured logging.

## Stack
- **Gin** — HTTP framework
- **GORM** — ORM for PostgreSQL
- **zerolog** — structured JSON logging
- **golang-jwt** — JWT auth
- **bcrypt** — password hashing
- **godotenv** — .env loading

## Project structure

```
myapi/
├── cmd/api/main.go          ← entry point, wires everything together
├── internal/
│   ├── handlers/user.go     ← HTTP layer (request → response)
│   ├── services/user.go     ← business logic + JWT + bcrypt
│   ├── repository/user.go   ← all DB queries (GORM)
│   ├── models/user.go       ← structs, request/response types
│   ├── middleware/
│   │   ├── auth.go          ← JWT verification
│   │   └── logger.go        ← zerolog request logging
│   └── routes/routes.go     ← all route definitions
├── config/config.go         ← env variable loading
├── .env                     ← local config (never commit this)
├── Dockerfile               ← multi-stage, ~15MB image
└── docker-compose.yml       ← app + postgres together
```

## Quick start (local with Docker)

```bash
# 1. Start postgres + api
docker compose up --build

# 2. Run tests
chmod +x test.sh && ./test.sh
```

## Quick start (local without Docker)

```bash
# 1. Install dependencies
go mod tidy

# 2. Start postgres (or edit .env to point to your existing postgres)
# Make sure DB_HOST, DB_USER, DB_PASSWORD, DB_NAME match your setup

# 3. Run with live reload (install air first)
go install github.com/cosmtrek/air@latest
air

# OR just run directly
go run ./cmd/api/
```

## API endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | /health | No | Health check |
| POST | /api/v1/auth/register | No | Create account |
| POST | /api/v1/auth/login | No | Get JWT token |
| GET | /api/v1/me | Yes | My profile |
| GET | /api/v1/users | Yes | List users (paginated) |
| POST | /api/v1/users | Yes | Create user |
| GET | /api/v1/users/:id | Yes | Get user |
| PUT | /api/v1/users/:id | Yes | Update user |
| DELETE | /api/v1/users/:id | Yes | Delete user |

## Pagination

```bash
GET /api/v1/users?page=1&page_size=10
```

Response:
```json
{
  "data": [...],
  "total": 42,
  "page": 1,
  "page_size": 10,
  "total_pages": 5
}
```

## Auth

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"tarun@example.com","password":"secret123"}'

# Use token
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <token>"
```

## Build for production

```bash
# Build binary
go build -o server ./cmd/api/

# Build Docker image
docker build -t myapi .
```
