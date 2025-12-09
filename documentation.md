# SYSTOOLKIT Documentation

> A modular operating systems toolkit combining Go and Rust for educational and practical systems programming

**Version:** 0.1.0  
**Last Updated:** December 9, 2025

---

## Table of Contents

- [1. Project Overview](#1-project-overview)
- [2. Architecture & Design](#2-architecture--design)
- [3. Module Documentation](#3-module-documentation)
  - [3.1 AI Agent (Rust)](#31-ai-agent-rust)
  - [3.2 Filesystem](#32-filesystem)
  - [3.3 Process Monitor](#33-process-monitor)
  - [3.4 Deadlock Simulator](#34-deadlock-simulator)
  - [3.5 Port Scanner](#35-port-scanner)
- [4. CLI Usage Guide](#4-cli-usage-guide)
- [5. Web Interface](#5-web-interface)
- [6. Setup & Installation](#6-setup--installation)
- [7. Configuration](#7-configuration)
- [8. Development Guide](#8-development-guide)
- [9. Implementation Details](#9-implementation-details)
- [10. Examples & Tutorials](#10-examples--tutorials)
- [11. Deployment](#11-deployment)
- [12. Troubleshooting](#12-troubleshooting)
- [13. Performance & Limitations](#13-performance--limitations)
- [14. Future Enhancements](#14-future-enhancements)
- [15. Contributing](#15-contributing)
- [16. References & Resources](#16-references--resources)

---

## 1. Project Overview

### Project name and tagline
**SYSTOOLKIT** — unified operating-systems lab toolkit (`oslab`) demonstrating systems programming concepts in Go and Rust.

### What it is / problem it solves
- Consolidates multiple educational OS utilities (virtual filesystem, process monitoring, deadlock simulation, port scanning, AI-assisted scraping/querying) into one cohesive CLI and optional web dashboard.
- Provides runnable, inspectable implementations for students and practitioners to explore concurrency, filesystems, networking, and cross-language orchestration.

### Key features
- Modular Go CLI (`oslab`) wiring distinct subsystems behind Cobra commands.
- Rust-powered AI agent wrapped from Go for scraping/LLM queries.
- Block-based virtual filesystem with superblock, inode table, bitmap allocation, and basic CRUD operations persisted to `disk.bin`.
- `/proc`-driven process monitor with live terminal dashboard and HTTP API for the web UI.
- Deadlock simulator using waits-for graph construction and DFS cycle detection with JSON scenarios.
- Concurrent TCP port scanner with configurable workers, timeouts, and banner grabbing.
- HTTP server exposing JSON APIs feeding a Tailwind single-page dashboard.

### Technology stack
- **Go** 1.21 (`go.mod`) for CLI, modules, HTTP server.
  - Core deps: `github.com/spf13/cobra` (CLI), standard library for OS/network/files.
- **Rust** 1.72+ recommended (Cargo edition 2021) for AI agent binary.
  - Deps: `tokio` 1.40, `reqwest` 0.12, `serde`/`serde_json`, `clap` 4.5, `anyhow`, `async-trait`, `colored`, `scraper`, `dotenv`.
- Frontend: Vanilla JS + Tailwind CDN (`web/index.html`, `web/app.js`).

### Target audience and use cases
- CS students exploring OS concepts with runnable code.
- Systems / security practitioners needing quick tooling demos (port scans, proc introspection).
- Researchers/instructors needing reproducible lab exercises (deadlock, filesystem).
- Developers integrating Rust binaries with Go orchestrators.

---

## 2. Architecture & Design

### High-level architecture (ASCII)
```
                         +-------------------------+
                         |      oslab (Go CLI)     |
                         | cobra root cmd/version  |
                         +-----------+-------------+
                                     |
     +---------------+---------------+-------------------------------+
     |               |               |               |               |
+----v----+    +-----v-----+   +-----v------+   +----v-----+   +-----v------+
| ai      |    | filesystem|   | procmon    |   | deadlock |   | portscanner|
| module  |    | module    |   | module     |   | module   |   | module     |
| (Go)    |    | (Go VFS)  |   | (/proc)    |   | (DFS WFG)|   | (TCP scan) |
+----+----+    +-----+-----+   +-----+------+   +----+-----+   +-----+------+
     |               |               |               |               |
     |               |               |               |               |
     |               |               |               |               |
     |          +----v----+          |               |               |
     |          | disk.bin|          |               |               |
     |          +---------+          |               |               |
     |                                                       
     | (exec.Command)                                        
 +---v----------------+                                     
 | Rust AI binary     |                                     
 | Ai_Agent/target/...|                                     
 +--------------------+                                     

Optional Web Path:
web/index.html + web/app.js -> HTTP JSON APIs (cmd/server/main.go) -> modules
```

### Design philosophy
- **Modular CLI**: Each feature lives in its own Go package under `modules/`, exporting `NewCommand()` to keep root CLI minimal and discoverable.
- **Polyglot**: Rust chosen for AI agent to leverage async ecosystem and LLM tooling; Go orchestrates for simplicity, deployment ease, and consistent flags.
- **Pedagogical clarity**: Code favors explicit structs and prints (e.g., waits-for graph display, filesystem metadata) over abstraction to aid learning.
- **Composable APIs**: Modules can be reused via CLI, HTTP server, or directly imported packages (e.g., `portscanner.RunScannerWithOptions`).

### Directory structure (purpose)
- `cmd/oslab/` — root Cobra CLI wiring modules and version.
- `cmd/server/` — HTTP API server bridging modules to frontend; includes sample `disk.bin`.
- `modules/ai_agent/` — Go wrapper and CLI for Rust agent.
- `modules/filesystem/` — CLI + VFS implementation persisted to `disk.bin`.
- `modules/procmon/` — CLI entry + `/proc` monitor logic (`monitor.go`).
- `modules/deadlock/` — CLI + waits-for graph simulator/detector.
- `modules/portscanner/` — CLI + concurrent scanner core.
- `internal/common/` — shared logger, config, filesystem helpers.
- `examples/` — JSON scenarios for deadlock exercises (`deadlock_scenario.json`, `deadlock_safe.json`, `deadlock_complex.json`).
- `web/` — SPA dashboard consuming HTTP APIs.
- `Ai_Agent/` — Rust crate/binary `agent`.
- `start-servers.sh` — helper to run backend + frontend servers.

### Module communication with main CLI
- `cmd/oslab/main.go` registers each module via `rootCmd.AddCommand(<module>.NewCommand())`.
- Modules are self-contained Cobra commands; cross-module calls happen only through CLI or HTTP server, not direct function coupling.
- AI module uses `exec.Command` to invoke Rust binary; other modules are pure Go.

### Data flow
- CLI: user command → Cobra → module RunE → module-specific logic (filesystem disk I/O, `/proc`, network).
- AI: Go wrapper builds binary path → `exec.Command` → Rust CLI parses subcommand (`run`/`scrape`) → stdout piped back to Go CLI/HTTP server.
- Filesystem: commands mount/init FS → read/write `disk.bin` → update superblock, inode table, bitmap.
- Port scanner: options → worker goroutines → TCP dial → results aggregated → optionally JSON.
- Process monitor: `/proc` reads → calculations → terminal table or HTTP JSON for frontend.
- Deadlock: JSON load → waits-for graph → DFS → result printed/returned.
- Web UI: browser JS → HTTP server handlers → modules → JSON responses → dynamic DOM updates.

---

## 3. Module Documentation

### 3.1 AI Agent Module (Rust)
**Purpose & functionality**  
Wraps a Rust binary (`Ai_Agent/target/{debug,release}/agent`) that can:
- Run a free-form query through an LLM and optional tools.
- Scrape a URL via a native web scraper tool (HTML parsing, text extraction, link capture).
- Interactive REPL mode (Rust binary only).

**Invocation model (Go → Rust)**  
`modules/ai_agent/agent.go` builds the binary path (default `./Ai_Agent/target/debug/agent`, fallback to release) and executes it via `exec.Command`.  
Commands executed:
- Scrape: `<binary> scrape <url>`
- Query: `<binary> run <query>`
Stdout/stderr are captured and returned to the caller; stderr is surfaced in errors for debugging.

**Inputs/outputs**
- Input via flags or positional arg (Go): `--url`, `--query`, or first arg.
- Output: raw stdout text from Rust agent (LLM response or scraped JSON summary).
- Errors: wrapped with stderr content when available.

**CLI (Go)**
```bash
oslab ai [flags] [query]
  --path   string  Path to Rust agent binary (default: ./Ai_Agent/target/debug/agent)
  --url    string  URL to scrape (calls `agent scrape <url>`)
  --query  string  Query to run (calls `agent run <query>`)
```

**Examples**
```bash
# Scrape a URL
oslab ai --url https://example.com

# Run a query
oslab ai --query "summarize Rust async vs Go goroutines"

# Positional query (no flags)
oslab ai "scrape https://example.com and summarize the headings"

# Custom binary path (release)
oslab ai --path ./Ai_Agent/target/release/agent --query "list tools"
```

**Rust-side behavior**
- CLI (`src/main.rs`) provides `run`, `scrape`, `interactive` subcommands via `clap`.
- LLM selection via env vars (priority): `GEMINI_API_KEY`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`.
- Tooling: registers `WebScraperTool` (HTML fetch, title/text/link extraction; returns word/link counts).
- Responses colored/logged in Rust; Go caller receives plaintext stdout.

### 3.2 Filesystem Module
**Purpose**  
Educational block-based virtual filesystem persisted to `disk.bin` with superblock, inode table, bitmap, and root directory entries.

**Core concepts (from `fs.go`)**
- **Superblock (`Superblock`)**: magic `0xDEADBEEF`, version, block size (4KB), totals/free counts, timestamps.
- **Inodes (`Inode`)**: mode, UID/GID, size, block count, timestamps, 12 direct blocks + 1 indirect placeholder, reserved padding to 128B.
- **DirectoryEntry**: inode + name length + filename (255B fixed).
- **Bitmap**: byte-array free block map; reserves superblock + inode blocks + bitmap blocks.
- **Limits**: `MaxBlocks=1024`, `MaxFiles=64`, `BlockSize=4096`, filenames ≤255 chars, 12 direct blocks/file (no indirect data implemented yet).

**Disk layout**
- Block 0: superblock.
- Blocks 1..: inode table (size computed by `MaxFiles*InodeSize`).
- Next blocks: bitmap.
- Remaining blocks: data (file content, directory blocks).

**Supported operations (Go CLI)**
- `init` — create new `disk.bin`, write superblock, inode table, bitmap, zero data blocks.
- `ls` — list root directory entries.
- `write <file> "<text>"` — create/overwrite file, allocate blocks, update inode + dir entry, persist bitmap & superblock.
- `read <file>` — read file content via direct blocks.
- `delete <file>` — free blocks, free inode, clear directory entry, persist bitmap & superblock.

**CLI**
```bash
oslab fs init
oslab fs ls
oslab fs write notes.txt "hello fs"
oslab fs read notes.txt
oslab fs delete notes.txt
```

**Workflow example**
```bash
oslab fs init
oslab fs write story.txt "Once upon a block..."
oslab fs ls
oslab fs read story.txt
oslab fs delete story.txt
```

**Notes**
- Mount happens implicitly for operations (Mount reads superblock/inodes/bitmap; Unmount writes back and syncs).
- Only root directory supported; no nested dirs.
- Indirect block field reserved but not used.
- Overwrites free previous blocks before allocation.

### 3.3 Process Monitor Module
**Purpose**  
Live `/proc`-based process and system monitor for Linux; shows top processes with CPU/memory plus load averages.

**Data collection (`monitor.go`)**
- System: `/proc/loadavg` (1/5/15m), `/proc/meminfo` (MemTotal, MemFree/MemAvailable) → total/free/used bytes.
- Per-process: `/proc/[pid]/comm` (name), `/proc/[pid]/stat` (state, utime/stime for CPU deltas), `/proc/[pid]/status` (VmRSS in KB).
- CPU percentage: computed delta vs previous sample (per-process, may exceed 100% on multicore).
- Memory percent: VmRSS / total.

**Structures**
- `ProcessInfo{PID, Name, CPUPercent, MemPercent, MemKB, Status}`
- `SystemInfo{LoadAvg1, LoadAvg5, LoadAvg15, TotalMem, FreeMem, UsedMem}`

**CLI**
```bash
oslab procmon [--interval 1s]
oslab procmon list          # placeholder
oslab procmon monitor --pid <pid> [--watch] [--interval]
oslab procmon tree [pid]    # placeholder
```
`procmon` root runs live monitor (default 1s refresh) until Ctrl+C.

**Terminal output**
- Clears screen, prints system summary (load, memory MB + percent), then table columns: PID, NAME, CPU%, MEM%, MEM(KB), STATUS. Shows top ~20.

**HTTP API integration**
- `cmd/server` handler `/monitor` returns JSON: load_avg, mem_used%, total_processes, and list of processes (pid, name, cpu_percent, mem_percent, status) for the web dashboard.

**Limitations**
- Linux-only (`/proc` dependency).
- Subcommands `list`, `monitor`, `tree` are placeholders for future expansion.

### 3.4 Deadlock Simulator Module
**Purpose**  
Educational deadlock detection using waits-for graph cycle detection.

**Algorithm**
- Build waits-for graph (`WaitsForGraph.Nodes: map[process][]process`) by mapping resources held → holders, then for each process, add edges from waiting resources to holder processes.
- Detect cycles via DFS with color marking (white/gray/black). First back-edge yields cycle path.

**Data model (`simulator.go`)**
- `Process{ID, Holds[], WaitsFor[]}`
- `Resource{ID}`
- `Scenario{Processes[], Resources[]}`
- `DeadlockResult{HasDeadlock bool, Cycle []string, Message string}`

**Input formats**
- JSON examples in `examples/`:
  - `deadlock_scenario.json`: simple 2-process cycle (P1 holds R1 waits R2; P2 holds R2 waits R1).
  - `deadlock_safe.json`: no deadlock (P2 waits for nothing).
  - `deadlock_complex.json`: 3-process cycle.
- CLI `simulate` loads arbitrary JSON file with same schema.

**CLI**
```bash
oslab deadlock detect [--verbose]          # uses built-in scenario (P1↔P2)
oslab deadlock simulate examples/deadlock_complex.json [--verbose]
```

**Output**
- Pretty sections (SCENARIO, WAITS-FOR GRAPH, DETECTION RESULT).
- If deadlock: prints cycle path (e.g., `P1 -> P2 -> P1`) and explanation; if safe, states no deadlock.
- Verbose `detect` also shows safe scenario example.

**HTTP**
- `/deadlock` returns JSON with processes, resources, has_deadlock, cycle for frontend.

### 3.5 Port Scanner Module
**Purpose**  
Concurrent TCP port scanner with optional banner grabbing.

**Techniques**
- Fan-out/fan-in with buffered channels for port distribution (`portsCh`) and result collection.
- Semaphore channel to bound concurrent dials (`opts.Workers`).
- TCP connect with timeout per port (`net.DialTimeout`); banner grab via short read with deadline.
- Results sorted, filtered to open ports only.

**Concurrency model**
- `numWorkers = opts.Workers` goroutines running `scanWorker`.
- Each worker pulls ports, acquires semaphore slot, dials, emits `Result{Port, Status, Banner}`.
- Context used for cancellation (not exposed via CLI yet).

**CLI**
```bash
oslab scan --target <host> [--start 1] [--end 1024] \
           [--workers 500] [--timeout 300] [--json]
```
Flags:  
`--target` required; `--start/--end` clamped to [1,65535]; `--workers` default 500; `--timeout` ms default 300; `--json` for machine-readable output.

**Output**
- JSON (pretty) when `--json`.
- Human: resolves host via DNS for display; lists open ports with optional truncated banners; prints “No open ports” if empty.

**Example**
```bash
oslab scan --target scanme.nmap.org --start 20 --end 80 --workers 800 --timeout 500
oslab scan --target 192.168.1.1 --start 1 --end 1024 --json
```

---

## 4. CLI Usage Guide

### Installation / build
```bash
go build -o oslab ./cmd/oslab        # build CLI
go build -o server ./cmd/server      # optional HTTP server
# Rust agent (required for ai): 
cd Ai_Agent && cargo build           # debug (default path)
```

### Global command shape
```
oslab <command> [subcommand] [flags]
```

### Commands and flags (from code)
- `ai`  
  - Flags: `--path`, `--url`, `--query`. Positional query supported.
- `fs`  
  - Subcommands: `init`, `ls`, `write <file> "<text>"`, `read <file>`, `delete <file>`.
- `procmon`  
  - Flag: `--interval` (duration, default 1s).  
  - Subcommands: `list` (placeholder), `monitor --pid <pid> [--watch] [--interval]`, `tree [pid]` (placeholder).
- `deadlock`  
  - Subcommands: `detect [--verbose]`, `simulate <scenario.json> [--verbose]`.
- `scan`  
  - Flags: `--target` (required), `--start`, `--end`, `--workers`, `--timeout`, `--json`.

### Help system
```bash
oslab --help
oslab <command> --help
```

### Common workflows
- AI scrape: `oslab ai --url https://example.com`
- Filesystem lifecycle: `oslab fs init && oslab fs write note "hi" && oslab fs read note && oslab fs delete note`
- Monitor processes: `oslab procmon --interval 2s`
- Deadlock demo: `oslab deadlock detect --verbose`
- Port scan: `oslab scan --target scanme.nmap.org --start 1 --end 1024`

---

## 5. Web Interface

**Purpose**  
Single-page dashboard (`web/index.html`, `web/app.js`) consuming backend APIs for AI, port scanning, filesystem, proc monitor, deadlock simulation.

**Run**
```bash
go build -o server ./cmd/server && ./server      # backend (default :8080)
cd web && python3 -m http.server 8000            # frontend (default :8000)
# then open http://localhost:8000
```

**Backend endpoints (`cmd/server/main.go`)**
- `GET /ai-agent?url=...`
- `POST /portscan` `{target,start,end}`
- `POST /fs/create` `{path,content}`
- `POST /fs/write` `{path,content}`
- `GET /fs/read?path=...`
- `GET /monitor`
- `GET /deadlock`
- `GET /health`, `GET /status`

**UI panels**
- AI Agent: run scrape; shows output/error.
- Port Scanner: target + range form; table of open ports/banners.
- Filesystem: create/write/read via API (auto-mounts or init if missing).
- Process Monitor: auto-refresh every 3s, shows load, memory, top 10 processes.
- Deadlock: triggers example simulation, shows processes/resources and result.

**Integration**
- CORS enabled in server middleware.
- `API_BASE` in `web/app.js` defaults to `http://localhost:8080`; edit for other ports.

---

## 6. Setup & Installation

### Prerequisites
- Linux (for `/proc` and easier testing of network + filesystem).
- Go 1.21.
- Rust toolchain (for AI agent).
- Network access for port scanning targets; permissions for creating `disk.bin` in project root.
- Env vars for AI agent (optional): `OPENAI_API_KEY` or `GEMINI_API_KEY` or `ANTHROPIC_API_KEY`.

### Build from source
```bash
cd /home/rafi/SySToolkiT
go build -o oslab ./cmd/oslab
go build -o server ./cmd/server          # if using web API
cd Ai_Agent && cargo build               # build Rust agent (debug)
```

### Quick start (from `QUICKSTART.md`)
```bash
go build -o server ./cmd/server
./server                                  # backend on :8080
cd web && python3 -m http.server 8000     # frontend on :8000
# open http://localhost:8000
```
Or run both via helper:
```bash
./start-servers.sh
```

---

## 7. Configuration

### Config file/env (Go)
- `internal/common/config.go` supports env overrides:
  - `SYSTOOLKIT_VERBOSE` (`true` to enable verbose flag placeholder)
  - `SYSTOOLKIT_LOG_LEVEL`
  - `SYSTOOLKIT_OUTPUT_PATH`
- Currently returns defaults; extendable for file-based config.

### Logging
- `common.InitLogger()` creates stderr logger `[SySToolkiT] <timestamp> <file:line>`.
- Used by CLI, server, modules.

### AI Agent
- Env keys (Rust): `GEMINI_API_KEY` (preferred), `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`.
- Binary path override (Go): `--path` flag or env `AI_AGENT_PATH` for HTTP server.

### Server
- `PORT` env sets HTTP server port (default `8080`).

### Filesystem
- Uses `disk.bin` in working directory; ensure write permissions.

---

## 8. Development Guide

### Internal utilities
- `internal/common/logger.go` — centralized logger.
- `internal/common/config.go` — env-backed defaults.
- `internal/common/helpers.go` — path helpers (`EnsureDir`, `FileExists`, `AbsPath`).

### Adding a new module
1. Create `modules/<name>/` with a `NewCommand() *cobra.Command`.
2. Implement business logic in same package.
3. Register in `cmd/oslab/main.go` `registerCommands()`.
4. Provide CLI help/flags; follow existing patterns.

### Code organization principles
- Keep CLI glue minimal; put logic in separate files (e.g., `fs.go`, `monitor.go`).
- Favor explicit printouts for teaching (see deadlock output, process monitor).
- Use shared logger for consistency.

### Testing strategy (current state)
- No automated tests present; rely on manual CLI runs and JSON examples.
- Suggested: add Go unit tests per module (graph detection, FS allocation, scanner bounds).

### Building individual pieces
- CLI: `go build -o oslab ./cmd/oslab`
- Server: `go build -o server ./cmd/server`
- Rust agent: `cargo build` or `cargo build --release` in `Ai_Agent/`
- Port scanner core: reusable via `portscanner.RunScannerWithOptions`.

### Extending cross-language integration
- To integrate another binary: follow `ai_agent.AgentWrapper` pattern (path resolution, exec, stdout/stderr capture).
- Ensure binary is discoverable relative to working dir or via env.

---

## 9. Implementation Details

### Filesystem internals (selected behaviors)
- **Init**: forbids overwriting existing `disk.bin` (message suggests future `format`).
- **Mount**: validates magic number; reads superblock, inode table, bitmap.
- **Allocation**: bitmap scanned sequentially; first free bit wins; semaphore not used (single-threaded).
- **Directory ops**: root inode marked directory; entries fixed-size; `addDirectoryEntry` allocates new block if needed; no compaction beyond clearing entries.
- **Write**: frees old direct blocks on overwrite; only 12 direct blocks used (no indirect reads/writes). Updates inode timestamps, size, blocks, mode `0644`.
- **Read**: iterates direct blocks up to `inode.Blocks`; respects `inode.Size`.
- **Delete**: frees direct blocks, inode, clears dir entry, updates counts.
- **Persistence**: on Unmount or write/delete, writes single inode(s), bitmap, superblock, syncs file.

### Deadlock detection
- Waits-for graph edges only when a waited resource is currently held by a different process.
- DFS cycle detection returns first found cycle; formatted as `P1 -> P2 -> P1`.
- Validation ensures processes/resources unique and referenced resources exist.

### Process monitoring details
- CPU percentage uses delta of utime+stime vs previous sample; sample time stored per PID.
- Memory percent uses total from `/proc/meminfo` and VmRSS per process.
- Sorting by CPU descending; display capped to 20 entries.
- Screen cleared each refresh for dashboard effect.

### Go-Rust integration
- `exec.Command(binary, "scrape", url)` / `"run", query`.
- Stdout/stderr captured via buffers; stderr appended to Go error if present.
- Binary path resolution tries debug path, then release; errors instruct `cd Ai_Agent && cargo build`.
- HTTP server `getAgentPath()` honors `AI_AGENT_PATH` or default relative path.

### Port scanner mechanics
- Ports fed via goroutine; results collected asynchronously; sorted before filtering open.
- Timeout configurable; banner read deadline 200ms.
- Workers bounded via semaphore channel to avoid FD exhaustion.

---

## 10. Examples & Tutorials

### Example 1: Create and use virtual filesystem
```bash
cd /home/rafi/SySToolkiT
oslab fs init
oslab fs write hello.txt "Hello blocks!"
oslab fs ls
# (should list hello.txt)
oslab fs read hello.txt
# Modify
oslab fs write hello.txt "Updated content"
oslab fs read hello.txt
oslab fs delete hello.txt
oslab fs ls
```
Expected: initialization summary, listing shows file, reads print content, delete confirms removal.

### Example 2: Detect deadlock from JSON
```bash
oslab deadlock simulate examples/deadlock_complex.json
```
Expected: scenario display with P1/P2/P3 and resources R1-3; waits-for graph lists dependencies; detection reports DEADLOCK with cycle `P1 -> P2 -> P3 -> P1`.

### Example 3: Monitor system processes
```bash
oslab procmon --interval 2s
```
Expected: terminal refresh every 2s with load averages, memory usage, top processes (PID/NAME/CPU/MEM/STATUS). Ctrl+C to exit.

### Example 4: Scan network ports
```bash
oslab scan --target scanme.nmap.org --start 1 --end 1024 --workers 800 --timeout 500
```
Expected: list of open ports with optional banners; if none, message stating no open ports found.

### Example 5: Use AI agent
```bash
cd /home/rafi/SySToolkiT
cd Ai_Agent && cargo build      # first time
cd ..
oslab ai --url https://example.com
oslab ai --query "compare Go channels vs Rust async"
```
Ensure relevant API key env is set; output printed to stdout.

---

## 11. Deployment

### On Linux server (e.g., EC2)
```bash
sudo apt-get install -y golang cargo python3
git clone <repo> /opt/systoolkit
cd /opt/systoolkit
go build -o oslab ./cmd/oslab
go build -o server ./cmd/server
cd Ai_Agent && cargo build --release
```

Run backend as service (example systemd sketch):
```
[Service]
ExecStart=/opt/systoolkit/server
WorkingDirectory=/opt/systoolkit
Environment=PORT=8080
Restart=on-failure
```

Frontend: serve `web/` via nginx or `python3 -m http.server 8000` (dev).

### Security / firewall
- Allow inbound TCP for chosen HTTP ports only.
- Port scanning respects outbound permissions; ensure compliance with policies before scanning external hosts.
- `disk.bin` contains user data; set directory permissions accordingly.

### Running as service
- Use systemd/supervisor for `server`; frontend can be static-hosted.
- Set `AI_AGENT_PATH` if Rust binary is elsewhere.

---

## 12. Troubleshooting

- **CLI build errors**: run `go mod tidy`; ensure Go 1.21+.  
- **Rust agent not found**: build it (`cd Ai_Agent && cargo build`); or pass `--path`; check exec permission.  
- **Filesystem errors ("failed to mount ... Run 'oslab fs init'")**: initialize first; ensure `disk.bin` writable; delete old `disk.bin` manually if corrupt (no format command yet).  
- **Process monitor empty**: only works on Linux `/proc`; ensure sufficient permissions.  
- **Port scan very slow**: increase `--workers`, decrease `--timeout`; ensure DNS resolves.  
- **Web UI CORS / connection**: backend must run with CORS (default); adjust `API_BASE` in `web/app.js` if port changed.  
- **Server port busy**: `PORT=3000 ./server` then update frontend `API_BASE`.  
- **Deadlock simulate parse error**: verify JSON schema matches examples (processes/resources arrays with ids, holds, waits_for).  
- **High CPU in procmon**: refresh interval too low; increase `--interval` to reduce load.

---

## 13. Performance & Limitations

- Filesystem: single-threaded; no journaling; only root directory; 12 direct blocks; no permissions enforcement beyond mode field; fixed 1024 blocks/64 inodes.
- Port scanner: TCP connect only (no SYN scan); banner grab best-effort; DNS resolution once per run.
- Process monitor: per-PID sampling each interval; CPU percent is per-core and can exceed 100%; Linux-only.
- AI agent: requires external LLM API; network-bound; Go wrapper synchronous (waits for process).
- Web server: no auth; intended for local/demo use.

---

## 14. Future Enhancements

- Filesystem: add format command, subdirectories, indirect blocks, permission checks, concurrency safety, tests.
- Procmon: implement `list`, `monitor --watch` with metrics history, process tree, JSON export; CPU total normalization.
- Deadlock: richer visualization, resolution suggestions, random scenario generator.
- Port scanner: UDP/SYN scans, rate limiting, CIDR sweeps, output to file.
- AI agent: streaming responses, additional tools, configurable model/temperature via flags/env; Go-side concurrency for multiple queries.
- Web UI: auth, persistence, charts, multi-target scans.

---

## 15. Contributing

- Follow Go formatting (`gofmt`) and idioms; keep modules isolated with `NewCommand`.
- Rust: standard `cargo fmt`/`clippy`.
- Add tests where feasible (graph detection, FS allocation).
- Submit PRs with clear descriptions and sample outputs.

---

## 16. References & Resources

- Go Cobra CLI: `github.com/spf13/cobra`
- Rust crates: `tokio`, `reqwest`, `serde`, `clap`, `scraper`, `colored`, `dotenv`, `async-trait`
- Algorithms: waits-for graph deadlock detection (cycle in resource-allocation graph), block-based filesystem design, concurrent worker pool scanning.

---

Happy hacking with SYSTOOLKIT!

