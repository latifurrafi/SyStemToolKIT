package portscanner

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/rafi/SySToolkiT/internal/common"
)

// Result represents a port scan result
type Result struct {
	Port   int    `json:"port"`
	Status string `json:"status"`
	Banner string `json:"banner,omitempty"`
}

var (
	target     string
	start      int
	end        int
	workers    int
	timeout    int
	outputJSON bool
)

// NewCommand creates the portscanner command
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scan --target <IP or domain> [flags]",
		Short: "Scan ports on a target host",
		Long: `Perform a concurrent TCP port scan on the specified host.
Uses goroutines for efficient parallel scanning.

Examples:
  oslab scan --target scanme.nmap.org --start 1 --end 1024
  oslab scan --target 192.168.1.1 --start 20 --end 80 --workers 1000
  oslab scan --target example.com --start 1 --end 65535 --json`,
		RunE: runPortScan,
	}

	cmd.Flags().StringVar(&target, "target", "", "Target host (IP or domain) (required)")
	cmd.Flags().IntVar(&start, "start", 1, "Start port")
	cmd.Flags().IntVar(&end, "end", 1024, "End port")
	cmd.Flags().IntVar(&workers, "workers", 500, "Max concurrent dial attempts")
	cmd.Flags().IntVar(&timeout, "timeout", 300, "Connect timeout in milliseconds")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output results as JSON")

	cmd.MarkFlagRequired("target")

	return cmd
}

func runPortScan(cmd *cobra.Command, args []string) error {
	common.Logger.Println("Starting port scanner")

	// Validate and normalize port range
	if start < 1 {
		start = 1
	}
	if end > 65535 {
		end = 65535
	}
	if end < start {
		return fmt.Errorf("end port must be >= start port")
	}

	// Create scan options
	opts := ScanOptions{
		Workers:    workers,
		Timeout:    time.Duration(timeout) * time.Millisecond,
		BannerGrab: true,
	}

	// Run the scanner using the clean wrapper function
	results, err := RunScannerWithOptions(target, start, end, opts)
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	// Output results
	if outputJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(results)
	}

	// Resolve target for display
	ips, _ := net.LookupHost(target)
	ip := target
	if len(ips) > 0 {
		ip = ips[0]
	}

	if len(results) == 0 {
		fmt.Printf("No open ports found on %s (%s) in range %d-%d\n", target, ip, start, end)
		return nil
	}

	fmt.Printf("Open ports on %s (%s):\n", target, ip)
	for _, r := range results {
		if r.Banner != "" {
			// Truncate banner for display
			banner := r.Banner
			if len(banner) > 80 {
				banner = banner[:80] + "..."
			}
			fmt.Printf("  %d - %s (banner: %s)\n", r.Port, r.Status, banner)
		} else {
			fmt.Printf("  %d - %s\n", r.Port, r.Status)
		}
	}

	return nil
}

