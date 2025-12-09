# SySToolkiT Setup Guide

## Quick Start

### 1. Build the Backend Server

```bash
# Build the HTTP server
go build -o server ./cmd/server

# Or build the CLI
go build -o oslab ./cmd/oslab
```

### 2. Start the Backend Server

```bash
# Run the HTTP server (default port 8080)
./server

# Or specify a custom port
PORT=3000 ./server
```

The server will start on `http://localhost:8080` by default.

### 3. Start the Frontend Server

In a new terminal:

```bash
# Navigate to web directory
cd web

# Start a simple HTTP server
python3 -m http.server 8000

# Or using Node.js
npx http-server -p 8000
```

The frontend will be available at `http://localhost:8000`

### 4. Open in Browser

Open `http://localhost:8000` in your web browser.

## API Endpoints

The backend server exposes the following endpoints:

- `GET /ai-agent?url=...` - Run AI agent on URL
- `POST /portscan` - Run port scan
- `POST /fs/create` - Create file in virtual filesystem
- `POST /fs/write` - Write to file
- `GET /fs/read?path=...` - Read file
- `GET /monitor` - Get process monitor data
- `GET /deadlock` - Run deadlock simulation
- `GET /health` - Health check

## Configuration

### Backend Port

Set the `PORT` environment variable:
```bash
PORT=3000 ./server
```

### Frontend API URL

Edit `web/app.js` and update the API base URL:
```javascript
const API_BASE = 'http://localhost:8080';  // Change if needed
```

## Troubleshooting

### Backend won't start

- Make sure port 8080 is not in use
- Check that all Go modules are installed: `go mod tidy`

### Frontend can't connect to backend

- Verify backend is running: `curl http://localhost:8080/health`
- Check CORS settings in backend (already configured)
- Verify API_BASE URL in `web/app.js` matches backend port

### Filesystem operations fail

- Initialize the filesystem first: `./oslab fs init`
- The virtual filesystem uses `disk.bin` file

### Process Monitor shows no data

- Make sure you're running on Linux (uses `/proc` filesystem)
- Check file permissions for `/proc` access

## Development

### Running Both Servers

Use two terminals:

**Terminal 1 (Backend):**
```bash
./server
```

**Terminal 2 (Frontend):**
```bash
cd web && python3 -m http.server 8000
```

### Testing API Endpoints

```bash
# Health check
curl http://localhost:8080/health

# AI Agent
curl "http://localhost:8080/ai-agent?url=https://example.com"

# Process Monitor
curl http://localhost:8080/monitor

# Deadlock
curl http://localhost:8080/deadlock
```

## Production Deployment

For production, consider:
- Using a reverse proxy (nginx, Caddy)
- Setting up HTTPS
- Environment-based configuration
- Process management (systemd, supervisor)

