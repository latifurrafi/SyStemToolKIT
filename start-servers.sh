#!/bin/bash

# SySToolkiT - Start Frontend and Backend Servers
# This script starts both the backend API server and frontend web server

echo "🚀 Starting SySToolkiT Servers..."
echo ""

# Check if server binary exists
if [ ! -f "./server" ]; then
    echo "❌ Server binary not found. Building..."
    go build -o server ./cmd/server
    if [ $? -ne 0 ]; then
        echo "❌ Failed to build server"
        exit 1
    fi
    echo "✓ Server built successfully"
fi

# Start backend server in background
echo "📡 Starting backend server on http://localhost:8080"
./server &
BACKEND_PID=$!

# Wait a moment for backend to start
sleep 2

# Check if backend is running
if ! kill -0 $BACKEND_PID 2>/dev/null; then
    echo "❌ Backend server failed to start"
    exit 1
fi

echo "✓ Backend server started (PID: $BACKEND_PID)"
echo ""

# Start frontend server
echo "🌐 Starting frontend server on http://localhost:8000"
echo "   Open http://localhost:8000 in your browser"
echo ""
echo "Press Ctrl+C to stop both servers"
echo ""

cd web
python3 -m http.server 8000 &
FRONTEND_PID=$!

# Wait for user interrupt
trap "echo ''; echo '🛑 Stopping servers...'; kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; exit" INT

# Wait for both processes
wait

