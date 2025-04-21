package input

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Field defines a prompt with optional validation and default value
type Field struct {
	Key         string
	Prompt      string
	Default     string
	Validator   func(string) bool // return true if valid
	ErrorPrompt string
}

// CollectInputFields prompts the user for input, using defaults and validation
func CollectInputFields(fields []Field) map[string]string {
	reader := bufio.NewReader(os.Stdin)
	result := make(map[string]string)

	for _, field := range fields {
		for {
			// Show prompt with default value if provided
			fullPrompt := field.Prompt
			if field.Default != "" {
				fullPrompt = fmt.Sprintf("%s (default to %s): ", strings.TrimSpace(fullPrompt), field.Default)
			} else {
				fullPrompt = fullPrompt + ": "
			}

			fmt.Print(fullPrompt)
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)

			// Use default if input is empty and default is set
			if input == "" && field.Default != "" {
				input = field.Default
			}

			// Validate input if validator exists
			if field.Validator != nil && !field.Validator(input) {
				fmt.Printf("Invalid input for %s. Please try again. %s\n", field.Key, field.ErrorPrompt)
				continue
			}

			result[field.Key] = input
			break
		}
	}

	return result
}
