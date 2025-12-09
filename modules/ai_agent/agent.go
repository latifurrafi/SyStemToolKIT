package ai_agent

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/rafi/SySToolkiT/internal/common"
)

// AgentWrapper wraps the Rust AI agent binary
type AgentWrapper struct {
	BinaryPath string
}

// NewAgentWrapper creates a new agent wrapper with default or custom path
func NewAgentWrapper(binaryPath string) (*AgentWrapper, error) {
	wrapper := &AgentWrapper{}

	// Determine binary path
	if binaryPath != "" {
		wrapper.BinaryPath = binaryPath
	} else {
		// Try to find the binary relative to project root
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get working directory: %w", err)
		}
		wrapper.BinaryPath = filepath.Join(wd, "Ai_Agent", "target", "debug", "agent")
	}

	// Check if binary exists
	if _, err := os.Stat(wrapper.BinaryPath); os.IsNotExist(err) {
		// Try release build path
		releasePath := filepath.Join(filepath.Dir(wrapper.BinaryPath), "..", "release", "agent")
		if absReleasePath, err := filepath.Abs(releasePath); err == nil {
			if _, err := os.Stat(absReleasePath); err == nil {
				wrapper.BinaryPath = absReleasePath
			} else {
				return nil, fmt.Errorf("agent binary not found at %s or %s. Please build it first: cd Ai_Agent && cargo build", wrapper.BinaryPath, absReleasePath)
			}
		} else {
			return nil, fmt.Errorf("agent binary not found at %s. Please build it first: cd Ai_Agent && cargo build", wrapper.BinaryPath)
		}
	}

	return wrapper, nil
}

// ScrapeURL executes the Rust agent with scrape command for the given URL
// Returns the captured stdout output
func (a *AgentWrapper) ScrapeURL(url string) (string, error) {
	if url == "" {
		return "", fmt.Errorf("URL cannot be empty")
	}

	common.Logger.Printf("Executing agent scrape: %s\n", url)

	// Execute: ./agent scrape <url>
	cmd := exec.Command(a.BinaryPath, "scrape", url)

	// Capture stdout and stderr
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		// Include stderr in error message for debugging
		errMsg := stderr.String()
		if errMsg != "" {
			return "", fmt.Errorf("agent execution failed: %w\nstderr: %s", err, errMsg)
		}
		return "", fmt.Errorf("agent execution failed: %w", err)
	}

	output := stdout.String()
	if output == "" && stderr.String() != "" {
		// If stdout is empty but stderr has content, include it
		output = stderr.String()
	}

	return output, nil
}

// RunQuery executes the Rust agent with run command for the given query
// Returns the captured stdout output
func (a *AgentWrapper) RunQuery(query string) (string, error) {
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	common.Logger.Printf("Executing agent query: %s\n", query)

	// Execute: ./agent run <query>
	cmd := exec.Command(a.BinaryPath, "run", query)

	// Capture stdout and stderr
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		// Include stderr in error message for debugging
		errMsg := stderr.String()
		if errMsg != "" {
			return "", fmt.Errorf("agent execution failed: %w\nstderr: %s", err, errMsg)
		}
		return "", fmt.Errorf("agent execution failed: %w", err)
	}

	output := stdout.String()
	if output == "" && stderr.String() != "" {
		// If stdout is empty but stderr has content, include it
		output = stderr.String()
	}

	return output, nil
}

// GetBinaryPath returns the path to the agent binary
func (a *AgentWrapper) GetBinaryPath() string {
	return a.BinaryPath
}
