package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

// Command structure for UI navigation
type CommandOption struct {
	Name        string
	Description string
	SubCommands []*CommandOption
	CobraCmd    func() *cobra.Command
	Parent      *CommandOption // Reference to parent command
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
	// Initialize root commands
	rootCommands := []*CommandOption{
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

	// Add subcommands by examining the actual cobra commands
	for _, cmd := range rootCommands {
		if cmd.CobraCmd != nil {
			cobraCmd := cmd.CobraCmd()
			for _, subCmd := range cobraCmd.Commands() {
				subCommand := &CommandOption{
					Name:        subCmd.Name(),
					Description: subCmd.Short,
					Parent:      cmd,
					// Don't set CobraCmd for subcommands as we'll use the parent's CobraCmd
				}
				cmd.SubCommands = append(cmd.SubCommands, subCommand)
			}
		}
	}

	return rootCommands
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
	s.WriteString(titleStyle.Render(" "+m.title+" ") + "\n\n")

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
	s.WriteString("↑↓ Navigate | Enter Select | q Quit\n")

	return s.String()
}

// promptForCommandInput handles command-specific inputs
func promptForCommandInput(cmdPath string, reader *bufio.Reader) []string {
	var args []string

	if cmdPath == "run" {
		// First, prompt for the command to run
		fmt.Print("Enter command to run: ")
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(cmd)
		if cmd != "" {
			args = append(args, cmd)
		}

		// The run command requires either a cluster ID or --force-create flag
		fmt.Println("\nDo you want to:")
		fmt.Println("1. Use an existing cluster (--cluster)")
		fmt.Println("2. Create a new cluster (--force-create)")
		fmt.Print("Enter choice (1/2): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		if choice == "1" {
			fmt.Print("Enter cluster ID: ")
			clusterId, _ := reader.ReadString('\n')
			clusterId = strings.TrimSpace(clusterId)
			if clusterId != "" {
				args = append(args, "--cluster", clusterId)
			}
		} else {
			args = append(args, "--force-create")
		}

		// Ask for other useful run command flags
		fmt.Print("Specify cloud provider (default: aws): ")
		cloud, _ := reader.ReadString('\n')
		cloud = strings.TrimSpace(cloud)
		if cloud != "" {
			args = append(args, "--cloud", cloud)
		}

		fmt.Print("Specify region (default is based on cloud): ")
		region, _ := reader.ReadString('\n')
		region = strings.TrimSpace(region)
		if region != "" {
			args = append(args, "--region", region)
		}

		fmt.Print("Clean up cluster after run? (y/n, default: n): ")
		cleanup, _ := reader.ReadString('\n')
		cleanup = strings.TrimSpace(strings.ToLower(cleanup))
		if cleanup == "y" || cleanup == "yes" {
			args = append(args, "--clean")
		}

		return args
	} else if cmdPath == "cluster create" {
		// Handle cluster create command
		fmt.Print("Enter cloud provider (aws, gcp, azure): ")
		cloud, _ := reader.ReadString('\n')
		cloud = strings.TrimSpace(cloud)
		if cloud != "" {
			args = append(args, "--cloud", cloud)
		}

		fmt.Print("Enter region: ")
		region, _ := reader.ReadString('\n')
		region = strings.TrimSpace(region)
		if region != "" {
			args = append(args, "--region", region)
		}

		return args
	}

	// For other commands, use generic argument handling
	minArgs := 1 // Default minimum
	i := 1
	for {
		argumentName := fmt.Sprintf("Argument %d", i)
		fmt.Printf("Enter %s: ", argumentName)
		inputArg, _ := reader.ReadString('\n')
		inputArg = strings.TrimSpace(inputArg)

		if inputArg != "" {
			args = append(args, inputArg)
		}

		// Check if we've collected the minimum required arguments
		if i >= minArgs {
			// Ask if the user wants to add more arguments
			fmt.Print("Add another argument? (y/n): ")
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				break
			}
		}

		i++
	}

	return args
}

// ExecuteUI starts the interactive UI mode
func ExecuteUI() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Use .env file for extra configuration environment variables.\n")
	}

	// Main UI loop - continue until user explicitly quits
	for {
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

		// If no command was selected, user quit the UI
		if m.selectedCommand == nil {
			// User explicitly quit (pressed q or ctrl+c)
			break
		}

		// Get the actual command to execute
		var cmdToExecute *CommandOption
		var subArgs []string

		// If it's a subcommand, we need to use the parent's CobraCmd
		if m.selectedCommand.Parent != nil {
			cmdToExecute = m.selectedCommand.Parent
			subArgs = []string{m.selectedCommand.Name}
		} else {
			cmdToExecute = m.selectedCommand
			subArgs = []string{}
		}

		// Make sure we have a command to execute
		if cmdToExecute.CobraCmd == nil {
			fmt.Println("Error: No command to execute")
			continue // Return to UI rather than exiting
		}

		// Build the full command path for display
		var displayPath []string
		if m.selectedCommand.Parent != nil {
			displayPath = append(displayPath, m.selectedCommand.Parent.Name)
		}
		displayPath = append(displayPath, m.selectedCommand.Name)
		fmt.Printf("\nExecuting: %s\n", strings.Join(displayPath, " "))

		// Get the Cobra command
		cmd := cmdToExecute.CobraCmd()

		// Always prompt for command-specific input in UI mode
		reader := bufio.NewReader(os.Stdin)
		additionalArgs := promptForCommandInput(strings.Join(displayPath, " "), reader)
		subArgs = append(subArgs, additionalArgs...)

		// Set up args for the command
		cmd.SetArgs(subArgs)

		// Execute the Cobra command
		if err := cmd.Execute(); err != nil {
			fmt.Printf("Error executing command: %v\n", err)
			// Continue instead of exiting, so user can try another command
		}
	}
}
