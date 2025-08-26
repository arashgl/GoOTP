# OTP Authentication Service

A production-ready OTP authentication service built with Go, featuring clean architecture, JWT tokens, rate limiting, and comprehensive API documentation.

## Features

- **OTP Authentication**: Secure 6-digit OTP generation and verification
- **JWT Tokens**: Stateless authentication with configurable expiry
- **Rate Limiting**: Redis-based rate limiting (max 3 requests per 10 minutes)
- **Clean Architecture**: Repository pattern with clear separation of concerns
- **API Documentation**: Auto-generated Swagger/OpenAPI documentation
- **Structured Logging**: Uber Zap with colored output for development
- **Database**: PostgreSQL with GORM for data persistence
- **Caching**: Redis for OTP storage and rate limiting
- **Containerization**: Multi-stage Dockerfile with health checks
- **Graceful Shutdown**: Proper cleanup of resources

## Tech Stack

- **HTTP Framework**: Fiber v2
- **Database ORM**: GORM with PostgreSQL driver
- **Caching**: Redis v9
- **Authentication**: JWT v5
- **Validation**: Validator v10
- **Configuration**: Viper
- **Logging**: Uber Zap
- **Documentation**: Swagger/OpenAPI
- **Testing**: Testify
- **Containerization**: Docker & Docker Compose

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/
│   │   └── user.go                 # Domain entities
│   ├── repository/
│   │   ├── user_repo.go            # User repository interface
│   │   ├── user_repo_gorm.go       # GORM implementation
│   │   ├── otp_repo.go             # OTP repository interface
│   │   └── otp_repo_redis.go       # Redis implementation
│   ├── service/
│   │   ├── auth_service.go         # Authentication business logic
│   │   └── user_service.go         # User management business logic
│   ├── transport/http/
│   │   ├── router.go               # HTTP router setup
│   │   ├── middleware.go           # Authentication & validation middleware
│   │   ├── auth_handlers.go        # Authentication handlers
│   │   ├── user_handlers.go        # User management handlers
│   │   └── dto.go                  # Data transfer objects
│   └── platform/
│       ├── config/
│       │   └── config.go           # Configuration management
│       ├── db/
│       │   └── postgres.go         # Database connection
│       ├── redis/
│       │   └── client.go           # Redis client
│       └── logger/
│           └── zap.go              # Logger configuration
├── docs/                           # Swagger documentation (generated)
├── migrations/                     # Database migrations
├── docker-compose.yml              # Docker Compose setup (all services)
├── docker-compose.dev.yml          # Development services (PostgreSQL + Redis)
├── Dockerfile                      # Multi-stage Dockerfile
├── Makefile                        # Build and development commands
├── go.mod                          # Go module file
└── README.md                       # This file
```

## Quick Start

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- PostgreSQL (if running locally)
- Redis (if running locally)

### Running with Docker Compose (Recommended)

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   cd otp-auth-service
   ```

2. **Start services**

   ```bash
   make up
   ```

3. **Check service status**

   ```bash
   docker-compose ps
   ```

4. **View logs**

   ```bash
   docker-compose logs -f app
   ```

5. **Access the API**
   - API Base URL: http://localhost:8080
   - Swagger Documentation: http://localhost:8080/swagger/

### Running Locally

1. **Install dependencies**

   ```bash
   make deps
   ```

2. **Start PostgreSQL and Redis**

   ```bash
   # Using development Docker Compose (recommended)
   make up-dev

   # Or using the main Docker Compose
   docker-compose up -d postgres redis
   ```

3. **Run the application**
   ```bash
   make dev
   ```

## API Endpoints

### Authentication

#### Request OTP

```http
POST /v1/auth/otp/request
Content-Type: application/json

{
  "phone": "+1234567890"
}
```

**Response:**

```json
{
  "message": "OTP sent successfully"
}
```

#### Verify OTP

```http
POST /v1/auth/otp/verify
Content-Type: application/json

{
  "phone": "0917...",
  "otp": "123456"
}
```

**Response:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "phone": "0917...",
    "registered_at": "2024-01-01T12:00:00Z"
  }
}
```

### User Management

#### Get User by ID

```http
GET /v1/users/{id}
Authorization: Bearer <jwt_token>
```

#### Get Users (Paginated)

```http
GET /v1/users?search=+123&page=1&pageSize=10
Authorization: Bearer <jwt_token>
```

## Configuration

The application uses Viper for configuration management with support for multiple configuration sources. Configuration is loaded in the following order (later sources override earlier ones):

1. **Default Values** (built into the application)
2. **Environment Variables** (prefixed with the section name)
3. **`.env` File** (local environment file)

### Configuration Sources

#### 1. Environment Variables (prefixed with the section name)

```bash
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export JWT_SECRET=your-secret-key
export RATE_LIMIT_MAX_REQUESTS=5
export OTP_LENGTH=8
```

#### 2. `.env` File (for local development)

Create a `.env` file in the project root (use `env.example` as a template):

```bash
# Environment
ENV=development

# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Database Configuration
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=password
DATABASE_DBNAME=otp_auth
DATABASE_SSLMODE=disable

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT Configuration
JWT_SECRET=your-secret-key-change-in-production

# Logging Configuration
LOG_LEVEL=info
LOG_FORMAT=console

