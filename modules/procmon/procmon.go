package procmon

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/rafi/SySToolkiT/internal/common"
)

var (
	pid      int
	interval time.Duration
	watch    bool
)

// NewCommand creates the procmon command
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "procmon",
		Short: "Process monitor with live updates",
		Long: `Monitor all running processes with live updates.
Displays CPU usage, memory usage, and system load.
Refreshes every 1 second. Press Ctrl+C to exit.`,
		RunE: runProcmon,
	}

	cmd.Flags().DurationVar(&interval, "interval", 1*time.Second, "Refresh interval")

	// Keep subcommands for future use
	cmd.AddCommand(newListCommand())
	cmd.AddCommand(newMonitorCommand())
	cmd.AddCommand(newTreeCommand())

	return cmd
}

func runProcmon(cmd *cobra.Command, args []string) error {
	// Handle Ctrl+C gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Run monitor in a goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- RunMonitor(interval)
	}()

	// Wait for interrupt or error
	select {
	case <-sigChan:
		fmt.Println("\n\nMonitor stopped.")
		return nil
	case err := <-errChan:
		return err
	}
}

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all running processes",
		Long:  "Display a list of all currently running processes.",
		RunE:  runList,
	}
}

func newMonitorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "monitor [pid]",
		Short: "Monitor a specific process",
		Long:  "Monitor resource usage and activity of a specific process.",
		RunE:  runMonitor,
	}

	cmd.Flags().IntVar(&pid, "pid", 0, "Process ID to monitor")
	cmd.Flags().DurationVar(&interval, "interval", 1*time.Second, "Monitoring interval")
	cmd.Flags().BoolVar(&watch, "watch", false, "Continuously watch process")

	return cmd
}

func newTreeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tree [pid]",
		Short: "Show process tree",
		Long:  "Display the process tree starting from a specific PID or root.",
		RunE:  runTree,
	}
}

func runList(cmd *cobra.Command, args []string) error {
	common.Logger.Println("Listing processes")

	// TODO: Implement process listing
	fmt.Println("Process listing:")
	fmt.Println("Feature coming soon...")
	fmt.Println("\nThis will show:")
	fmt.Println("  - PID")
	fmt.Println("  - Command")
	fmt.Println("  - CPU usage")
	fmt.Println("  - Memory usage")
	fmt.Println("  - Status")

	return nil
}

func runMonitor(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		if _, err := fmt.Sscanf(args[0], "%d", &pid); err != nil {
			return fmt.Errorf("invalid PID: %s", args[0])
		}
	}

	if pid == 0 {
		return fmt.Errorf("PID is required (use --pid or provide as argument)")
	}

	common.Logger.Printf("Monitoring process: %d\n", pid)

	// Check if process exists
	if _, err := os.FindProcess(pid); err != nil {
		return fmt.Errorf("process %d not found: %w", pid, err)
	}

	fmt.Printf("Monitoring process %d (interval: %v)\n", pid, interval)
	fmt.Println("Feature coming soon...")
	fmt.Println("\nThis will show:")
	fmt.Println("  - CPU usage over time")
	fmt.Println("  - Memory usage")
	fmt.Println("  - File descriptors")
	fmt.Println("  - Network connections")

	if watch {
		common.Logger.Println("Watch mode enabled (not yet implemented)")
	}

	return nil
}

func runTree(cmd *cobra.Command, args []string) error {
	rootPID := 1 // Default to init/PID 1
	if len(args) > 0 {
		if _, err := fmt.Sscanf(args[0], "%d", &rootPID); err != nil {
			return fmt.Errorf("invalid PID: %s", args[0])
		}
	}

	common.Logger.Printf("Building process tree from PID: %d\n", rootPID)

	// TODO: Implement process tree
	fmt.Printf("Process tree starting from PID %d:\n", rootPID)
	fmt.Println("Feature coming soon...")

	return nil
}

