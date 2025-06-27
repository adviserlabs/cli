package validation

import (
	"fmt"
	"regexp"
)

// ValidatePasswordWithErrors validates password and returns validation result and error messages
func ValidatePasswordWithErrors(password string) (bool, []string) {
	passwordComplexityFailure := false
	var messages []string

	if len(password) < 8 {
		messages = append(messages, "Password must be at least 8 characters long.")
		passwordComplexityFailure = true
	}

	uppercaseRegex := regexp.MustCompile(`[A-Z]`)
	if !uppercaseRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one uppercase letter.")
		passwordComplexityFailure = true
	}

	lowercaseRegex := regexp.MustCompile(`[a-z]`)
	if !lowercaseRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one lowercase letter.")
		passwordComplexityFailure = true
	}

	digitRegex := regexp.MustCompile(`[0-9]`)
	if !digitRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one digit.")
		passwordComplexityFailure = true
	}

	specialCharRegex := regexp.MustCompile(`[\W_]`)
	if !specialCharRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one special character.")
		passwordComplexityFailure = true
	}

	return !passwordComplexityFailure, messages
}

// ValidatePassword validates password for a minimum length and complexity
func ValidatePassword(password string) bool {
	passwordComplexityFailure := false
	var messages []string

	if len(password) < 8 {
		messages = append(messages, "Password must be at least 8 characters long.")
		passwordComplexityFailure = true
	}

	uppercaseRegex := regexp.MustCompile(`[A-Z]`)
	if !uppercaseRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one uppercase letter.")
		passwordComplexityFailure = true
	}

	lowercaseRegex := regexp.MustCompile(`[a-z]`)
	if !lowercaseRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one lowercase letter.")
		passwordComplexityFailure = true
	}

	digitRegex := regexp.MustCompile(`[0-9]`)
	if !digitRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one digit.")
		passwordComplexityFailure = true
	}

	specialCharRegex := regexp.MustCompile(`[\W_]`)
	if !specialCharRegex.MatchString(password) {
		messages = append(messages, "Password must contain at least one special character.")
		passwordComplexityFailure = true
	}

	if passwordComplexityFailure {
		for _, message := range messages {
			fmt.Println(message)
		}
		return false
	}

	return true
}
