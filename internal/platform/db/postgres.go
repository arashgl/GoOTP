package db

import (
	"fmt"
	"time"

	"github.com/Dekamond/otp-auth-service/internal/domain"
	"github.com/Dekamond/otp-auth-service/internal/platform/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewPostgresDB creates a new PostgreSQL database connection
func NewPostgresDB(cfg *config.DatabaseConfig, log *zap.Logger) (*gorm.DB, error) {
	dsn := cfg.GetDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Info("Database connected successfully")
	return db, nil
}

// AutoMigrate runs database migrations (only in development)
func AutoMigrate(db *gorm.DB, log *zap.Logger, env string) error {
	// if env != "development" {
	// 	log.Info("Skipping auto-migration in non-development environment", zap.String("env", env))
	// 	return nil
	// }

	log.Info("Running database auto-migrations (development only)")

	err := db.AutoMigrate(&domain.User{})
	if err != nil {
		return fmt.Errorf("failed to run auto-migrations: %w", err)
	}

	log.Info("Database auto-migrations completed successfully")
	return nil
}

// RunMigrations runs SQL migrations using golang-migrate
func RunMigrations(dsn string, log *zap.Logger) error {
	log.Info("Running SQL migrations")

	m, err := migrate.New(
		"file://migrations",
		dsn,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Info("SQL migrations completed successfully")
	return nil
}
