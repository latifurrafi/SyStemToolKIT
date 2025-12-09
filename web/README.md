# SySToolkiT Web Dashboard

A modern, responsive web UI for the SySToolkiT OS Toolkit.

## Features

- **Dark Theme**: Modern dark UI with Tailwind CSS
- **Responsive Design**: Works on desktop and mobile
- **Single Page Application**: No page reloads, smooth transitions
- **Real-time Updates**: Process monitor auto-refreshes every 3 seconds
- **Error Handling**: Clear error messages for failed operations
- **Loading States**: Visual feedback during API calls

## Files

- `index.html` - Main HTML structure with all panels
- `app.js` - JavaScript for all interactions and API calls

## Setup

### Option 1: Simple HTTP Server (Python)

```bash
cd web
python3 -m http.server 8000
```

Then open: http://localhost:8000

### Option 2: Simple HTTP Server (Node.js)

```bash
cd web
npx http-server -p 8000
```

### Option 3: Go HTTP Server

```bash
cd web
go run -m http.server 8000
```

## Backend Server

The frontend requires the backend HTTP server to be running. See the main `SETUP.md` file for instructions.

### Quick Start Backend

```bash
# From project root
go build -o server ./cmd/server
./server
```

The backend runs on `http://localhost:8080` by default.

### Configuration

Update the API base URL in `app.js` if your backend runs on a different port:

```javascript
const API_BASE = 'http://localhost:8080';
```

## API Endpoints Expected

The frontend expects the following backend endpoints:

- `GET /ai-agent?url=...` - Run AI agent on URL
- `POST /portscan` - Run port scan (body: `{target, start, end}`)
- `POST /fs/create` - Create file (body: `{path, content}`)
- `POST /fs/write` - Write file (body: `{path, content}`)
- `GET /fs/read?path=...` - Read file
- `GET /monitor` - Get process monitor data
- `GET /deadlock` - Run deadlock simulation

## Usage

1. Start a local web server (see Setup above)
2. Open the URL in your browser
3. Click sidebar items to switch between modules
4. Use the interface to interact with backend services

## Browser Compatibility

- Modern browsers (Chrome, Firefox, Safari, Edge)
- Requires JavaScript enabled
- No build step required - pure HTML/CSS/JS

