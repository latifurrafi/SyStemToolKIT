package deadlock

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/rafi/SySToolkiT/internal/common"
)

// Process represents a process in the system
type Process struct {
	ID        string   `json:"id"`
	Holds     []string `json:"holds"`     // Resources this process holds
	WaitsFor  []string `json:"waits_for"` // Resources this process is waiting for
}

// Resource represents a resource in the system
type Resource struct {
	ID string `json:"id"`
}

// Scenario represents a deadlock scenario
type Scenario struct {
	Processes []Process `json:"processes"`
	Resources []Resource `json:"resources"`
}

// WaitsForGraph represents the waits-for graph
type WaitsForGraph struct {
	Nodes map[string][]string // Process -> list of processes it waits for
}

// DeadlockResult contains the result of deadlock detection
type DeadlockResult struct {
	HasDeadlock bool
	Cycle       []string // Cycle path if deadlock exists
	Message     string
}

// NewWaitsForGraph creates a new waits-for graph from processes
func NewWaitsForGraph(processes []Process) *WaitsForGraph {
	graph := &WaitsForGraph{
		Nodes: make(map[string][]string),
	}

	// Build resource-to-process mapping (who holds what)
	resourceHolders := make(map[string]string) // Resource -> Process that holds it

	for _, proc := range processes {
		// Mark which process holds which resources
		for _, resource := range proc.Holds {
			resourceHolders[resource] = proc.ID
		}
	}

	// Build waits-for graph
	// Process A waits for Process B if A waits for a resource held by B
	for _, proc := range processes {
		var waitsFor []string
		for _, waitingResource := range proc.WaitsFor {
			if holder, exists := resourceHolders[waitingResource]; exists {
				// Only add if it's a different process
				if holder != proc.ID {
					// Avoid duplicates
					found := false
					for _, w := range waitsFor {
						if w == holder {
							found = true
							break
						}
					}
					if !found {
						waitsFor = append(waitsFor, holder)
					}
				}
			}
		}
		if len(waitsFor) > 0 {
			graph.Nodes[proc.ID] = waitsFor
		}
	}

	return graph
}

// DetectDeadlock uses DFS to detect cycles in the waits-for graph
func (g *WaitsForGraph) DetectDeadlock() *DeadlockResult {
	result := &DeadlockResult{
		HasDeadlock: false,
		Cycle:       nil,
	}

	// Colors: white (unvisited), gray (visiting), black (visited)
	color := make(map[string]string)
	parent := make(map[string]string)

	// Initialize all nodes as white (unvisited)
	for node := range g.Nodes {
		color[node] = "white"
	}

	// DFS from each unvisited node
	for node := range g.Nodes {
		if color[node] == "white" {
			cycle := g.dfs(node, color, parent, []string{})
			if cycle != nil {
				result.HasDeadlock = true
				result.Cycle = cycle
				result.Message = fmt.Sprintf("Deadlock detected! Cycle: %s", formatCycle(cycle))
				return result
			}
		}
	}

	result.Message = "No deadlock detected. System is safe."
	return result
}

// dfs performs depth-first search to detect cycles
func (g *WaitsForGraph) dfs(node string, color map[string]string, parent map[string]string, path []string) []string {
	// Mark node as gray (currently visiting)
	color[node] = "gray"
	path = append(path, node)

	// Visit all neighbors
	for _, neighbor := range g.Nodes[node] {
		if color[neighbor] == "gray" {
			// Found a back edge - cycle detected!
			// Find the cycle path
			cycleStart := -1
			for i, n := range path {
				if n == neighbor {
					cycleStart = i
					break
				}
			}
			if cycleStart >= 0 {
				cycle := append(path[cycleStart:], neighbor)
				return cycle
			}
		} else if color[neighbor] == "white" {
			// Recursively visit unvisited neighbor
			cycle := g.dfs(neighbor, color, parent, path)
			if cycle != nil {
				return cycle
			}
		}
	}

	// Mark node as black (fully visited)
	color[node] = "black"
	return nil
}

