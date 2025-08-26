# OTP Authentication Service - Setup Guide

## Overview

This is a production-ready OTP authentication service built with Go, featuring:

- **Clean Architecture** with Repository Pattern
- **OTP Authentication** with rate limiting
- **JWT Token** authentication
- **PostgreSQL** database with GORM
- **Redis** for caching and rate limiting
- **Fiber** HTTP framework
- **Swagger** API documentation
- **Docker** containerization
- **Structured logging** with Zap

## Quick Start

### First Fill .env files based on .env.example

### Option 1: Docker Compose

1. **Start all services**

   ```bash
   make up
   ```

2. **Check service status**

   ```bash
   docker-compose ps
   ```

3. **View logs**

   ```bash
   docker-compose logs -f app
   ```

4. **Access the API**
   - API: http://localhost:${ENV_PORT}$
   - Swagger: http://localhost:${ENV_PORT}ENV_PORT/swagger/
   - Health: http://localhost:${ENV_PORT}/health

### Option 2: Local Development

1. **Install dependencies**

   ```bash
   make deps
   ```

2. **Start PostgreSQL and Redis (Development)**

   ```bash
   # Using development Docker Compose (recommended)
   make up-dev
   ```

3. **Setup Configuration**

   ```bash
   # Create .env file from template
   make setup-dev

   # Edit .env file with your local settings
   # The .env file is automatically loaded by Viper
   ```

4. **Run the application**
   ```bash
   make dev
   ```

## Testing the API

### 1. Health Check

```bash
curl http://localhost:8080/health
```

### 2. Request OTP

```bash
curl -X POST http://localhost:8080/v1/auth/otp/request \
  -H "Content-Type: application/json" \
  -d '{"phone": "+1234567890"}'
```

**Note**: Check the service console output for the generated OTP.

### 3. Verify OTP

```bash
curl -X POST http://localhost:8080/v1/auth/otp/verify \
  -H "Content-Type: application/json" \
  -d '{"phone": "+1234567890", "otp": "123456"}'
```

### 4. Access Protected Endpoints

```bash
# Get user by ID
curl -X GET http://localhost:8080/v1/users/1 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# Get users list
curl -X GET "http://localhost:8080/v1/users?page=1&pageSize=10" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 5. Run Example Script

```bash
./examples/api_examples.sh
```

## Project Structure

```
.
├── cmd/api/main.go              # Application entry point
├── internal/
│   ├── domain/                  # Domain entities
│   ├── repository/              # Data access layer
│   ├── service/                 # Business logic
│   ├── transport/http/          # HTTP handlers and middleware
│   └── platform/                # Infrastructure (DB, Redis, Config)
├── config/                      # Configuration files
├── examples/                    # API usage examples
├── docker-compose.yml           # Docker services
├── Dockerfile                   # Multi-stage Docker build
├── Makefile                     # Build and development commands
└── README.md                    # Comprehensive documentation
```

## Key Features

### Authentication Flow

1. User requests OTP with phone number
2. System generates 6-digit OTP and stores in Redis (2min TTL)
3. User verifies OTP
4. System creates/retrieves user and issues JWT token
5. User can access protected endpoints with JWT

### Rate Limiting

- Maximum 3 OTP requests per phone number per 10 minutes
- Redis-based with automatic expiration
- Prevents abuse and spam

### Security

- JWT tokens with 7-day expiry
- Phone number validation (E.164 format)
- Input validation and sanitization
- Structured error responses
- Non-root Docker container

### Database Schema

```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    phone VARCHAR(20) UNIQUE NOT NULL,
    registered_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

## Configuration

The service uses a hybrid configuration approach:

### Development Environment

- Uses `.env` file for local development
- Automatically loads `.env` file when `ENV` is not set or set to `development`/`dev`
- Copy `env.example` to `.env` and modify as needed

### Production Environment

- Uses environment variables only (no `.env` file)
- Set `ENV=production` to disable `.env` file loading
- All configuration must be provided via environment variables

### Environment Variables

You can configure via environment variables:

```bash
# Development (loads from .env file)
ENV=development

# Production (environment variables only)
ENV=production
DATABASE_HOST=localhost
DATABASE_PORT=5432
JWT_SECRET=your-secret-key
```

## Development Commands

```bash
make help          # Show all commands
make dev           # Run in development mode
make dev-air       # Run with hot reload using Air
make build         # Build the application
make test          # Run tests
make swag          # Generate Swagger docs
make up            # Start all Docker services
make down          # Stop all Docker services
make up-dev        # Start development services (PostgreSQL + Redis)
make down-dev      # Stop development services
make logs-dev      # View development services logs
make clean         # Clean build artifacts
```

## Testing

### Run Tests

```bash
make test
```

### Test Coverage

```bash
go test -v -cover ./...
```

### Integration Tests

The service includes comprehensive unit tests with mocked dependencies.

## Production Deployment

### Environment Variables

Set these in production (no `.env` file needed):

```bash
# Required: Set environment to production
ENV=production

# Database
DATABASE_HOST=<postgres-host>
DATABASE_PASSWORD=<postgres-password>
DATABASE_USER=<postgres-user>
DATABASE_DBNAME=<database-name>

# Redis
REDIS_HOST=<redis-host>
REDIS_PASSWORD=<redis-password>

# JWT
JWT_SECRET=<strong-secret-key>

# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
```

### Health Checks

- Application: `GET /health`
- Docker: Built-in health check
- Docker Compose: Health checks for all services

### Monitoring

- Structured JSON logs with Zap
- Request ID tracking
- Error tracking and logging
- Performance metrics

## Troubleshooting

### Common Issues

1. **Database Connection Failed**

   - Check PostgreSQL is running
   - Verify connection credentials
   - Check network connectivity

2. **Redis Connection Failed**

   - Check Redis is running
   - Verify Redis configuration
   - Check network connectivity

3. **OTP Not Working**

   - Check Redis is accessible
   - Verify rate limiting settings
   - Check service logs for errors

4. **JWT Token Issues**
   - Verify JWT secret is set
   - Check token expiration
   - Validate token format

### Logs

```bash
# View application logs
docker-compose logs -f app

# View database logs
docker-compose logs -f postgres

# View Redis logs
docker-compose logs -f redis
```

## API Documentation

Access the interactive Swagger documentation at:
http://localhost:8080/swagger/

The documentation includes:

- All available endpoints
- Request/response schemas
- Authentication requirements
- Example requests
- Error codes

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run `make test` and `make lint`
6. Submit a pull request

## License

This project is licensed under the MIT License.
