package procmon

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rafi/SySToolkiT/internal/common"
)

// ProcessInfo represents information about a process
type ProcessInfo struct {
	PID        int
	Name       string
	CPUPercent float64
	MemPercent float64
	MemKB      uint64
	Status     string
}

// SystemInfo represents system-wide information
type SystemInfo struct {
	LoadAvg1  float64
	LoadAvg5  float64
	LoadAvg15 float64
	TotalMem  uint64
	FreeMem   uint64
	UsedMem   uint64
}

var (
	prevCPUStats map[int]CPUStats
)

// CPUStats tracks CPU time for a process
type CPUStats struct {
	UTime  uint64
	STime  uint64
	Total  uint64
	Sample time.Time
}

// GetSystemInfo reads system information from /proc
func GetSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{}

	// Read load average from /proc/loadavg
	loadavgData, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil, fmt.Errorf("failed to read loadavg: %w", err)
	}

	fields := strings.Fields(string(loadavgData))
	if len(fields) >= 3 {
		info.LoadAvg1, _ = strconv.ParseFloat(fields[0], 64)
		info.LoadAvg5, _ = strconv.ParseFloat(fields[1], 64)
		info.LoadAvg15, _ = strconv.ParseFloat(fields[2], 64)
	}

	// Read memory info from /proc/meminfo
	meminfoData, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, fmt.Errorf("failed to read meminfo: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(meminfoData)))
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		switch key {
		case "MemTotal":
			info.TotalMem = value * 1024 // Convert KB to bytes
		case "MemFree", "MemAvailable":
			if key == "MemFree" || (key == "MemAvailable" && info.FreeMem == 0) {
				info.FreeMem = value * 1024
			}
		}
	}

	info.UsedMem = info.TotalMem - info.FreeMem

	return info, nil
}

// GetProcessInfo reads process information from /proc/[pid]/
func GetProcessInfo(pid int) (*ProcessInfo, error) {
	procPath := fmt.Sprintf("/proc/%d", pid)

	// Read process name from /proc/[pid]/comm
	commData, err := os.ReadFile(filepath.Join(procPath, "comm"))
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(string(commData))

	// Read process status from /proc/[pid]/stat
	statData, err := os.ReadFile(filepath.Join(procPath, "stat"))
	if err != nil {
		return nil, err
	}

	statFields := strings.Fields(string(statData))
	if len(statFields) < 3 {
		return nil, fmt.Errorf("invalid stat format")
	}

	status := statFields[2] // Process state

	// Read CPU times (fields 14 and 15 are utime and stime)
	if len(statFields) < 15 {
		return nil, fmt.Errorf("invalid stat format")
	}

	utime, _ := strconv.ParseUint(statFields[13], 10, 64)
	stime, _ := strconv.ParseUint(statFields[14], 10, 64)
	totalTime := utime + stime

	// Read memory info from /proc/[pid]/status
	memKB := uint64(0)
	statusData, err := os.ReadFile(filepath.Join(procPath, "status"))
	if err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(statusData)))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "VmRSS:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					memKB, _ = strconv.ParseUint(fields[1], 10, 64)
				}
				break
			}
		}
	}

		// Calculate CPU percentage
		cpuPercent := 0.0
		if prevStats, exists := prevCPUStats[pid]; exists {
			timeDiff := time.Since(prevStats.Sample).Seconds()
			if timeDiff > 0 {
				cpuDiff := float64(totalTime - prevStats.Total)
				// CPU percentage = (CPU time diff / time diff) * 100
				// Note: This gives percentage per CPU core, so can exceed 100% on multi-core systems
				cpuPercent = (cpuDiff / timeDiff) * 100.0
				// Cap at reasonable value for display
				if cpuPercent > 1000.0 {
					cpuPercent = 1000.0
				}
			}
		}

	// Update previous stats
	if prevCPUStats == nil {
		prevCPUStats = make(map[int]CPUStats)
	}
	prevCPUStats[pid] = CPUStats{
		UTime:  utime,
		STime:  stime,
		Total:  totalTime,
		Sample: time.Now(),
	}

	info := &ProcessInfo{
		PID:        pid,
		Name:       name,
		CPUPercent: cpuPercent,
		MemKB:      memKB,
		Status:     status,
	}

	return info, nil
}

