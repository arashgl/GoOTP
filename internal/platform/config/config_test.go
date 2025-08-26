package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsDevelopment(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected bool
	}{
		{"empty env", "", true},
		{"development env", "development", true},
		{"dev env", "dev", true},
		{"production env", "production", false},
		{"staging env", "staging", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv("ENV", tt.envValue)
				defer os.Unsetenv("ENV")
			} else {
				os.Unsetenv("ENV")
			}

			result := isDevelopment()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLoadEnvFile(t *testing.T) {
	// Test when .env file doesn't exist
	err := loadEnvFile()
	assert.NoError(t, err, "Should not error when .env file doesn't exist")

	// Test with a temporary .env file
	tempEnvContent := "TEST_VAR=test_value\nANOTHER_VAR=another_value"
	tempFile := ".env.test"

	err = os.WriteFile(tempFile, []byte(tempEnvContent), 0644)
	assert.NoError(t, err)
	defer os.Remove(tempFile)

	// Temporarily rename .env.test to .env
	if _, err := os.Stat(".env"); err == nil {
		os.Rename(".env", ".env.backup")
		defer os.Rename(".env.backup", ".env")
	}

	os.Rename(tempFile, ".env")
	defer func() {
		if _, err := os.Stat(".env"); err == nil {
			os.Remove(".env")
		}
	}()

	err = loadEnvFile()
	assert.NoError(t, err, "Should load .env file successfully")

	// Verify environment variables were set
	assert.Equal(t, "test_value", os.Getenv("TEST_VAR"))
	assert.Equal(t, "another_value", os.Getenv("ANOTHER_VAR"))
}
