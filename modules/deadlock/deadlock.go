package deadlock

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/rafi/SySToolkiT/internal/common"
)

var (
	scenarioFile string
	verbose      bool
)

// NewCommand creates the deadlock command
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deadlock [command]",
		Short: "Deadlock detection and simulation",
		Long: `Simulate and detect deadlocks in process-resource scenarios.
Builds waits-for graphs and uses DFS to detect cycles.`,
	}

	cmd.AddCommand(newSimulateCommand())
	cmd.AddCommand(newDetectCommand())

	return cmd
}

func newSimulateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "simulate <scenario.json>",
		Short: "Simulate a deadlock scenario from JSON file",
		Long: `Load a scenario from a JSON file and detect deadlocks.
The JSON file should contain processes and resources with their
hold/wait relationships.`,
		Args:  cobra.ExactArgs(1),
		RunE:  runSimulate,
	}

	cmd.Flags().BoolVar(&verbose, "verbose", false, "Verbose output")

	return cmd
}

func newDetectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "detect",
		Short: "Detect deadlock using example scenario",
		Long:  "Run deadlock detection on a built-in example scenario.",
		RunE:  runDetect,
	}

	cmd.Flags().BoolVar(&verbose, "verbose", false, "Verbose output")

	return cmd
}

func runSimulate(cmd *cobra.Command, args []string) error {
	scenarioFile = args[0]

	common.Logger.Printf("Loading scenario from: %s\n", scenarioFile)

	// Load scenario from JSON file
	scenario, err := LoadScenario(scenarioFile)
	if err != nil {
		return fmt.Errorf("failed to load scenario: %w", err)
	}

	// Display scenario
	displayScenario(scenario)

	// Simulate and detect deadlock
	result, err := SimulateDeadlock(scenario)
	if err != nil {
		return fmt.Errorf("simulation failed: %w", err)
	}

	// Display result
	displayResult(result)

	return nil
}

func runDetect(cmd *cobra.Command, args []string) error {
	common.Logger.Println("Running deadlock detection with example scenario")

	// Use example scenario
	scenario := CreateExampleScenario()

	// Display scenario
	displayScenario(scenario)

	// Simulate and detect deadlock
	result, err := SimulateDeadlock(scenario)
	if err != nil {
		return fmt.Errorf("simulation failed: %w", err)
	}

	// Display result
	displayResult(result)

	if verbose {
		fmt.Println("\n💡 Tip: Try creating a safe scenario to see no deadlock detected.")
		fmt.Println("   Example safe scenario:")
		safeScenario := CreateSafeScenario()
		displayScenario(safeScenario)
		safeResult, _ := SimulateDeadlock(safeScenario)
		displayResult(safeResult)
	}

	return nil
}

func displayScenario(scenario *Scenario) {
	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("                      SCENARIO")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("Processes: %d\n", len(scenario.Processes))
	for _, proc := range scenario.Processes {
		fmt.Printf("  %s:\n", proc.ID)
		if len(proc.Holds) > 0 {
			fmt.Printf("    Holds:    %v\n", proc.Holds)
		}
		if len(proc.WaitsFor) > 0 {
			fmt.Printf("    Waits for: %v\n", proc.WaitsFor)
		}
	}
	fmt.Printf("\nResources: %d\n", len(scenario.Resources))
	for _, res := range scenario.Resources {
		fmt.Printf("  %s\n", res.ID)
	}
}

func displayResult(result *DeadlockResult) {
	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("                    DETECTION RESULT")
	fmt.Println("═══════════════════════════════════════════════════════════════")

	if result.HasDeadlock {
		fmt.Println("❌ DEADLOCK DETECTED!")
		fmt.Printf("\nCycle: %s\n", formatCycle(result.Cycle))
		fmt.Println("\nExplanation:")
		fmt.Println("  A circular wait condition exists where processes")
		fmt.Println("  are waiting for each other in a cycle, causing")
		fmt.Println("  all processes to be blocked indefinitely.")
	} else {
		fmt.Println("✅ NO DEADLOCK")
		fmt.Println("\nThe system is in a safe state. No circular wait")
		fmt.Println("conditions were detected.")
	}
	fmt.Println()
}

