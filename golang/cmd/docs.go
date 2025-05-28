package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

func NewCliDocsCmd() *cobra.Command {
	docsCmd := &cobra.Command{
		Use:   "docs",
		Short: "Generate documentation for all commands in Markdown format",
		Long:  "Generate comprehensive documentation for all commands and subcommands in Markdown format",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Get the root command
			rootCmd := cmd.Root()
			
			// Generate comprehensive documentation
			return generateComprehensiveDocs(rootCmd, os.Stdout)
		},
	}

	return docsCmd
}

func generateComprehensiveDocs(rootCmd *cobra.Command, writer *os.File) error {
	// Generate docs for root command first
	err := doc.GenMarkdown(rootCmd, writer)
	if err != nil {
		return err
	}
	
	// Add separator
	fmt.Fprintf(writer, "\n---\n\n")
	
	// Recursively generate docs for all subcommands
	return generateSubcommandDocs(rootCmd, writer, "")
}

func generateSubcommandDocs(cmd *cobra.Command, writer *os.File, prefix string) error {
	for _, subCmd := range cmd.Commands() {
		// Skip help commands
		if subCmd.Name() == "help" {
			continue
		}
		
		// Generate header with full command path
		fullPath := prefix + subCmd.Name()
		fmt.Fprintf(writer, "## %s\n\n", fullPath)
		
		// Generate markdown for this subcommand
		var buf strings.Builder
		err := doc.GenMarkdown(subCmd, &buf)
		if err != nil {
			return err
		}
		
		// Write the content, but skip the first line (which is the title)
		lines := strings.Split(buf.String(), "\n")
		if len(lines) > 1 {
			fmt.Fprintf(writer, "%s\n", strings.Join(lines[1:], "\n"))
		}
		
		// Add separator
		fmt.Fprintf(writer, "\n---\n\n")
		
		// Recursively process subcommands
		err = generateSubcommandDocs(subCmd, writer, fullPath+" ")
		if err != nil {
			return err
		}
	}
	
	return nil
}