// formatCycle formats a cycle path for display
func formatCycle(cycle []string) string {
	if len(cycle) == 0 {
		return ""
	}
	result := cycle[0]
	for i := 1; i < len(cycle); i++ {
		result += " -> " + cycle[i]
	}
	return result
}

// LoadScenario loads a scenario from a JSON file
func LoadScenario(filename string) (*Scenario, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenario file: %w", err)
	}

	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &scenario, nil
}

// SimulateDeadlock simulates a deadlock scenario and detects deadlocks
func SimulateDeadlock(scenario *Scenario) (*DeadlockResult, error) {
	common.Logger.Printf("Simulating scenario with %d processes and %d resources\n",
		len(scenario.Processes), len(scenario.Resources))

	// Validate scenario
	if err := validateScenario(scenario); err != nil {
		return nil, err
	}

	// Build waits-for graph
	graph := NewWaitsForGraph(scenario.Processes)

	// Display waits-for graph
	displayWaitsForGraph(graph)

	// Detect deadlock
	result := graph.DetectDeadlock()

	return result, nil
}

// validateScenario validates the scenario data
func validateScenario(scenario *Scenario) error {
	if len(scenario.Processes) == 0 {
		return fmt.Errorf("scenario must have at least one process")
	}

	processIDs := make(map[string]bool)
	for _, proc := range scenario.Processes {
		if proc.ID == "" {
			return fmt.Errorf("process must have an ID")
		}
		if processIDs[proc.ID] {
			return fmt.Errorf("duplicate process ID: %s", proc.ID)
		}
		processIDs[proc.ID] = true
	}

	resourceIDs := make(map[string]bool)
	for _, res := range scenario.Resources {
		if res.ID == "" {
			return fmt.Errorf("resource must have an ID")
		}
		if resourceIDs[res.ID] {
			return fmt.Errorf("duplicate resource ID: %s", res.ID)
		}
		resourceIDs[res.ID] = true
	}

	// Validate that processes reference valid resources
	allResources := make(map[string]bool)
	for _, res := range scenario.Resources {
		allResources[res.ID] = true
	}

	for _, proc := range scenario.Processes {
		for _, resource := range proc.Holds {
			if !allResources[resource] {
				return fmt.Errorf("process %s holds unknown resource: %s", proc.ID, resource)
			}
		}
		for _, resource := range proc.WaitsFor {
			if !allResources[resource] {
				return fmt.Errorf("process %s waits for unknown resource: %s", proc.ID, resource)
			}
		}
	}

	return nil
}

// displayWaitsForGraph displays the waits-for graph
func displayWaitsForGraph(graph *WaitsForGraph) {
	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("                    WAITS-FOR GRAPH")
	fmt.Println("═══════════════════════════════════════════════════════════════")

	if len(graph.Nodes) == 0 {
		fmt.Println("(No wait relationships)")
		return
	}

	for process, waitsFor := range graph.Nodes {
		if len(waitsFor) > 0 {
			fmt.Printf("%s waits for: %v\n", process, waitsFor)
		} else {
			fmt.Printf("%s: (not waiting)\n", process)
		}
	}
	fmt.Println()
}

// CreateExampleScenario creates an example deadlock scenario
func CreateExampleScenario() *Scenario {
	return &Scenario{
		Processes: []Process{
			{
				ID:        "P1",
				Holds:     []string{"R1"},
				WaitsFor:  []string{"R2"},
			},
			{
				ID:        "P2",
				Holds:     []string{"R2"},
				WaitsFor:  []string{"R1"},
			},
		},
		Resources: []Resource{
			{ID: "R1"},
			{ID: "R2"},
		},
	}
}

// CreateSafeScenario creates a safe scenario (no deadlock)
func CreateSafeScenario() *Scenario {
	return &Scenario{
		Processes: []Process{
			{
				ID:        "P1",
				Holds:     []string{"R1"},
				WaitsFor:  []string{"R2"},
			},
			{
				ID:        "P2",
				Holds:     []string{"R2"},
				WaitsFor:  []string{}, // P2 doesn't wait for anything
			},
		},
		Resources: []Resource{
			{ID: "R1"},
			{ID: "R2"},
		},
	}
}

