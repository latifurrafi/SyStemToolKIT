package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/rafi/SySToolkiT/internal/common"
	"github.com/rafi/SySToolkiT/modules/ai_agent"
	"github.com/rafi/SySToolkiT/modules/deadlock"
	"github.com/rafi/SySToolkiT/modules/filesystem"
	"github.com/rafi/SySToolkiT/modules/portscanner"
	"github.com/rafi/SySToolkiT/modules/procmon"
)

const (
	defaultPort = "8080"
)

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// AI Agent Handler
func aiAgentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "URL parameter is required", http.StatusBadRequest)
		return
	}

	common.Logger.Printf("AI Agent request: %s", url)

	// Determine agent binary path from env or default
	agentPath := getAgentPath()

	// Create agent wrapper
	wrapper, err := ai_agent.NewAgentWrapper(agentPath)
	if err != nil {
		common.Logger.Printf("AI agent init error: %v", err)
		http.Error(w, fmt.Sprintf("Failed to initialize agent: %v", err), http.StatusInternalServerError)
		return
	}

	// Scrape URL
	output, err := wrapper.ScrapeURL(url)
	if err != nil {
		common.Logger.Printf("AI agent error: %v", err)
		http.Error(w, fmt.Sprintf("Agent error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(output))
}

// Port Scanner Handler
func portScanHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Target string `json:"target"`
		Start  int    `json:"start"`
		End    int    `json:"end"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.Target == "" {
		http.Error(w, "Target is required", http.StatusBadRequest)
		return
	}

	// Extract hostname from URL if a full URL is provided
	target := req.Target
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		parsedURL, err := url.Parse(target)
		if err == nil && parsedURL.Host != "" {
			target = parsedURL.Host
			// Remove port if present (we're scanning ports separately)
			if idx := strings.Index(target, ":"); idx != -1 {
				target = target[:idx]
			}
			common.Logger.Printf("Extracted hostname from URL: %s -> %s", req.Target, target)
		}
	}

	// Validate and normalize port range
	if req.Start < 1 {
		req.Start = 1
	}
	if req.End < req.Start {
		req.End = req.Start + 1023
	}
	if req.End > 65535 {
		req.End = 65535
	}

	common.Logger.Printf("Port scan request: %s (ports %d-%d)", target, req.Start, req.End)

	// Run scanner
	opts := portscanner.ScanOptions{
		Workers:    500,
		Timeout:    300 * time.Millisecond,
		BannerGrab: true,
	}

	results, err := portscanner.RunScannerWithOptions(target, req.Start, req.End, opts)
	if err != nil {
		http.Error(w, fmt.Sprintf("Scan error: %v", err), http.StatusInternalServerError)
		return
	}

	// Convert to API format
	apiResults := make([]map[string]interface{}, len(results))
	for i, res := range results {
		apiResults[i] = map[string]interface{}{
			"port":   res.Port,
			"status": res.Status,
			"banner": res.Banner,
		}
	}

	response := map[string]interface{}{
		"target":  target,
		"results": apiResults,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// File System Handlers
func fsCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.Path == "" {
		http.Error(w, "Path is required", http.StatusBadRequest)
		return
	}

	common.Logger.Printf("FS create request: %s", req.Path)

	fs := filesystem.NewFileSystem()
	if err := fs.Mount(); err != nil {
		// Try to initialize if mount fails
		if err := fs.Init(); err != nil {
			http.Error(w, fmt.Sprintf("Filesystem error: %v", err), http.StatusInternalServerError)
			return
		}
	}
	defer fs.Unmount()

	if err := fs.WriteFile(req.Path, req.Content); err != nil {
		http.Error(w, fmt.Sprintf("Write error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("File created: %s", req.Path)))
}

func fsWriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.Path == "" {
		http.Error(w, "Path is required", http.StatusBadRequest)
		return
	}

	common.Logger.Printf("FS write request: %s", req.Path)

	fs := filesystem.NewFileSystem()
	if err := fs.Mount(); err != nil {
		http.Error(w, fmt.Sprintf("Filesystem error: %v (Hint: Run 'oslab fs init' first)", err), http.StatusInternalServerError)
		return
	}
	defer fs.Unmount()

	if err := fs.WriteFile(req.Path, req.Content); err != nil {
		http.Error(w, fmt.Sprintf("Write error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("File written: %s", req.Path)))
}

func fsReadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "Path parameter is required", http.StatusBadRequest)
		return
	}

	common.Logger.Printf("FS read request: %s", path)

	fs := filesystem.NewFileSystem()
	if err := fs.Mount(); err != nil {
		http.Error(w, fmt.Sprintf("Filesystem error: %v (Hint: Run 'oslab fs init' first)", err), http.StatusInternalServerError)
		return
	}
	defer fs.Unmount()

	content, err := fs.ReadFile(path)
	if err != nil {
		http.Error(w, fmt.Sprintf("Read error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(content))
}

// Process Monitor Handler
func monitorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	common.Logger.Println("Process monitor request")

	// Get system info
	sysInfo, err := procmon.GetSystemInfo()
	if err != nil {
		http.Error(w, fmt.Sprintf("System info error: %v", err), http.StatusInternalServerError)
		return
	}

	// Get all processes
	processes, err := procmon.GetAllProcesses()
	if err != nil {
		http.Error(w, fmt.Sprintf("Process list error: %v", err), http.StatusInternalServerError)
		return
	}

	// Calculate memory percentages
	procmon.CalculateMemoryPercentages(processes, sysInfo.TotalMem)
	procmon.SortProcessesByCPU(processes)

	// Convert to API format
	apiProcesses := make([]map[string]interface{}, 0)
	for _, proc := range processes {
		apiProcesses = append(apiProcesses, map[string]interface{}{
			"pid":         proc.PID,
			"name":        proc.Name,
			"cpu_percent": proc.CPUPercent,
			"mem_percent": proc.MemPercent,
			"status":      proc.Status,
		})
	}

	// Calculate memory used percentage
	memUsedPercent := 0.0
	if sysInfo.TotalMem > 0 {
		memUsedPercent = (float64(sysInfo.UsedMem) / float64(sysInfo.TotalMem)) * 100.0
	}

	response := map[string]interface{}{
		"load_avg":        sysInfo.LoadAvg1,
		"mem_used":        fmt.Sprintf("%.1f%%", memUsedPercent),
		"total_processes": len(processes),
		"processes":       apiProcesses,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Deadlock Handler
func deadlockHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	common.Logger.Println("Deadlock simulation request")

	// Use example scenario
	scenario := deadlock.CreateExampleScenario()

	// Run simulation
	result, err := deadlock.SimulateDeadlock(scenario)
	if err != nil {
		http.Error(w, fmt.Sprintf("Simulation error: %v", err), http.StatusInternalServerError)
		return
	}

	// Convert to API format
	apiProcesses := make([]map[string]interface{}, len(scenario.Processes))
	for i, proc := range scenario.Processes {
		apiProcesses[i] = map[string]interface{}{
			"id":        proc.ID,
			"holds":     proc.Holds,
			"waits_for": proc.WaitsFor,
		}
	}

	apiResources := make([]map[string]interface{}, len(scenario.Resources))
	for i, res := range scenario.Resources {
		apiResources[i] = map[string]interface{}{
			"id": res.ID,
		}
	}

	response := map[string]interface{}{
		"has_deadlock": result.HasDeadlock,
		"cycle":        result.Cycle,
		"processes":    apiProcesses,
		"resources":    apiResources,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// getAgentPath returns the path to the Rust AI agent binary.
// Order of resolution:
//   1. Environment variable AI_AGENT_PATH
//   2. Default: ./Ai_Agent/target/debug/agent
func getAgentPath() string {
	if v := os.Getenv("AI_AGENT_PATH"); v != "" {
		return v
	}
	// default relative to project root
	return "Ai_Agent/target/debug/agent"
}

func main() {
	// Initialize logger
	common.InitLogger()
	common.Logger.Println("Starting SySToolkiT HTTP Server")

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Setup routes
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/ai-agent", aiAgentHandler)
	mux.HandleFunc("/portscan", portScanHandler)
	mux.HandleFunc("/fs/create", fsCreateHandler)
	mux.HandleFunc("/fs/write", fsWriteHandler)
	mux.HandleFunc("/fs/read", fsReadHandler)
	mux.HandleFunc("/monitor", monitorHandler)
	mux.HandleFunc("/deadlock", deadlockHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Status endpoint with server info
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		status := map[string]interface{}{
			"status":  "running",
			"version": "0.1.0",
			"modules": []string{
				"ai-agent",
				"port-scanner",
				"filesystem",
				"process-monitor",
				"deadlock-detector",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})

	// Apply CORS middleware
	handler := corsMiddleware(mux)

	// Start server
	addr := ":" + port
	common.Logger.Printf("Server starting on http://localhost%s", addr)
	common.Logger.Println("API Endpoints:")
	common.Logger.Println("  GET  /ai-agent?url=...")
	common.Logger.Println("  POST /portscan")
	common.Logger.Println("  POST /fs/create")
	common.Logger.Println("  POST /fs/write")
	common.Logger.Println("  GET  /fs/read?path=...")
	common.Logger.Println("  GET  /monitor")
	common.Logger.Println("  GET  /deadlock")
	common.Logger.Println("  GET  /health")

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

