# Go Learning Project

A comprehensive Go learning project featuring a Task Management REST API with PostgreSQL, along with example files covering all core Go concepts.

## Features

### Main Application: Task Management REST API
- User registration and authentication with JWT
- CRUD operations for tasks
- PostgreSQL database integration
- Clean architecture with separation of concerns
- Middleware for authentication and logging

### Learning Examples
Standalone example files demonstrating:
- Variables, types, and constants
- Functions, closures, and defer
- Structs, methods, and interfaces
- Pointers and memory management
- Collections (arrays, slices, maps)
- Concurrency (goroutines, channels, sync)
- Error handling patterns
- File I/O operations

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd go-learning-project
```

2. Install dependencies:
```bash
go mod download
```

3. Setup PostgreSQL database:
```bash
createdb go_learning_db
```

4. Run migrations:
```bash
psql go_learning_db < migrations/001_create_users_table.up.sql
psql go_learning_db < migrations/002_create_tasks_table.up.sql
```

5. Configure environment variables:
```bash
cp .env.example .env
```
Edit `.env` with your database credentials.

## Running the API

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /auth/register` - Register a new user
- `POST /auth/login` - Login and get JWT token

### Tasks (requires authentication)
- `GET /tasks` - List all tasks
- `POST /tasks` - Create a new task
- `GET /tasks/{id}` - Get a specific task
- `PUT /tasks/{id}` - Update a task
- `DELETE /tasks/{id}` - Delete a task

## Example API Usage

### Register a user:
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Login:
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Create a task:
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"title":"Learn Go","description":"Complete the learning project"}'
```

## Running Examples

Each example file can be run independently:

```bash
go run examples/01_basics.go
go run examples/02_functions.go
go run examples/03_structs_interfaces.go
go run examples/04_pointers.go
go run examples/05_collections.go
go run examples/06_concurrency.go
go run examples/07_error_handling.go
go run examples/08_file_io.go
```

## Running Tests

```bash
go test ./...
```

## Project Structure

```
go-learning-project/
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection
│   ├── handlers/        # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Data models
│   └── repository/      # Data access layer
├── examples/            # Learning examples
├── migrations/          # Database migrations
└── tests/              # Tests
```

## Core Concepts Covered

1. **Variables & Types**: Understanding Go's type system and variable declarations
2. **Functions**: Regular functions, multiple returns, variadic functions, closures
3. **Structs & Interfaces**: Custom types, methods, and polymorphism
4. **Pointers**: Memory addresses, pointer operations, value vs pointer receivers
5. **Collections**: Arrays, slices, maps, and their operations
6. **Concurrency**: Goroutines, channels, select statements, sync primitives
7. **Error Handling**: Error types, wrapping, custom errors
8. **File I/O**: Reading, writing, copying files

## Best Practices Demonstrated

- Clean architecture with separation of concerns
- Error handling at every level
- Context usage for request scoping
- Dependency injection
- Repository pattern for data access
- Middleware for cross-cutting concerns
- Environment-based configuration

## Learning Path

1. Start with the example files in order (01-08)
2. Study the main application structure
3. Examine how concepts are applied in production code
4. Modify and experiment with the code
5. Build your own features

## Dependencies

- `github.com/jackc/pgx/v5` - PostgreSQL driver
- `github.com/gorilla/mux` - HTTP router
- `github.com/golang-jwt/jwt/v5` - JWT implementation
- `golang.org/x/crypto` - Bcrypt password hashing

## License

MIT License - Feel free to use for learning purposes.

