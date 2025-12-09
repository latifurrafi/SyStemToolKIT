package portscanner

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/rafi/SySToolkiT/internal/common"
)

// ScanOptions contains configuration for port scanning
type ScanOptions struct {
	Workers    int           // Number of concurrent workers
	Timeout    time.Duration // Connection timeout per port
	BannerGrab bool          // Whether to attempt banner grabbing
}

// DefaultScanOptions returns sensible default scan options
func DefaultScanOptions() ScanOptions {
	return ScanOptions{
		Workers:    500,
		Timeout:    300 * time.Millisecond,
		BannerGrab: true,
	}
}

// RunScanner performs a concurrent port scan on the target host
// Returns a sorted slice of results (open ports only)
func RunScanner(target string, startPort, endPort int) ([]Result, error) {
	return RunScannerWithOptions(target, startPort, endPort, DefaultScanOptions())
}

// RunScannerWithOptions performs a concurrent port scan with custom options
func RunScannerWithOptions(target string, startPort, endPort int, opts ScanOptions) ([]Result, error) {
	// Validate inputs
	if startPort < 1 || startPort > 65535 {
		return nil, fmt.Errorf("start port must be between 1 and 65535")
	}
	if endPort < 1 || endPort > 65535 {
		return nil, fmt.Errorf("end port must be between 1 and 65535")
	}
	if endPort < startPort {
		return nil, fmt.Errorf("end port must be >= start port")
	}

	// Resolve target to IP address
	ips, err := net.LookupHost(target)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("failed to resolve host '%s': %w", target, err)
	}
	ip := ips[0]

	common.Logger.Printf("Scanning %s (%s) ports %d-%d\n", target, ip, startPort, endPort)

	// Setup channels and context
	portsCh := make(chan int, 1000)
	resultsCh := make(chan Result, 1000)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Semaphore to limit concurrent connections (prevents resource exhaustion)
	sem := make(chan struct{}, opts.Workers)
	if opts.Workers < 1 {
		opts.Workers = 100
	}

	// Spawn worker goroutines
	numWorkers := opts.Workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go scanWorker(ctx, ip, portsCh, resultsCh, &wg, opts.Timeout, sem, opts.BannerGrab)
	}

	// Feed ports into channel
	go func() {
		for p := startPort; p <= endPort; p++ {
			portsCh <- p
		}
		close(portsCh)
	}()

	// Collect results
	var resList []Result
	var collectWg sync.WaitGroup
	collectWg.Add(1)
	go func() {
		defer collectWg.Done()
		for r := range resultsCh {
			resList = append(resList, r)
		}
	}()

	// Wait for all workers to complete
	wg.Wait()
	close(resultsCh)
	collectWg.Wait()

	// Sort results by port number
	sort.Slice(resList, func(i, j int) bool {
		return resList[i].Port < resList[j].Port
	})

	// Filter to only open ports
	var openPorts []Result
	for _, r := range resList {
		if r.Status == "open" {
			openPorts = append(openPorts, r)
		}
	}

	common.Logger.Printf("Scan complete: %d open ports found\n", len(openPorts))
	return openPorts, nil
}

// scanWorker is a goroutine that scans ports from the channel
func scanWorker(
	ctx context.Context,
	ip string,
	ports <-chan int,
	results chan<- Result,
	wg *sync.WaitGroup,
	timeout time.Duration,
	sem chan struct{},
	bannerGrab bool,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case port, ok := <-ports:
			if !ok {
				return
			}

			// Acquire semaphore slot (limit concurrent connections)
			sem <- struct{}{}
			func(p int) {
				defer func() { <-sem }()

				// Attempt TCP connection
				address := net.JoinHostPort(ip, strconv.Itoa(p))
				conn, err := net.DialTimeout("tcp", address, timeout)
				if err != nil {
					results <- Result{Port: p, Status: "closed"}
					return
				}
				defer conn.Close()

				// Port is open - attempt banner grab if enabled
				banner := ""
				if bannerGrab {
					_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
					buf := make([]byte, 256)
					n, _ := conn.Read(buf)
					if n > 0 {
						banner = string(buf[:n])
					}
				}

				results <- Result{
					Port:   p,
					Status: "open",
					Banner: banner,
				}
			}(port)
		}
	}
}