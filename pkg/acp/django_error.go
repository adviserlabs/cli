package acp

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func handleDjangoError(resp *http.Response) error {
	m := map[string]any{}
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		// Not Found, Internal Server Error, etc.
		return fmt.Errorf("%s", http.StatusText(resp.StatusCode))
	}

	for _, value := range m {
		// Generic Django error
		if _, ok := m["detail"]; ok {
			return fmt.Errorf("%v", m["detail"])
		}

		// Serialization error
		if value, ok := value.([]any); ok && len(value) > 0 {
			return fmt.Errorf("%v", value[0])
		}

		// Unknown error
		return fmt.Errorf("%v", value)
	}

	return fmt.Errorf("empty response")
}
