package input

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Field defines a prompt with optional validation and default value
type Field struct {
	Key         string
	Prompt      string
	Default     string
	Validator   func(string) bool // return true if valid
	ErrorPrompt string
	PreMessage  string // Optional message to display before the input field
}

// inputModel represents the model for a single text input field
type inputModel struct {
	textInput textinput.Model
	field     Field
	done      bool
	cancelled bool
	value     string
}

func (m inputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m inputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			// Get the raw input value first
			rawInput := m.textInput.Value()
			var input string
			
			// Allow single space as a way to force empty value
			if rawInput == " " {
				input = ""
			} else {
				input = strings.TrimSpace(rawInput)
				// Use default if input is empty and default is set
				if input == "" && m.field.Default != "" {
					input = m.field.Default
				}
			}

			// Validate input if validator exists
			if m.field.Validator != nil && !m.field.Validator(input) {
				// Reset the input and show error
				m.textInput.SetValue("")
				m.textInput.Placeholder = fmt.Sprintf("Invalid input. %s", m.field.ErrorPrompt)
				return m, nil
			}

			m.value = input
			m.done = true
			return m, tea.Quit

		case tea.KeyCtrlC, tea.KeyEsc:
			// Mark as cancelled and quit
			m.cancelled = true
			return m, tea.Quit
		}
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m inputModel) View() string {
	return m.textInput.View()
}

// CollectInputFields prompts the user for input, using defaults and validation
func CollectInputFields(fields []Field) map[string]string {
	result := make(map[string]string)

	for _, field := range fields {
		// Display pre-message if provided (e.g., suggestions)
		if field.PreMessage != "" {
			fmt.Println(field.PreMessage)
		}

		// Create text input model
		ti := textinput.New()

		// Set placeholder and prompt behavior based on whether there's a default
		if field.Default != "" {
			// Show simplified prompt with default as placeholder text
			fmt.Printf("%s (press ENTER for default)\n", field.Prompt)
			ti.Placeholder = field.Default
			ti.Prompt = "> "
		} else {
			ti.Placeholder = field.Prompt
			ti.Prompt = "> "
		}

		ti.Focus()
		ti.CharLimit = 256
		ti.Width = 80

		m := inputModel{
			textInput: ti,
			field:     field,
		}

		// Run the bubbletea program
		p := tea.NewProgram(m)
		finalModel, err := p.Run()
		if err != nil {
			// Fallback to simple input if bubbletea fails
			fmt.Printf("%s: ", field.Prompt)
			var input string
			fmt.Scanln(&input)
			if input == "" && field.Default != "" {
				input = field.Default
			}
			result[field.Key] = input
			continue
		}

		// Check if user cancelled with Ctrl-C
		if final, ok := finalModel.(inputModel); ok && final.cancelled {
			fmt.Println("\nOperation cancelled.")
			os.Exit(1)
		}

		// Extract the final value and show the completed result
		if final, ok := finalModel.(inputModel); ok && final.done {
			result[field.Key] = final.value
			// Overwrite the initial prompt line with the clean result
			displayPrompt := strings.TrimPrefix(field.Prompt, "Enter the ")
			displayPrompt = strings.TrimPrefix(displayPrompt, "Enter your ")
			displayPrompt = strings.TrimPrefix(displayPrompt, "Enter ")
			// Ensure first letter is capitalized
			if len(displayPrompt) > 0 {
				displayPrompt = strings.ToUpper(string(displayPrompt[0])) + displayPrompt[1:]
			}
			// Move cursor up one line, clear it, and write the clean result
			fmt.Printf("\033[1A\033[K%s: %s\n", displayPrompt, final.value)
		}
	}

	return result
}