// GetAllProcesses scans /proc and returns all running processes
func GetAllProcesses() ([]*ProcessInfo, error) {
	var processes []*ProcessInfo

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue // Not a PID directory
		}

		procInfo, err := GetProcessInfo(pid)
		if err != nil {
			continue // Process may have exited
		}

		processes = append(processes, procInfo)
	}

	return processes, nil
}

// CalculateMemoryPercentages calculates memory percentages for all processes
func CalculateMemoryPercentages(processes []*ProcessInfo, totalMem uint64) {
	if totalMem == 0 {
		return
	}

	for _, proc := range processes {
		memBytes := proc.MemKB * 1024
		proc.MemPercent = (float64(memBytes) / float64(totalMem)) * 100.0
	}
}

// SortProcessesByCPU sorts processes by CPU usage (descending)
func SortProcessesByCPU(processes []*ProcessInfo) {
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].CPUPercent > processes[j].CPUPercent
	})
}

// SortProcessesByMemory sorts processes by memory usage (descending)
func SortProcessesByMemory(processes []*ProcessInfo) {
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].MemPercent > processes[j].MemPercent
	})
}

// DisplayProcesses displays processes in a formatted table
func DisplayProcesses(processes []*ProcessInfo, sysInfo *SystemInfo) {
	// Clear screen and move cursor to top
	fmt.Print("\033[2J\033[H")

	// System summary
	fmt.Println("═══════════════════════════════════════════════════════════════════════════════")
	fmt.Println("                          SYSTEM MONITOR")
	fmt.Println("═══════════════════════════════════════════════════════════════════════════════")
	fmt.Printf("Load Average:  %.2f (1min)  %.2f (5min)  %.2f (15min)\n",
		sysInfo.LoadAvg1, sysInfo.LoadAvg5, sysInfo.LoadAvg15)
	
	memUsedMB := float64(sysInfo.UsedMem) / 1024 / 1024
	memTotalMB := float64(sysInfo.TotalMem) / 1024 / 1024
	memPercent := (float64(sysInfo.UsedMem) / float64(sysInfo.TotalMem)) * 100.0
	fmt.Printf("Memory:       %.0f MB / %.0f MB (%.1f%% used)\n",
		memUsedMB, memTotalMB, memPercent)
	fmt.Println("═══════════════════════════════════════════════════════════════════════════════")
	fmt.Println()

	// Process table header
	fmt.Printf("%-8s %-25s %8s %10s %8s %6s\n", "PID", "NAME", "CPU%", "MEM%", "MEM(KB)", "STATUS")
	fmt.Println(strings.Repeat("-", 80))

	// Display top processes (limit to 20 for readability)
	limit := 20
	if len(processes) < limit {
		limit = len(processes)
	}

	for i := 0; i < limit; i++ {
		proc := processes[i]
		name := proc.Name
		if len(name) > 24 {
			name = name[:21] + "..."
		}

		fmt.Printf("%-8d %-25s %7.1f%% %9.1f%% %8d %6s\n",
			proc.PID,
			name,
			proc.CPUPercent,
			proc.MemPercent,
			proc.MemKB,
			proc.Status,
		)
	}

	if len(processes) > limit {
		fmt.Printf("\n... and %d more processes\n", len(processes)-limit)
	}

	fmt.Printf("\nUpdated: %s (Press Ctrl+C to exit)\n", time.Now().Format("15:04:05"))
}

// RunMonitor starts the process monitor with live updates
func RunMonitor(interval time.Duration) error {
	common.Logger.Println("Starting process monitor")

	// Initialize previous CPU stats
	prevCPUStats = make(map[int]CPUStats)

	// First sample to initialize CPU stats
	processes, err := GetAllProcesses()
	if err != nil {
		return fmt.Errorf("failed to get processes: %w", err)
	}

	sysInfo, err := GetSystemInfo()
	if err != nil {
		return fmt.Errorf("failed to get system info: %w", err)
	}

	CalculateMemoryPercentages(processes, sysInfo.TotalMem)
	SortProcessesByCPU(processes)
	DisplayProcesses(processes, sysInfo)

	// Main monitoring loop
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		processes, err := GetAllProcesses()
		if err != nil {
			common.Logger.Printf("Error getting processes: %v\n", err)
			continue
		}

		sysInfo, err := GetSystemInfo()
		if err != nil {
			common.Logger.Printf("Error getting system info: %v\n", err)
			continue
		}

		CalculateMemoryPercentages(processes, sysInfo.TotalMem)
		SortProcessesByCPU(processes)
		DisplayProcesses(processes, sysInfo)
	}

	return nil
}

