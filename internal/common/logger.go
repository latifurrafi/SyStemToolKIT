package common

import (
	"log"
	"os"
)

var (
	// Logger is the shared logger instance used across all modules
	// It writes to stderr with a consistent format
	Logger *log.Logger
)

// InitLogger initializes the shared logger instance.
// The logger writes to stderr with a consistent prefix and format.
// All modules should use this logger for consistent log output.
func InitLogger() {
	Logger = log.New(os.Stderr, "[SySToolkiT] ", log.LstdFlags|log.Lshortfile)
}

