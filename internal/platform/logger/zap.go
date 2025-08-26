package logger

import (
	"os"
	"time"

	"github.com/Dekamond/otp-auth-service/internal/platform/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewLogger(logConfig *config.LoggingConfig) (*zap.Logger, error) {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.StacktraceKey = ""

	// Determine environment and format
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	format := "console"
	if logConfig != nil && logConfig.Format != "" {
		format = logConfig.Format
	}

	// Use console encoder for development with enhanced colors
	if env == "development" || format == "console" {
		config.Encoding = "console"
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		config.EncoderConfig.EncodeDuration = zapcore.StringDurationEncoder
		config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

		// Enhanced color configuration
		config.EncoderConfig.MessageKey = "msg"
		config.EncoderConfig.LevelKey = "level"
		config.EncoderConfig.CallerKey = "caller"
		config.EncoderConfig.TimeKey = "time"
		config.EncoderConfig.NameKey = "logger"

		// Custom time format for better readability
		config.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(t.Format("2006-01-02 15:04:05"))
		}
	} else {
		// Production configuration with JSON output
		config.Encoding = "json"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		config.EncoderConfig.EncodeDuration = zapcore.SecondsDurationEncoder
		config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	}

	// Set log level
	if logConfig != nil && logConfig.Level != "" {
		level, err := zapcore.ParseLevel(logConfig.Level)
		if err == nil {
			config.Level = zap.NewAtomicLevelAt(level)
		}
	}

	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return logger, nil
}
