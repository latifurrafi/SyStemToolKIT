package common

import (
	"os"
)

// Config holds application-wide configuration
// This can be extended to support configuration files, environment variables, etc.
type Config struct {
	Verbose    bool   // Enable verbose logging
	LogLevel   string // Log level (debug, info, warn, error)
	OutputPath string // Default output path for file operations
}

// DefaultConfig returns a default configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Verbose:    false,
		LogLevel:   "info",
		OutputPath: "",
	}
}

// LoadConfig loads configuration from environment variables or config file.
// Currently returns default config, but can be extended to read from:
// - Environment variables (e.g., SYSTOOLKIT_VERBOSE, SYSTOOLKIT_LOG_LEVEL)
// - Configuration file (e.g., ~/.systoolkit/config.yaml)
// - Command-line flags (handled by cobra)
func LoadConfig() (*Config, error) {
	config := DefaultConfig()

	// Load from environment variables if available
	if os.Getenv("SYSTOOLKIT_VERBOSE") == "true" {
		config.Verbose = true
	}

	if logLevel := os.Getenv("SYSTOOLKIT_LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}

	if outputPath := os.Getenv("SYSTOOLKIT_OUTPUT_PATH"); outputPath != "" {
		config.OutputPath = outputPath
	}

	return config, nil
}

