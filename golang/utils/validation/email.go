package validation

import (
	"errors"
	"regexp"
	"strings"
)

// EmailInfo contains normalized email
type EmailInfo struct {
	Normalized string
}

// ValidateEmail validates and normalizes an email address
func ValidateEmail(email string) (*EmailInfo, error) {
	// Simple validation for email format
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}

	email = strings.TrimSpace(email)
	
	// Basic regex for email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return nil, errors.New("email is not valid")
	}

	// Simple normalization (lowercase)
	normalizedEmail := strings.ToLower(email)
	
	return &EmailInfo{Normalized: normalizedEmail}, nil
}