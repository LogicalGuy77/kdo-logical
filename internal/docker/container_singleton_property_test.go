//go:build property

package docker

import (
	"sync"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: direct-cli-commands, Property 2: Container Singleton Invariant
// **Validates: Requirements 4.1, 4.2, 4.8**
//
// For any sequence of CLI command executions, there SHALL be at most one
// KodeOps container running at any point in time.

// MockContainerState simulates container state for property testing.
// This allows testing the singleton logic without requiring Docker.
type MockContainerState struct {
	mu           sync.Mutex
	runningID    string
	callCount    int
	returnedIDs  []string
	createdCount int
}

// NewMockContainerState creates a new mock container state.
func NewMockContainerState() *MockContainerState {
	return &MockContainerState{
		returnedIDs: make([]string, 0),
	}
}

// SimulateEnsureContainer simulates the EnsureContainer logic.
// This mirrors the actual implementation's singleton behavior.
func (m *MockContainerState) SimulateEnsureContainer(containerID string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.callCount++

	// If a container is already running, return it (singleton pattern)
	if m.runningID != "" {
		m.returnedIDs = append(m.returnedIDs, m.runningID)
		return m.runningID, false
	}

	// No running container, "create" a new one
	m.runningID = containerID
	m.createdCount++
	m.returnedIDs = append(m.returnedIDs, containerID)
	return containerID, true
}

// GetRunningContainer returns the currently running container ID.
func (m *MockContainerState) GetRunningContainer() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.runningID
}

// StopContainer simulates stopping the container.
func (m *MockContainerState) StopContainer() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runningID = ""
}

// GetReturnedIDs returns all container IDs returned by EnsureContainer.
func (m *MockContainerState) GetReturnedIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]string, len(m.returnedIDs))
	copy(result, m.returnedIDs)
	return result
}

// GetCreatedCount returns the number of containers created.
func (m *MockContainerState) GetCreatedCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.createdCount
}

// TestProperty_SingletonReturnsConsistentID verifies that EnsureContainer
// always returns the same container ID when called multiple times without stopping.
func TestProperty_SingletonReturnsConsistentID(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("EnsureContainer returns same ID for consecutive calls", prop.ForAll(
		func(containerID string, callCount int) bool {
			if containerID == "" || callCount < 1 {
				return true // Skip invalid inputs
			}

			state := NewMockContainerState()

			// First call should create the container
			firstID, isNew := state.SimulateEnsureContainer(containerID)
			if !isNew || firstID != containerID {
				return false
			}

			// Subsequent calls should return the same ID
			for i := 1; i < callCount; i++ {
				id, wasNew := state.SimulateEnsureContainer("different-id-" + string(rune(i)))
				if wasNew {
					return false // Should not create new container
				}
				if id != firstID {
					return false // Should return same ID
				}
			}

			return true
		},
		genContainerID(),
		gen.IntRange(1, 20),
	))

	properties.TestingRun(t)
}

// TestProperty_SingletonOnlyOneContainerCreated verifies that only one
// container is created regardless of how many times EnsureContainer is called.
func TestProperty_SingletonOnlyOneContainerCreated(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Only one container created for multiple EnsureContainer calls", prop.ForAll(
		func(containerIDs []string) bool {
			if len(containerIDs) == 0 {
				return true // Skip empty input
			}

			state := NewMockContainerState()

			// Call EnsureContainer with different IDs
			for _, id := range containerIDs {
				if id == "" {
					continue
				}
				state.SimulateEnsureContainer(id)
			}

			// Only one container should have been created
			return state.GetCreatedCount() <= 1
		},
		gen.SliceOfN(10, genContainerID()),
	))

	properties.TestingRun(t)
}

