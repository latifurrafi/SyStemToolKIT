package ai_agent

import (
	"fmt"

	"github.com/rafi/SySToolkiT/internal/common"
	"github.com/spf13/cobra"
)

var (
	agentPath string
	url       string
	query     string
)

// NewCommand creates the ai_agent command
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ai [flags] [query]",
		Short: "Run the AI Agent (Rust binary wrapper)",
		Long: `Execute the Rust AI Agent binary. This module wraps the Rust agent
located in the Ai_Agent directory.

Examples:
  oslab ai --url https://example.com
  oslab ai "scrape https://example.com and summarize"
  oslab ai --query "What is the weather?"`,
		RunE: runAIAgent,
	}

	cmd.Flags().StringVar(&agentPath, "path", "", "Path to the Rust agent binary (default: ./Ai_Agent/target/debug/agent)")
	cmd.Flags().StringVar(&url, "url", "", "URL to scrape using the agent")
	cmd.Flags().StringVar(&query, "query", "", "Query to run through the agent")

	return cmd
}

func runAIAgent(cmd *cobra.Command, args []string) error {
	common.Logger.Println("Starting AI Agent")

	// Create agent wrapper
	wrapper, err := NewAgentWrapper(agentPath)
	if err != nil {
		return fmt.Errorf("failed to initialize agent wrapper: %w", err)
	}

	common.Logger.Printf("Using agent binary: %s\n", wrapper.GetBinaryPath())

	var output string

	// Priority: --url flag > --query flag > positional args
	if url != "" {
		// Scrape URL mode
		output, err = wrapper.ScrapeURL(url)
		if err != nil {
			return fmt.Errorf("failed to scrape URL: %w", err)
		}
	} else if query != "" {
		// Run query mode
		output, err = wrapper.RunQuery(query)
		if err != nil {
			return fmt.Errorf("failed to run query: %w", err)
		}
	} else if len(args) > 0 {
		// Use positional arguments as query
		queryStr := args[0]
		output, err = wrapper.RunQuery(queryStr)
		if err != nil {
			return fmt.Errorf("failed to run query: %w", err)
		}
	} else {
		// No input provided
		return fmt.Errorf("no input provided. Use --url <URL>, --query <query>, or provide a query as argument")
	}

	// Print the captured output
	fmt.Print(output)

	return nil
}
