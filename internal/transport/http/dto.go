package http

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// RequestOTPRequest represents the request for OTP generation
type RequestOTPRequest struct {
	Phone string `json:"phone" validate:"required,phone"`
}

// VerifyOTPRequest represents the request for OTP verification
type VerifyOTPRequest struct {
	Phone string `json:"phone" validate:"required,phone"`
	OTP   string `json:"otp" validate:"required,min=4,max=12,numeric"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	Token string `json:"token"`
	User  any    `json:"user"`
}

// UserResponse represents a user response
type UserResponse struct {
	ID           uint   `json:"id"`
	Phone        string `json:"phone"`
	RegisteredAt string `json:"registered_at"`
}

// UserListResponse represents paginated user list response
type UserListResponse struct {
	Users      []UserResponse `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}

// RegisterCustomValidators registers custom validation rules
func RegisterCustomValidators(v *validator.Validate) {
	v.RegisterValidation("phone", validatePhone)
}

// validatePhone validates Iranian phone number format
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()

	// Iranian phone number patterns:
	// Mobile: 09XXXXXXXXX (11 digits starting with 09)
	// Landline: 0XXXXXXXXX (10-11 digits starting with 0, area codes can be 2-3 digits)
	// International format: +98XXXXXXXXX (with country code +98)

	// Remove any spaces, dashes, or parentheses for validation
	cleanPhone := regexp.MustCompile(`[\s\-\(\)]`).ReplaceAllString(phone, "")

	// Mobile number pattern (09XXXXXXXXX) - 11 digits total
	mobileRegex := regexp.MustCompile(`^09\d{9}$`)
	if mobileRegex.MatchString(cleanPhone) {
		return true
	}

	// Landline pattern (0XXXXXXXXX) - 10-11 digits total
	// Area codes can be 2-3 digits, so total length can be 10-11 digits
	// But must start with 0 and have proper area code patterns
	// Exclude numbers starting with 08 or 09 (which are mobile numbers)
	landlineRegex := regexp.MustCompile(`^0[1-79]\d{8,9}$`)
	if landlineRegex.MatchString(cleanPhone) && !strings.HasPrefix(cleanPhone, "09") {
		return true
	}

	// International format (+98XXXXXXXXX) - 13 characters total
	internationalRegex := regexp.MustCompile(`^\+98\d{10}$`)
	if internationalRegex.MatchString(cleanPhone) {
		return true
	}

	return false
}

// NormalizeIranianPhone normalizes Iranian phone numbers to international format (+98XXXXXXXXX)
func NormalizeIranianPhone(phone string) string {
	// Remove any spaces, dashes, or parentheses
	cleanPhone := regexp.MustCompile(`[\s\-\(\)]`).ReplaceAllString(phone, "")

	// If already in international format, return as is
	if regexp.MustCompile(`^\+98\d{10}$`).MatchString(cleanPhone) {
		return cleanPhone
	}

	// If mobile number (09XXXXXXXXX), convert to international
	if regexp.MustCompile(`^09\d{9}$`).MatchString(cleanPhone) {
		return "+98" + cleanPhone[1:] // Remove 0 and add +98
	}

	// If landline (0XXXXXXXXX), convert to international
	if regexp.MustCompile(`^0[1-79]\d{8,9}$`).MatchString(cleanPhone) {
		return "+98" + cleanPhone[1:] // Remove 0 and add +98
	}

	// If invalid format, return original
	return phone
}