# Rate Limiting Configuration
RATE_LIMIT_MAX_REQUESTS=3
RATE_LIMIT_WINDOW_MINUTES=10

# OTP Configuration
OTP_LENGTH=6
OTP_EXPIRY_MINUTES=2
```

### Configuration Options

| Section      | Option           | Type   | Default                                | Description                          |
| ------------ | ---------------- | ------ | -------------------------------------- | ------------------------------------ |
| `server`     | `host`           | string | `0.0.0.0`                              | Server host address                  |
| `server`     | `port`           | string | `8080`                                 | Server port                          |
| `database`   | `host`           | string | `localhost`                            | Database host                        |
| `database`   | `port`           | string | `5432`                                 | Database port                        |
| `database`   | `user`           | string | `postgres`                             | Database user                        |
| `database`   | `password`       | string | `password`                             | Database password                    |
| `database`   | `dbname`         | string | `otp_auth`                             | Database name                        |
| `database`   | `sslmode`        | string | `disable`                              | Database SSL mode                    |
| `redis`      | `host`           | string | `localhost`                            | Redis host                           |
| `redis`      | `port`           | string | `6379`                                 | Redis port                           |
| `redis`      | `password`       | string | ``                                     | Redis password                       |
| `redis`      | `db`             | int    | `0`                                    | Redis database number                |
| `jwt`        | `secret`         | string | `your-secret-key-change-in-production` | JWT signing secret                   |
| `logging`    | `level`          | string | `info`                                 | Log level (debug, info, warn, error) |
| `logging`    | `format`         | string | `console`                              | Log format (console, json)           |
| `rate_limit` | `max_requests`   | int    | `3`                                    | Maximum OTP requests per window      |
| `rate_limit` | `window_minutes` | int    | `10`                                   | Rate limit window in minutes         |
| `otp`        | `length`         | int    | `6`                                    | OTP length in digits                 |
| `otp`        | `expiry_minutes` | int    | `2`                                    | OTP expiry time in minutes           |

## Development

### Available Commands

```bash
make help          # Show available commands
make dev           # Run in development mode
make dev-air       # Run with hot reload using Air
make build         # Build the application
make test          # Run tests
make clean         # Clean build artifacts
make swag          # Generate Swagger docs
make up            # Start all Docker services
make down          # Stop all Docker services
make up-dev        # Start development services (PostgreSQL + Redis)
make down-dev      # Stop development services
make logs-dev      # View development services logs
make deps          # Install dependencies
make fmt           # Format code
make lint          # Lint code
```

### Testing

```bash
# Run all tests
make test

# Run specific test
go test -v ./internal/service

# Run with coverage
go test -v -cover ./...
```

### Database Migrations

The application uses GORM's AutoMigrate feature. For production, consider using proper migration tools like `golang-migrate`.

### Swagger Documentation

Generate API documentation:

```bash
make swag
```

Access the documentation at: http://localhost:8080/swagger/

## Security Features

- **Rate Limiting**: Redis-based rate limiting prevents abuse
- **JWT Tokens**: Secure token-based authentication
- **Input Validation**: Comprehensive request validation
- **Phone Number Validation**: E.164 format validation
- **Secure Headers**: Fiber middleware for security headers
- **Non-root Container**: Docker container runs as non-root user

## Production Deployment

### Environment Variables

Set these environment variables in production:

```bash
JWT_SECRET=<strong-secret-key>
DATABASE_HOST=<postgres-host>
DATABASE_PASSWORD=<postgres-password>
REDIS_PASSWORD=<redis-password>
ENV=production
```

### Health Checks

The application includes health checks:

- **Application**: `GET /health`
- **Docker**: Built-in health check in Dockerfile
- **Docker Compose**: Health checks for all services

### Monitoring

The application logs structured JSON logs using Uber Zap, suitable for log aggregation systems.

#### Logging Features

- **Development Mode**: Colored console output with emojis and structured data
- **Production Mode**: JSON format for log aggregation systems
- **Structured Fields**: Request ID, user context, performance metrics
- **Log Levels**: DEBUG, INFO, WARN, ERROR with appropriate colors

**Development Log Example:**

```
2025-08-25 21:44:47     INFO    🚀 Application started successfully
2025-08-25 21:44:47     INFO    📊 Database connected   {"host": "localhost", "port": 5432}
2025-08-25 21:44:47     WARN    ⚠️  Rate limit approaching       {"phone": "+1234567890", "count": 2}
```

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    phone VARCHAR(20) UNIQUE NOT NULL,
    registered_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_users_phone ON users(phone);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
```

## Rate Limiting

- **OTP Requests**: Maximum 3 requests per phone number per 10 minutes
- **Storage**: Redis with TTL-based expiration
- **Key Format**: `rl:{phone}` for rate limiting, `otp:{phone}` for OTP storage

## Error Handling

The application uses structured error responses:

```json
{
  "error": "validation_error",
  "message": "Invalid phone number format"
}
```

Common error codes:

- `400`: Bad Request (validation errors)
- `401`: Unauthorized (invalid JWT)
- `404`: Not Found (user not found)
- `429`: Too Many Requests (rate limit exceeded)
- `500`: Internal Server Error

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run `make test` and `make lint`
6. Submit a pull request

## License

This project is licensed under the MIT License.
