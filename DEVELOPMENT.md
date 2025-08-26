# Development Guide

This guide explains the development setup and features for the OTP Authentication Service.

## 🚀 Development Features

### Hot Reload with Air

The project includes Air for hot reloading during development. This automatically rebuilds and restarts the application when you make changes to Go files.

#### Usage:

```bash
# Start development with hot reload
make dev-air

# Or run Air directly
air
```

#### Air Configuration:

- **Config File**: `.air.toml`
- **Build Directory**: `./tmp/`
- **Excluded Directories**: `assets`, `tmp`, `vendor`, `testdata`, `docs`, `migrations`
- **Watched Extensions**: `go`, `tpl`, `tmpl`, `html`, `yaml`, `yml`

### Database Migrations

The project uses a hybrid migration approach:

#### Development Environment:

- **Auto-migrations**: GORM automatically creates/updates tables
- **SQL Migrations**: Available but optional for development

#### Production Environment:

- **SQL Migrations**: Required for database schema changes
- **Auto-migrations**: Disabled for safety

#### Migration Commands:

```bash
# Run migrations
make migrate

# Create new migration
make migrate-create

# Rollback last migration
make migrate-down

# Check migration status
make migrate-status
```

#### Migration Files:

- **Location**: `migrations/`
- **Format**: `{version}_{name}.up.sql` and `{version}_{name}.down.sql`
- **Example**: `000001_create_users_table.up.sql`

## 🛠️ Development Workflow

### 1. Start Development Environment

```bash
# Start database services
docker compose -f docker-compose.dev.yml up -d

# Start application with hot reload
make dev-air
```

### 2. Make Changes

- Edit Go files in `internal/`
- Air will automatically rebuild and restart
- Check logs for any errors

### 3. Database Changes

```bash
# For schema changes, create a migration
make migrate-create
# Enter migration name when prompted

# Edit the generated .up.sql and .down.sql files
# Run the migration
make migrate
```

### 4. Testing

```bash
# Run tests
make test

# Run specific test
go test -v ./internal/service

# Run with coverage
go test -v -cover ./...
```

## 📁 Project Structure

```
.
├── cmd/api/main.go              # Application entry point
├── internal/                    # Application code
│   ├── domain/                  # Domain entities
│   ├── repository/              # Data access layer
│   ├── service/                 # Business logic
│   ├── transport/http/          # HTTP handlers
│   └── platform/                # Infrastructure
├── migrations/                  # Database migrations
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
├── config/                      # Configuration files
├── .air.toml                    # Air configuration
├── docker-compose.yml           # Docker services
├── Makefile                     # Build commands
└── README.md                    # Project documentation
```

## 🔧 Environment Configuration

### Configuration Management

The application uses Viper for configuration management with support for multiple sources:

1. **Default Values** (built into the application)
2. **Environment Variables** (prefixed with the section name)
3. **`.env` File** (local environment file)

#### Development Environment Variables:

```bash
export ENV=development
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export DATABASE_USER=postgres
export DATABASE_PASSWORD=password
export DATABASE_DBNAME=otp_auth
export REDIS_HOST=localhost
export REDIS_PORT=6379
export JWT_SECRET=your-secret-key
export RATE_LIMIT_MAX_REQUESTS=3
export OTP_LENGTH=6
export LOG_LEVEL=debug
```

#### Using .env File (Recommended for Development)

Create a `.env` file in the project root:

```bash
# Copy the example file
cp env.example .env

# Edit the .env file with your local settings
# The .env file is automatically loaded by Viper
```

### Colored Logging

The application uses colored logging in development mode for better readability:

- **INFO**: Green text with structured data
- **WARN**: Yellow text for warnings
- **ERROR**: Red text for errors
- **DEBUG**: Blue text for debug information

**Example Output:**

```
2025-08-25 21:44:47     INFO    🚀 Application started successfully
2025-08-25 21:44:47     INFO    📊 Database connected   {"host": "localhost", "port": 5432}
2025-08-25 21:44:47     WARN    ⚠️  Rate limit approaching       {"phone": "+1234567890", "count": 2}
2025-08-25 21:44:47     ERROR   ❌ Failed to send SMS   {"phone": "+1234567890"}
```

### Production Environment Variables:

```bash
export ENV=production
export DATABASE_HOST=your-postgres-host
export DATABASE_PASSWORD=your-secure-password
export REDIS_PASSWORD=your-redis-password
export JWT_SECRET=your-production-secret
```

## 🧪 Testing

### Running Tests:

```bash
# All tests
make test

# Specific package
go test -v ./internal/service

# With coverage
go test -v -cover ./...

# Integration tests
go test -v -tags=integration ./...
```

### Test Structure:

- **Unit Tests**: `*_test.go` files alongside source code
- **Mock Dependencies**: Using testify/mock
- **Test Coverage**: Aim for >80% coverage

## 📝 Code Quality

### Linting:

```bash
# Run linter
make lint

# Format code
make fmt
```

### Pre-commit Checklist:

- [ ] Code compiles without errors
- [ ] Tests pass
- [ ] Linter passes
- [ ] Code is formatted
- [ ] Documentation is updated

## 🚀 Deployment

### Development Deployment:

```bash
# Build and run locally
make build
./bin/api
```

### Production Deployment:

```bash
# Build Docker image
docker build -t otp-auth-service .

# Run with Docker Compose
docker-compose up -d
```

## 🔍 Debugging

### Application Logs:

```bash
# View application logs
docker-compose logs -f app

# View database logs
docker-compose logs -f postgres

# View Redis logs
docker-compose logs -f redis
```

### Database Debugging:

```bash
# Connect to database
docker-compose exec postgres psql -U postgres -d otp_auth

# Check migration status
make migrate-status
```

### API Testing:

```bash
# Run API tests
./test_api.sh

# Test specific endpoint
curl -X POST http://localhost:ENV_PORT/v1/auth/otp/request \
  -H "Content-Type: application/json" \
  -d '{"phone": "+1234567890"}'
```

## 📚 Additional Resources

- [Air Documentation](https://github.com/air-verse/air)
- [GORM Documentation](https://gorm.io/)
- [Fiber Documentation](https://docs.gofiber.io/)
- [Golang Migrate Documentation](https://github.com/golang-migrate/migrate)
- [Swagger Documentation](https://swagger.io/docs/)
