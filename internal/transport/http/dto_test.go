package http

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidatePhone(t *testing.T) {
	validate := validator.New()
	RegisterCustomValidators(validate)

	tests := []struct {
		name     string
		phone    string
		expected bool
	}{
		// Valid mobile numbers
		{"Valid mobile number", "09123456789", true},
		{"Valid mobile with spaces", "0912 345 6789", true},
		{"Valid mobile with dashes", "0912-345-6789", true},
		{"Valid mobile with parentheses", "0912(345)6789", true},
		{"Valid mobile mixed formatting", "0912-345 6789", true},

		// Valid landline numbers
		{"Valid landline number", "02112345678", true},
		{"Valid landline with spaces", "021 123 45678", true},
		{"Valid landline with dashes", "021-123-45678", true},

		// Valid international format
		{"Valid international mobile", "+989123456789", true},
		{"Valid international landline", "+982112345678", true},

		// Invalid numbers
		{"Invalid mobile (too short)", "0912345678", false},
		{"Invalid mobile (too long)", "091234567890", false},
		{"Invalid mobile (wrong prefix)", "08123456789", false},
		{"Invalid landline (too short)", "021123456", false},
		{"Invalid landline (too long)", "021123456789", false},
		{"Invalid international (wrong country code)", "+97123456789", false},
		{"Invalid international (too short)", "+98912345678", false},
		{"Invalid international (too long)", "+9891234567890", false},
		{"Empty string", "", false},
		{"Random string", "not a phone number", false},
		{"Only digits", "1234567890", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := RequestOTPRequest{Phone: tt.phone}
			err := validate.Struct(req)

			if tt.expected && err != nil {
				t.Errorf("Expected valid phone number '%s', but got validation error: %v", tt.phone, err)
			}
			if !tt.expected && err == nil {
				t.Errorf("Expected invalid phone number '%s', but validation passed", tt.phone)
			}
		})
	}
}

func TestNormalizeIranianPhone(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// Already international format
		{"Already international mobile", "+989123456789", "+989123456789"},
		{"Already international landline", "+982112345678", "+982112345678"},

		// Mobile numbers to normalize
		{"Mobile number", "09123456789", "+989123456789"},
		{"Mobile with spaces", "0912 345 6789", "+989123456789"},
		{"Mobile with dashes", "0912-345-6789", "+989123456789"},
		{"Mobile with parentheses", "0912(345)6789", "+989123456789"},

		// Landline numbers to normalize
		{"Landline number", "02112345678", "+982112345678"},
		{"Landline with spaces", "021 123 45678", "+982112345678"},
		{"Landline with dashes", "021-123-45678", "+982112345678"},

		// Invalid formats (should return original)
		{"Invalid format", "1234567890", "1234567890"},
		{"Empty string", "", ""},
		{"Random string", "not a phone", "not a phone"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizeIranianPhone(tt.input)
			if result != tt.expected {
				t.Errorf("NormalizeIranianPhone('%s') = '%s', expected '%s'", tt.input, result, tt.expected)
			}
		})
	}
}

func TestPhoneNumberEdgeCases(t *testing.T) {
	validate := validator.New()
	RegisterCustomValidators(validate)

	// Test edge cases
	edgeCases := []struct {
		name     string
		phone    string
		expected bool
	}{
		{"Minimum valid mobile", "0912345678", false},   // 10 digits, should be 11
		{"Maximum valid mobile", "09123456789", true},   // 11 digits
		{"Minimum valid landline", "0212345678", true},  // 10 digits
		{"Maximum valid landline", "02123456789", true}, // 11 digits, also valid
		{"International with spaces", "+98 912 345 6789", true},
		{"International with dashes", "+98-912-345-6789", true},
	}

	for _, tt := range edgeCases {
		t.Run(tt.name, func(t *testing.T) {
			req := RequestOTPRequest{Phone: tt.phone}
			err := validate.Struct(req)

			if tt.expected && err != nil {
				t.Errorf("Expected valid phone number '%s', but got validation error: %v", tt.phone, err)
			}
			if !tt.expected && err == nil {
				t.Errorf("Expected invalid phone number '%s', but validation passed", tt.phone)
			}
		})
	}
}
