package requestid

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
)

var (
	requestID string
	once      sync.Once
)

// Generate creates a unique request ID for this CLI invocation
func Generate() string {
	once.Do(func() {
		bytes := make([]byte, 8) // 11 character base64 string
		rand.Read(bytes)
		requestID = base64.RawURLEncoding.EncodeToString(bytes)
	})
	return requestID
}

// Get returns the current request ID, generating one if it doesn't exist
func Get() string {
	if requestID == "" {
		return Generate()
	}
	return requestID
}

// AddToRequest adds the request ID header to an HTTP request
func AddToRequest(req *http.Request) {
	req.Header.Set("X-Request-ID", Get())
}

// FormatError formats an error message with the request ID
func FormatError(message string) string {
	return message + " (req:" + Get() + ")"
}

// FormatWarning formats a warning message with the request ID
func FormatWarning(message string) string {
	return message + " (req:" + Get() + ")"
}
