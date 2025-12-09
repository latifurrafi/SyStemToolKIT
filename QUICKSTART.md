# Quick Start Guide - Running the Web UI

## Step-by-Step Instructions

### Step 1: Build the Backend Server

```bash
cd /home/rafi/SySToolkiT
go build -o server ./cmd/server
```

You should see a `server` binary created.

### Step 2: Start the Backend Server

**Option A: Run in foreground (one terminal)**
```bash
./server
```

You should see:
```
[SySToolkiT] Starting SySToolkiT HTTP Server
[SySToolkiT] Server starting on http://localhost:8080
```

**Option B: Run in background**
```bash
./server &
```

### Step 3: Start the Frontend Server

Open a **new terminal** and run:

```bash
cd /home/rafi/SySToolkiT/web
python3 -m http.server 8000
```

You should see:
```
Serving HTTP on 0.0.0.0 port 8000 (http://0.0.0.0:8000/) ...
```

### Step 4: Open in Browser

Open your web browser and go to:
```
http://localhost:8000
```

You should see the SySToolkiT dashboard!

## Alternative: Use the Helper Script

You can also use the provided script to start both servers:

```bash
./start-servers.sh
```

This will start both servers and you can stop them with Ctrl+C.

## Verify Backend is Running

Test the backend API:

```bash
curl http://localhost:8080/health
```

Should return: `OK`

## Troubleshooting

### Port Already in Use

If port 8080 is busy:
```bash
PORT=3000 ./server
```

Then update `web/app.js`:
```javascript
const API_BASE = 'http://localhost:3000';
```

### Backend Not Responding

1. Check if server is running: `ps aux | grep server`
2. Check logs for errors
3. Verify port: `netstat -tuln | grep 8080`

### Frontend Can't Connect

1. Make sure backend is running on port 8080
2. Check browser console for errors (F12)
3. Verify CORS is enabled (already configured in backend)

## Next Steps

- Initialize filesystem: `./oslab fs init` (for filesystem operations)
- Test each module through the web UI
- Check the main README.md for CLI usage

