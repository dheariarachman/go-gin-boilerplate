# Go Gin PostgreSQL API - Domain-Based Architecture

A production-ready boilerplate for building REST APIs with Go, Gin framework, and PostgreSQL using domain-based architecture.

## 🏗️ Architecture

This project follows a **domain-based architecture** pattern:

```
internal/
├── features/              # Business domains
│   └── user/             # User feature
│       ├── user.go       # Models
│       ├── dto.go        # Data Transfer Objects
│       ├── handler.go    # HTTP handlers
│       ├── service.go    # Business logic
│       ├── repository.go # Data access layer
│       ├── errors.go     # Domain-specific errors
│       └── routes.go     # Feature routes
├── common/               # Shared utilities
│   ├── middleware/       # HTTP middleware
│   ├── errors/           # Error handling
│   └── utils/            # Helper functions
├── config/               # Configuration
├── database/             # Database setup
└── routes/               # Route registry
```

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Docker & Docker Compose (optional)

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/ariarachmanu/go-gin-postgres.git
cd go-gin-postgres
```

2. **Install dependencies**
```bash
make install-deps
```

3. **Setup environment variables**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Start PostgreSQL** (using Docker)
```bash
make docker-up
```

5. **Run the application**
```bash
make run
```

The API will be available at `http://localhost:8080`

## 🧪 Running Tests

```bash
make test
```

## 📚 API Documentation

### Health Check
```http
GET /health
```

### User Endpoints

**Create User**
```http
POST /users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Get User**
```http
GET /users/{id}
```

**List Users**
```http
GET /users
```

**Update User**
```http
PUT /users/{id}
Content-Type: application/json

{
  "name": "Jane Doe",
  "email": "jane@example.com"
}
```

**Delete User**
```http
DELETE /users/{id}
```

## 📁 Adding a New Feature

1. **Create feature directory**
```bash
mkdir -p internal/features/product
```

2. **Create files**
- `product.go` - Model definition
- `dto.go` - Request/Response DTOs
- `handler.go` - HTTP handlers
- `service.go` - Business logic
- `repository.go` - Database operations
- `routes.go` - Route definitions
- `errors.go` - Domain-specific errors (if needed)

3. **Register routes** in `internal/routes/routes.go`
```go
product.RegisterRoutes(router, db)
```

## 🐳 Docker Support

```bash
# Start all services
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

## 📋 Database Migrations

Migrations are stored in the `migrations/` directory. Add new migrations as SQL files.

Example: `002_create_products_table.sql`

Register them in `internal/database/migrations.go`

## 🔧 Configuration

Environment variables can be set in `.env` file:

```env
PORT=8080
ENVIRONMENT=development
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=go_gin_postgres
DB_SSL_MODE=disable
```

## 📦 Dependencies

- **gin-gonic/gin** - Web framework
- **lib/pq** - PostgreSQL driver
- **google/uuid** - UUID generation
- **joho/godotenv** - Environment variables

## 🏆 Best Practices

✅ Domain-based architecture for scalability
✅ Clean separation of concerns
✅ Middleware for cross-cutting concerns
✅ DTOs for API contracts
✅ Interface-based design for testability
✅ Centralized error handling
✅ Structured logging
✅ Docker support
✅ Environment-based configuration

## 📝 License

MIT
