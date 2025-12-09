# SySToolkiT

A unified OS Toolkit providing comprehensive system analysis and operations tools.

## Project Structure

```
SySToolkiT/
├── cmd/
│   └── oslab/              # Main CLI entry point
│       └── main.go         # Unified CLI with all modules
├── modules/                 # Feature modules
│   ├── ai_agent/           # AI Agent wrapper (calls Rust binary)
│   │   ├── ai_agent.go     # CLI integration
│   │   └── agent.go        # Rust binary wrapper
│   ├── portscanner/        # Port scanning module
│   │   ├── portscanner.go  # CLI integration
│   │   └── scanner.go      # Core scanning logic
│   ├── filesystem/         # Virtual filesystem simulator
│   │   ├── filesystem.go   # CLI integration
│   │   └── fs.go           # Filesystem implementation
│   ├── procmon/            # Process monitoring
│   │   ├── procmon.go      # CLI integration
│   │   └── monitor.go      # Process monitoring logic
│   └── deadlock/           # Deadlock detection
│       ├── deadlock.go     # CLI integration
│       └── simulator.go    # Deadlock detection logic
├── internal/
│   └── common/             # Shared utilities
│       ├── logger.go       # Centralized logging
│       ├── config.go       # Configuration management
│       └── helpers.go      # Helper functions
├── examples/               # Example files
│   └── deadlock_*.json     # Deadlock scenario examples
├── Ai_Agent/               # Existing Rust AI Agent (preserved)
├── Portscanner/            # Existing Go port scanner (preserved)
├── go.mod                  # Go module definition
└── README.md
```

## Installation

1. Install dependencies:
```bash
go mod tidy
```

2. Build the CLI:
```bash
go build -o oslab ./cmd/oslab
```

## Installation

1. Install dependencies:
```bash
go mod tidy
```

2. Build the CLI:
```bash
go build -o oslab ./cmd/oslab
```

3. (Optional) Build Rust AI Agent:
```bash
cd Ai_Agent && cargo build
```

## Usage

### Main CLI

```bash
./oslab [command] [flags]
```

### Available Commands

#### AI Agent
```bash
# Scrape a URL
./oslab ai --url https://example.com

# Run a query
./oslab ai --query "scrape https://example.com and summarize"

# Use positional argument
./oslab ai "What is the weather?"

Flags:
  --path string    Path to Rust agent binary (default: ./Ai_Agent/target/debug/agent)
  --url string     URL to scrape
  --query string   Query to run through the agent
```

#### Port Scanner
```bash
# Basic scan
./oslab scan --target scanme.nmap.org --start 1 --end 1024

# Custom workers and timeout
./oslab scan --target 192.168.1.1 --start 20 --end 80 --workers 1000

# JSON output
./oslab scan --target example.com --start 1 --end 65535 --json

Flags:
  --target string   Target host (IP or domain) (required)
  --start int       Start port (default: 1)
  --end int         End port (default: 1024)
  --workers int     Max concurrent dial attempts (default: 500)
  --timeout int     Connect timeout in milliseconds (default: 300)
  --json            Output results as JSON
```

#### Filesystem
```bash
# Initialize filesystem
./oslab fs init

# List files
./oslab fs ls

# Write file
./oslab fs write test.txt "Hello, World!"

# Read file
./oslab fs read test.txt

# Delete file
./oslab fs delete test.txt
```

#### Process Monitor
```bash
# Start live process monitor (refreshes every 1 second)
./oslab procmon

# Custom refresh interval
./oslab procmon --interval 2s

# Press Ctrl+C to exit
```

#### Deadlock Detection
```bash
# Detect deadlock with example scenario
./oslab deadlock detect

# Simulate from JSON file
./oslab deadlock simulate examples/deadlock_scenario.json

# Verbose mode
./oslab deadlock detect --verbose
```

## Development

### Module Integration

- **AI Agent**: The `modules/ai_agent/` wrapper calls the Rust binary from `Ai_Agent/target/debug/agent`. Build the Rust agent first with `cd Ai_Agent && cargo build`.

- **Port Scanner**: The `modules/portscanner/` module uses the existing Go code from the `Portscanner/` directory. The implementation has been integrated into the module structure.

### Adding New Modules

1. Create a new directory under `modules/`
2. Implement a `NewCommand()` function that returns a `*cobra.Command`
3. Register the command in `cmd/oslab/main.go`

### Shared Utilities

Use `internal/common/` for shared functionality:
- `common.Logger` - Shared logger instance
- `common.Config` - Configuration management
- Helper functions in `common/helpers.go`

## License

[Add your license here]