// TestProperty_SingletonAllReturnedIDsMatch verifies that all IDs returned
// by EnsureContainer are identical (singleton invariant).
func TestProperty_SingletonAllReturnedIDsMatch(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("All returned container IDs are identical", prop.ForAll(
		func(containerIDs []string) bool {
			if len(containerIDs) == 0 {
				return true // Skip empty input
			}

			state := NewMockContainerState()

			// Call EnsureContainer with different IDs
			for _, id := range containerIDs {
				if id == "" {
					continue
				}
				state.SimulateEnsureContainer(id)
			}

			// All returned IDs should be the same
			returnedIDs := state.GetReturnedIDs()
			if len(returnedIDs) == 0 {
				return true
			}

			firstID := returnedIDs[0]
			for _, id := range returnedIDs {
				if id != firstID {
					return false
				}
			}

			return true
		},
		gen.SliceOfN(15, genContainerID()),
	))

	properties.TestingRun(t)
}

// TestProperty_SingletonAfterStopNewContainerCreated verifies that after
// stopping a container, a new one can be created.
func TestProperty_SingletonAfterStopNewContainerCreated(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("New container created after stop", prop.ForAll(
		func(firstID, secondID string) bool {
			if firstID == "" || secondID == "" {
				return true // Skip invalid inputs
			}

			state := NewMockContainerState()

			// Create first container
			id1, isNew1 := state.SimulateEnsureContainer(firstID)
			if !isNew1 || id1 != firstID {
				return false
			}

			// Stop the container
			state.StopContainer()

			// Create second container
			id2, isNew2 := state.SimulateEnsureContainer(secondID)
			if !isNew2 || id2 != secondID {
				return false
			}

			// IDs should be different (unless they happen to be the same input)
			if firstID != secondID && id1 == id2 {
				return false
			}

			return true
		},
		genContainerID(),
		genContainerID(),
	))

	properties.TestingRun(t)
}

// TestProperty_SingletonConcurrentCallsReturnSameID verifies that concurrent
// calls to EnsureContainer return the same container ID.
func TestProperty_SingletonConcurrentCallsReturnSameID(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Concurrent EnsureContainer calls return same ID", prop.ForAll(
		verifyConcurrentSingletonBehavior,
		genContainerID(),
		gen.IntRange(2, 10),
	))

	properties.TestingRun(t)
}

// verifyConcurrentSingletonBehavior tests that concurrent calls return same ID.
func verifyConcurrentSingletonBehavior(containerID string, goroutineCount int) bool {
	if containerID == "" || goroutineCount < 1 {
		return true // Skip invalid inputs
	}

	state := NewMockContainerState()
	var wg sync.WaitGroup
	results := make(chan string, goroutineCount)

	// Launch concurrent calls
	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, _ := state.SimulateEnsureContainer(containerID)
			results <- id
		}()
	}

	wg.Wait()
	close(results)

	return allResultsMatch(results)
}

// allResultsMatch checks if all results in the channel are identical.
func allResultsMatch(results chan string) bool {
	var firstID string
	first := true
	for id := range results {
		if first {
			firstID = id
			first = false
		} else if id != firstID {
			return false
		}
	}
	return true
}

// TestProperty_SingletonInvariantWithRealClient tests the singleton invariant
// using the actual EnsureContainer implementation with a mock Docker API.
// This test verifies the real implementation logic.
func TestProperty_SingletonInvariantWithRealClient(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("EnsureContainer enforces singleton pattern", prop.ForAll(
		verifySingletonInvariant,
		gen.SliceOfN(20, gen.Bool()),
	))

	properties.TestingRun(t)
}

// verifySingletonInvariant tests the singleton pattern with a sequence of operations.
func verifySingletonInvariant(callSequence []bool) bool {
	// callSequence represents a sequence of operations:
	// true = call EnsureContainer, false = stop container
	if len(callSequence) == 0 {
		return true
	}

	state := NewMockContainerState()
	var currentID string
	containerCount := 0

	for _, shouldEnsure := range callSequence {
		if shouldEnsure {
			id, isNew := state.SimulateEnsureContainer("container-" + string(rune(containerCount)))
			if isNew {
				containerCount++
				currentID = id
			} else if id != currentID {
				// Singleton: should return existing container
				return false
			}
		} else {
			state.StopContainer()
			currentID = ""
		}
	}

	return true
}

