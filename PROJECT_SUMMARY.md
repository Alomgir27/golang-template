# Project Summary

## What's Included

### 1. Task Management REST API (Main Application)
A production-ready REST API with:
- **Authentication**: JWT-based user registration and login
- **Task Management**: Full CRUD operations
- **Database**: PostgreSQL integration with migrations
- **Architecture**: Clean architecture with proper separation
- **Security**: Password hashing with bcrypt
- **Middleware**: Auth and logging middleware

**Tech Stack:**
- PostgreSQL (pgx driver)
- Gorilla Mux (routing)
- JWT authentication
- Bcrypt password hashing

### 2. Learning Examples (8 Files)
Each example is standalone and runnable:

1. **01_basics.go** - Variables, types, constants, zero values
2. **02_functions.go** - Functions, closures, defer, variadic functions
3. **03_structs_interfaces.go** - Custom types, methods, polymorphism
4. **04_pointers.go** - Memory addresses, value vs pointer semantics
5. **05_collections.go** - Arrays, slices, maps, iteration
6. **06_concurrency.go** - Goroutines, channels, select, worker pools, mutex
7. **07_error_handling.go** - Error types, wrapping, custom errors
8. **08_file_io.go** - Reading, writing, copying files

## Project Structure

```
go-learning-project/
├── cmd/api/main.go           # Application entry point
├── internal/                 # Private application code
│   ├── config/              # Configuration management
│   ├── database/            # DB connection pool
│   ├── handlers/            # HTTP request handlers
│   ├── middleware/          # Auth & logging middleware
│   ├── models/              # Data structures
│   └── repository/          # Data access layer
├── examples/                # 8 learning example files
├── migrations/              # SQL migration files
├── tests/                   # Unit tests
├── README.md               # Full documentation
├── QUICKSTART.md           # Quick start guide
└── go.mod                  # Dependencies
```

## API Endpoints

**Public:**
- `POST /auth/register` - Register user
- `POST /auth/login` - Login user

**Protected (requires JWT):**
- `GET /tasks` - List all tasks
- `POST /tasks` - Create task
- `GET /tasks/{id}` - Get task by ID
- `PUT /tasks/{id}` - Update task
- `DELETE /tasks/{id}` - Delete task

## Database Schema

**users table:**
- id (serial primary key)
- email (unique)
- password_hash
- created_at

**tasks table:**
- id (serial primary key)
- user_id (foreign key)
- title
- description
- status
- created_at
- updated_at

## How to Use This Project

### For Learning
1. Start by running each example file (no setup needed)
2. Read and understand the code
3. Modify examples to experiment
4. Move to the main API to see concepts in production

### For Building
1. Setup PostgreSQL database
2. Run migrations
3. Start the API server
4. Test with curl or Postman
5. Add your own features

## Core Go Concepts Covered

✓ Variables and types
✓ Functions and closures
✓ Structs and interfaces
✓ Pointers and memory
✓ Arrays, slices, maps
✓ Goroutines and channels
✓ Error handling
✓ File I/O
✓ HTTP servers
✓ Database operations
✓ JSON encoding/decoding
✓ Middleware patterns
✓ Context usage
✓ Testing

## Best Practices Demonstrated

- Clean architecture
- Repository pattern
- Dependency injection
- Error wrapping
- Middleware composition
- Environment configuration
- Password security
- JWT authentication
- SQL migrations
- Meaningful package structure

This project provides both isolated learning (examples) and real-world application (API) to give you a complete understanding of Go.

