package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Command structure for UI navigation
type CommandOption struct {
	Name        string
	Description string
	SubCommands []*CommandOption
	CobraCmd    func() *cobra.Command
}

// UI model for BubbleTea
type uiModel struct {
	commands        []*CommandOption
	cursor          int
	selectedCommand *CommandOption
	breadcrumbs     []*CommandOption
	title           string
}

// Styling
var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#383838")).
		Padding(0, 0, 0, 1)

	normalStyle = lipgloss.NewStyle().
		Padding(0, 0, 0, 2)

	breadcrumbStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7D56F4"))
)

// Initialize the command tree
func buildCommandTree() []*CommandOption {
	return []*CommandOption{
		{
			Name:        "aisuggest",
			Description: "AI suggestions for your commands",
			CobraCmd:    NewAISuggestCmd,
		},
		{
			Name:        "billing",
			Description: "Manage your billing",
			CobraCmd:    NewBillingCmd,
		},
		{
			Name:        "cluster",
			Description: "Create and manage clusters",
			CobraCmd:    NewClusterCmd,
			SubCommands: []*CommandOption{
				{Name: "list", Description: "List all clusters"},
				{Name: "create", Description: "Create a new cluster"},
				{Name: "delete", Description: "Delete a cluster"},
			},
		},
		{
			Name:        "info",
			Description: "Display system information",
			CobraCmd:    NewInfoCmd,
		},
		{
			Name:        "invite",
			Description: "Invite users to your organization",
			CobraCmd:    NewInviteCmd,
		},
		{
			Name:        "job",
			Description: "Manage jobs",
			CobraCmd:    NewJobCmd,
			SubCommands: []*CommandOption{
				{Name: "list", Description: "List all jobs"},
				{Name: "create", Description: "Create a new job"},
				{Name: "delete", Description: "Delete a job"},
			},
		},
		{
			Name:        "login",
			Description: "Login to Adviser",
			CobraCmd:    NewLoginCmd,
		},
		{
			Name:        "run",
			Description: "Run a command on a cluster",
			CobraCmd:    NewRunCmd,
		},
		{
			Name:        "signup",
			Description: "Sign up for Adviser",
			CobraCmd:    NewSignupCmd,
		},
		{
			Name:        "update",
			Description: "Update the CLI",
			CobraCmd:    NewCliCmd, // The update command is part of the CLI command
		},
	}
}

// Initialize the UI model
func initialModel() uiModel {
	commands := buildCommandTree()
	return uiModel{
		commands:    commands,
		title:       "Adviser CLI",
		breadcrumbs: []*CommandOption{},
	}
}

// Init is called at program start
func (m uiModel) Init() tea.Cmd {
	return nil
}

// Update handles all UI interactions
func (m uiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.commands)-1 {
				m.cursor++
			}

		case "enter", " ":
			selected := m.commands[m.cursor]
			
			// If there are subcommands, navigate to them
			if len(selected.SubCommands) > 0 {
				m.breadcrumbs = append(m.breadcrumbs, selected)
				m.commands = selected.SubCommands
				m.cursor = 0
				return m, nil
			}
			
			// Otherwise, select the command for execution
			m.selectedCommand = selected
			return m, tea.Quit

		case "left", "h", "backspace", "esc":
			// Go back to previous menu level if possible
			if len(m.breadcrumbs) > 0 {
				last := len(m.breadcrumbs) - 1
				parentCmd := m.breadcrumbs[last]
				
				// If we're at the first level, get the root commands
				if last == 0 {
					m.commands = buildCommandTree()
				} else {
					// Otherwise get the commands from the parent's parent
					parentParent := m.breadcrumbs[last-1]
					for _, cmd := range parentParent.SubCommands {
						if cmd.Name == parentCmd.Name {
							m.commands = parentParent.SubCommands
							break
						}
					}
				}
				
				// Update breadcrumbs and reset cursor
				m.breadcrumbs = m.breadcrumbs[:last]
				m.cursor = 0
			}
		}
	}
	
	return m, nil
}

// View renders the UI
func (m uiModel) View() string {
	var s strings.Builder

	// Render title
	s.WriteString(titleStyle.Render(" " + m.title + " ") + "\n\n")

	// Render breadcrumbs if any
	if len(m.breadcrumbs) > 0 {
		s.WriteString("Location: ")
		for i, crumb := range m.breadcrumbs {
			s.WriteString(breadcrumbStyle.Render(crumb.Name))
			if i < len(m.breadcrumbs)-1 {
				s.WriteString(" > ")
			}
		}
		s.WriteString("\n\n")
	}

	// Render command list
	for i, cmd := range m.commands {
		cmdText := fmt.Sprintf("%s", cmd.Name)
		if cmd.Description != "" {
			cmdText = fmt.Sprintf("%-15s - %s", cmd.Name, cmd.Description)
		}

		if i == m.cursor {
			s.WriteString(selectedStyle.Render("> " + cmdText))
		} else {
			s.WriteString(normalStyle.Render("  " + cmdText))
		}
		
		// Show an indicator if the command has subcommands
		if len(cmd.SubCommands) > 0 {
			s.WriteString(" →")
		}
		
		s.WriteString("\n")
	}

	// Render bottom help
	s.WriteString("\n")
	if len(m.breadcrumbs) > 0 {
		s.WriteString("← Back | ")
	}
	s.WriteString("↑/↓ Navigate | Enter Select | q Quit\n")

	return s.String()
}

// ExecuteUI starts the interactive UI mode
func ExecuteUI() {
	p := tea.NewProgram(initialModel())
	model, err := p.Run()
	if err != nil {
		fmt.Printf("Error running UI: %v\n", err)
		os.Exit(1)
	}

	// Extract the final model to get the selected command
	m, ok := model.(uiModel)
	if !ok {
		fmt.Println("Error getting model state")
		os.Exit(1)
	}

	if m.selectedCommand != nil && m.selectedCommand.CobraCmd != nil {
		// Build the command path based on breadcrumbs
		var cmdPath []string
		for _, crumb := range m.breadcrumbs {
			cmdPath = append(cmdPath, crumb.Name)
		}
		cmdPath = append(cmdPath, m.selectedCommand.Name)
		
		fmt.Printf("Executing: %s\n", strings.Join(cmdPath, " "))
		
		// Get the cobra command
		cmd := m.selectedCommand.CobraCmd()
		
		// Set up args for the command
		cmd.SetArgs(cmdPath[1:]) // Skip the first element which is the command itself
		
		// Execute the cobra command
		if err := cmd.Execute(); err != nil {
			fmt.Printf("Error executing command: %v\n", err)
			os.Exit(1)
		}
	}
}