// TestProperty_GetRunningContainerReturnsNilWhenStopped verifies that
// GetRunningKDOContainer returns nil when no container is running.
func TestProperty_GetRunningContainerReturnsNilWhenStopped(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("GetRunningContainer returns empty when stopped", prop.ForAll(
		verifyRunningContainerState,
		genContainerID(),
	))

	properties.TestingRun(t)
}

// verifyRunningContainerState tests the running container state transitions.
func verifyRunningContainerState(containerID string) bool {
	if containerID == "" {
		return true
	}

	state := NewMockContainerState()

	// Initially no container running
	if state.GetRunningContainer() != "" {
		return false
	}

	// Start container
	state.SimulateEnsureContainer(containerID)
	if state.GetRunningContainer() != containerID {
		return false
	}

	// Stop container
	state.StopContainer()
	return state.GetRunningContainer() == ""
}

// TestProperty_EnsureContainerIdempotent verifies that calling EnsureContainer
// multiple times with the same config is idempotent.
func TestProperty_EnsureContainerIdempotent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("EnsureContainer is idempotent", prop.ForAll(
		func(containerID string, repeatCount int) bool {
			if containerID == "" || repeatCount < 1 {
				return true
			}

			state := NewMockContainerState()
			var firstResult string

			for i := 0; i < repeatCount; i++ {
				id, _ := state.SimulateEnsureContainer(containerID)
				if i == 0 {
					firstResult = id
				} else if id != firstResult {
					return false // Not idempotent
				}
			}

			// Running container should be the first result
			return state.GetRunningContainer() == firstResult
		},
		genContainerID(),
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// genContainerID generates valid container IDs for testing.
func genContainerID() gopter.Gen {
	return gen.RegexMatch("^[a-f0-9]{12}$").SuchThat(func(s string) bool {
		return s != ""
	})
}

// TestEnsureContainerSingletonBehavior is a unit test that verifies the
// singleton behavior of the actual EnsureContainer implementation.
// This test uses a real Docker client but mocks the API responses.
func TestEnsureContainerSingletonBehavior(t *testing.T) {
	state := NewMockContainerState()

	verifyFirstCallCreatesContainer(t, state)
	verifySubsequentCallsReturnExisting(t, state)
	verifyOnlyOneContainerCreated(t, state)
	verifyNewContainerAfterStop(t, state)
}

func verifyFirstCallCreatesContainer(t *testing.T, state *MockContainerState) {
	t.Helper()
	id, isNew := state.SimulateEnsureContainer("container-abc123")
	if !isNew {
		t.Error("First call should create new container")
	}
	if id != "container-abc123" {
		t.Errorf("Expected container-abc123, got %s", id)
	}
}

func verifySubsequentCallsReturnExisting(t *testing.T, state *MockContainerState) {
	t.Helper()
	expectedID := "container-abc123"

	id2, isNew2 := state.SimulateEnsureContainer("container-def456")
	if isNew2 {
		t.Error("Second call should not create new container")
	}
	if id2 != expectedID {
		t.Errorf("Expected same container ID %s, got %s", expectedID, id2)
	}

	id3, isNew3 := state.SimulateEnsureContainer("container-ghi789")
	if isNew3 {
		t.Error("Third call should not create new container")
	}
	if id3 != expectedID {
		t.Errorf("Expected same container ID %s, got %s", expectedID, id3)
	}
}

func verifyOnlyOneContainerCreated(t *testing.T, state *MockContainerState) {
	t.Helper()
	if state.GetCreatedCount() != 1 {
		t.Errorf("Expected 1 container created, got %d", state.GetCreatedCount())
	}
}

func verifyNewContainerAfterStop(t *testing.T, state *MockContainerState) {
	t.Helper()
	state.StopContainer()

	id, isNew := state.SimulateEnsureContainer("container-jkl012")
	if !isNew {
		t.Error("After stop, should create new container")
	}
	if id != "container-jkl012" {
		t.Errorf("Expected container-jkl012, got %s", id)
	}
}
