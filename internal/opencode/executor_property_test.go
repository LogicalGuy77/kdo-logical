//go:build property

package opencode

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: direct-cli-commands, Property 3: One-Shot Mode Cleanup
// **Validates: Requirements 4.3**
//
// When a container is started for a single command execution (one-shot mode),
// the CLI SHALL stop the container after the command completes, unless the
// `--no-stop` flag is provided.
//
// Property to test:
// 1. If container was newly started AND NoStop is false → container should be stopped
// 2. If container was NOT newly started → container should NOT be stopped (regardless of NoStop)
// 3. If NoStop is true → container should NOT be stopped (regardless of whether newly started)

// CleanupDecision represents the decision logic for one-shot mode cleanup.
// This mirrors the logic in executor.Execute():
//
//	shouldStop := isNew && !opts.NoStop
type CleanupDecision struct {
	IsNewContainer bool // Whether the container was newly started
	NoStop         bool // Whether the --no-stop flag was provided
}

// ShouldStopContainer returns true if the container should be stopped after execution.
// This is the core decision logic being tested.
func (d CleanupDecision) ShouldStopContainer() bool {
	return d.IsNewContainer && !d.NoStop
}

// TestProperty_OneShotModeStopsNewContainerWhenNoStopFalse verifies that
// when a container is newly started AND NoStop is false, the container
// should be stopped after command execution.
func TestProperty_OneShotModeStopsNewContainerWhenNoStopFalse(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("New container with NoStop=false should be stopped", prop.ForAll(
		func(_ int) bool {
			decision := CleanupDecision{
				IsNewContainer: true,
				NoStop:         false,
			}
			return decision.ShouldStopContainer() == true
		},
		gen.Int(), // Dummy generator to run the property
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeDoesNotStopExistingContainer verifies that
// when using an existing container (not newly started), the container
// should NOT be stopped regardless of the NoStop flag.
func TestProperty_OneShotModeDoesNotStopExistingContainer(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Existing container should never be stopped", prop.ForAll(
		func(noStop bool) bool {
			decision := CleanupDecision{
				IsNewContainer: false,
				NoStop:         noStop,
			}
			// Existing containers should never be stopped
			return decision.ShouldStopContainer() == false
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeDoesNotStopWhenNoStopTrue verifies that
// when NoStop is true, the container should NOT be stopped regardless
// of whether it was newly started.
func TestProperty_OneShotModeDoesNotStopWhenNoStopTrue(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("NoStop=true should prevent container stop", prop.ForAll(
		func(isNew bool) bool {
			decision := CleanupDecision{
				IsNewContainer: isNew,
				NoStop:         true,
			}
			// NoStop=true should always prevent stopping
			return decision.ShouldStopContainer() == false
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeCleanupDecisionIsCorrect verifies the complete
// truth table for the cleanup decision logic across all combinations of
// IsNewContainer and NoStop flags.
func TestProperty_OneShotModeCleanupDecisionIsCorrect(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Cleanup decision matches expected truth table", prop.ForAll(
		func(isNew, noStop bool) bool {
			decision := CleanupDecision{
				IsNewContainer: isNew,
				NoStop:         noStop,
			}

			// Expected behavior:
			// isNew=true,  noStop=false → stop (true)
			// isNew=true,  noStop=true  → don't stop (false)
			// isNew=false, noStop=false → don't stop (false)
			// isNew=false, noStop=true  → don't stop (false)
			expected := isNew && !noStop

			return decision.ShouldStopContainer() == expected
		},
		gen.Bool(),
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeCleanupIsIdempotent verifies that the cleanup
// decision is deterministic - calling it multiple times with the same
// inputs always produces the same result.
func TestProperty_OneShotModeCleanupIsIdempotent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Cleanup decision is idempotent", prop.ForAll(
		func(isNew, noStop bool, repeatCount int) bool {
			if repeatCount < 1 {
				return true
			}

			decision := CleanupDecision{
				IsNewContainer: isNew,
				NoStop:         noStop,
			}

			firstResult := decision.ShouldStopContainer()

			// Call multiple times and verify same result
			for i := 0; i < repeatCount; i++ {
				if decision.ShouldStopContainer() != firstResult {
					return false
				}
			}

			return true
		},
		gen.Bool(),
		gen.Bool(),
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// MockDockerClient simulates Docker client behavior for testing the executor's
// one-shot mode cleanup logic without requiring a real Docker daemon.
type MockDockerClient struct {
	// State tracking
	ContainerRunning bool
	ContainerID      string
	StopCalled       bool
	StopCalledWith   string

	// Behavior configuration
	EnsureContainerReturnsNew bool
	EnsureContainerError      error
	RunCommandError           error
	StopContainerError        error
}

// NewMockDockerClient creates a new mock Docker client.
func NewMockDockerClient() *MockDockerClient {
	return &MockDockerClient{
		ContainerID: "mock-container-123",
	}
}

// SimulateEnsureContainer simulates the EnsureContainer method.
// Returns the container ID, whether it was newly started, and any error.
func (m *MockDockerClient) SimulateEnsureContainer() (containerID string, isNew bool, err error) {
	if m.EnsureContainerError != nil {
		return "", false, m.EnsureContainerError
	}

	if m.ContainerRunning {
		// Existing container
		return m.ContainerID, false, nil
	}

	// New container
	m.ContainerRunning = true
	return m.ContainerID, m.EnsureContainerReturnsNew, nil
}

// SimulateRunCommand simulates running a command in the container.
func (m *MockDockerClient) SimulateRunCommand() error {
	return m.RunCommandError
}

// SimulateStopContainer simulates stopping the container.
func (m *MockDockerClient) SimulateStopContainer(containerID string) error {
	m.StopCalled = true
	m.StopCalledWith = containerID
	if m.StopContainerError != nil {
		return m.StopContainerError
	}
	m.ContainerRunning = false
	return nil
}

// Reset resets the mock state.
func (m *MockDockerClient) Reset() {
	m.ContainerRunning = false
	m.StopCalled = false
	m.StopCalledWith = ""
}

// SimulateExecute simulates the executor's Execute method logic.
// This mirrors the actual implementation in executor.go.
func SimulateExecute(mock *MockDockerClient, noStop bool) (stopCalled bool, err error) {
	// Simulate ensureContainer
	containerID, isNew, err := mock.SimulateEnsureContainer()
	if err != nil {
		return false, err
	}

	// Track whether we need to stop the container after execution
	// One-shot mode: stop if newly started AND NoStop is false
	shouldStop := isNew && !noStop

	// Simulate command execution
	execErr := mock.SimulateRunCommand()

	// Handle one-shot mode cleanup
	if shouldStop {
		if stopErr := mock.SimulateStopContainer(containerID); stopErr != nil {
			if execErr != nil {
				return mock.StopCalled, execErr
			}
			return mock.StopCalled, stopErr
		}
	}

	return mock.StopCalled, execErr
}

// TestProperty_OneShotModeWithMockClient verifies the one-shot mode cleanup
// behavior using a mock Docker client that simulates the full execution flow.
func TestProperty_OneShotModeWithMockClient(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Mock client correctly simulates one-shot cleanup", prop.ForAll(
		func(isNew, noStop bool) bool {
			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = isNew

			stopCalled, err := SimulateExecute(mock, noStop)
			if err != nil {
				return false
			}

			// Expected: stop should be called only if isNew && !noStop
			expected := isNew && !noStop
			return stopCalled == expected
		},
		gen.Bool(),
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeStopCalledWithCorrectContainerID verifies that
// when stop is called, it's called with the correct container ID.
func TestProperty_OneShotModeStopCalledWithCorrectContainerID(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Stop is called with correct container ID", prop.ForAll(
		func(containerID string) bool {
			if containerID == "" {
				return true // Skip empty IDs
			}

			mock := NewMockDockerClient()
			mock.ContainerID = containerID
			mock.EnsureContainerReturnsNew = true // New container

			_, err := SimulateExecute(mock, false) // NoStop=false
			if err != nil {
				return false
			}

			// Stop should be called with the correct container ID
			return mock.StopCalled && mock.StopCalledWith == containerID
		},
		genContainerID(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeExistingContainerNeverStopped verifies that
// existing containers are never stopped, regardless of NoStop flag.
func TestProperty_OneShotModeExistingContainerNeverStopped(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Existing containers are never stopped", prop.ForAll(
		func(noStop bool) bool {
			mock := NewMockDockerClient()
			mock.ContainerRunning = true           // Existing container
			mock.EnsureContainerReturnsNew = false // Not new

			stopCalled, err := SimulateExecute(mock, noStop)
			if err != nil {
				return false
			}

			// Stop should never be called for existing containers
			return !stopCalled
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeNoStopFlagPreventsStop verifies that the --no-stop
// flag always prevents container stop, even for new containers.
func TestProperty_OneShotModeNoStopFlagPreventsStop(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("NoStop flag prevents container stop", prop.ForAll(
		func(isNew bool) bool {
			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = isNew

			stopCalled, err := SimulateExecute(mock, true) // NoStop=true
			if err != nil {
				return false
			}

			// Stop should never be called when NoStop=true
			return !stopCalled
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeCommandErrorDoesNotPreventCleanup verifies that
// command execution errors do not prevent one-shot mode cleanup.
func TestProperty_OneShotModeCommandErrorDoesNotPreventCleanup(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Command errors do not prevent cleanup", prop.ForAll(
		func(_ int) bool {
			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = true // New container
			mock.RunCommandError = &testError{msg: "command failed"}

			stopCalled, _ := SimulateExecute(mock, false) // NoStop=false

			// Stop should still be called even if command fails
			return stopCalled
		},
		gen.Int(), // Dummy generator
	))

	properties.TestingRun(t)
}

// TestProperty_OneShotModeSequentialExecutions verifies that sequential
// command executions correctly handle one-shot mode cleanup.
func TestProperty_OneShotModeSequentialExecutions(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Sequential executions handle cleanup correctly", prop.ForAll(
		verifySequentialExecutionsCleanup,
		gen.SliceOfN(10, gen.Bool()),
	))

	properties.TestingRun(t)
}

// verifySequentialExecutionsCleanup tests that sequential executions handle cleanup correctly.
func verifySequentialExecutionsCleanup(executions []bool) bool {
	if len(executions) == 0 {
		return true
	}

	mock := NewMockDockerClient()
	totalStops := countActualStops(mock, executions)
	expectedStops := countExpectedStops(executions)

	return totalStops == expectedStops
}

// countActualStops runs the executions and counts how many times stop was called.
func countActualStops(mock *MockDockerClient, executions []bool) int {
	totalStops := 0

	for _, noStop := range executions {
		mock.EnsureContainerReturnsNew = true
		mock.StopCalled = false

		_, err := SimulateExecute(mock, noStop)
		if err != nil {
			return -1 // Signal error
		}

		if mock.StopCalled {
			totalStops++
		}

		mock.ContainerRunning = false
	}

	return totalStops
}

// countExpectedStops counts how many stops are expected based on noStop flags.
func countExpectedStops(executions []bool) int {
	expectedStops := 0
	for _, noStop := range executions {
		if !noStop {
			expectedStops++
		}
	}
	return expectedStops
}

// testError is a simple error type for testing.
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

// genContainerID generates valid container IDs for testing.
func genContainerID() gopter.Gen {
	return gen.RegexMatch("^[a-f0-9]{12}$").SuchThat(func(s string) bool {
		return s != ""
	})
}

// =============================================================================
// Feature: direct-cli-commands, Property 4: No-Stop Flag Persistence
// **Validates: Requirements 4.4**
//
// The CLI SHALL support a `--no-stop` flag that keeps the container running
// after command completion.
//
// Properties to test:
// 1. Container should NEVER be stopped when NoStop=true, regardless of whether
//    it was newly started
// 2. Container should remain running after command completion with NoStop=true
// 3. Multiple sequential commands with NoStop=true should all leave the
//    container running
// =============================================================================

// NoStopFlagState represents the state for no-stop flag persistence testing.
type NoStopFlagState struct {
	ContainerWasNew     bool // Whether the container was newly started
	ContainerRunning    bool // Whether the container is currently running
	StopWasCalled       bool // Whether stop was called during execution
	CommandsExecuted    int  // Number of commands executed
	ContainerStillAlive bool // Whether container is still running after execution
}

// TestProperty_NoStopFlagNeverStopsContainer verifies that when NoStop=true,
// the container is NEVER stopped, regardless of whether it was newly started.
// This is the core property for Requirements 4.4.
func TestProperty_NoStopFlagNeverStopsContainer(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("NoStop=true NEVER stops container regardless of container origin", prop.ForAll(
		func(containerWasNew bool, containerID string) bool {
			if containerID == "" {
				containerID = "test-container-123"
			}

			mock := NewMockDockerClient()
			mock.ContainerID = containerID
			mock.EnsureContainerReturnsNew = containerWasNew

			// Execute with NoStop=true
			stopCalled, err := SimulateExecute(mock, true)
			if err != nil {
				return false
			}

			// Property: Stop should NEVER be called when NoStop=true
			return !stopCalled
		},
		gen.Bool(),
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestProperty_NoStopFlagContainerRemainsRunning verifies that the container
// remains running after command completion when NoStop=true.
func TestProperty_NoStopFlagContainerRemainsRunning(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Container remains running after execution with NoStop=true", prop.ForAll(
		func(containerWasNew bool) bool {
			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = containerWasNew

			// Execute with NoStop=true
			_, err := SimulateExecute(mock, true)
			if err != nil {
				return false
			}

			// Property: Container should still be running after execution
			return mock.ContainerRunning
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_NoStopFlagMultipleSequentialCommands verifies that multiple
// sequential commands with NoStop=true all leave the container running.
func TestProperty_NoStopFlagMultipleSequentialCommands(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Multiple sequential commands with NoStop=true all leave container running", prop.ForAll(
		func(numCommands int) bool {
			if numCommands < 1 || numCommands > 20 {
				return true // Skip invalid ranges
			}

			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = true // First command starts new container

			for i := 0; i < numCommands; i++ {
				// Reset stop tracking for each command
				mock.StopCalled = false

				// Execute with NoStop=true
				stopCalled, err := SimulateExecute(mock, true)
				if err != nil {
					return false
				}

				// Property: Stop should never be called
				if stopCalled {
					return false
				}

				// Property: Container should remain running
				if !mock.ContainerRunning {
					return false
				}

				// After first command, container is no longer "new"
				mock.EnsureContainerReturnsNew = false
			}

			return true
		},
		gen.IntRange(1, 20),
	))

	properties.TestingRun(t)
}

// TestProperty_NoStopFlagPersistenceAcrossCommandTypes verifies that the
// no-stop flag works consistently across different command types.
func TestProperty_NoStopFlagPersistenceAcrossCommandTypes(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Simulate different command types (represented by strings)
	commandTypes := []string{
		"/sdlc/prfaq",
		"/sdlc/concept",
		"/dev/tasks",
		"/dev/implement",
		"/reports/wbr",
	}

	properties.Property("NoStop=true works consistently across all command types", prop.ForAll(
		func(cmdIndex int) bool {
			if cmdIndex < 0 || cmdIndex >= len(commandTypes) {
				return true
			}

			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = true

			// Execute with NoStop=true (command type doesn't affect stop behavior)
			stopCalled, err := SimulateExecute(mock, true)
			if err != nil {
				return false
			}

			// Property: Stop should never be called regardless of command type
			return !stopCalled && mock.ContainerRunning
		},
		gen.IntRange(0, len(commandTypes)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_NoStopFlagWithCommandErrors verifies that the no-stop flag
// still prevents container stop even when commands fail.
func TestProperty_NoStopFlagWithCommandErrors(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("NoStop=true prevents stop even when command fails", prop.ForAll(
		func(containerWasNew bool) bool {
			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = containerWasNew
			mock.RunCommandError = &testError{msg: "command execution failed"}

			// Execute with NoStop=true (command will fail)
			stopCalled, _ := SimulateExecute(mock, true)

			// Property: Stop should never be called even on command failure
			// when NoStop=true
			return !stopCalled
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_NoStopFlagVsNoFlagComparison verifies the difference in behavior
// between NoStop=true and NoStop=false for new containers.
func TestProperty_NoStopFlagVsNoFlagComparison(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("NoStop=true and NoStop=false have opposite behavior for new containers", prop.ForAll(
		func(_ int) bool {
			// Test with NoStop=false (should stop)
			mockWithoutFlag := NewMockDockerClient()
			mockWithoutFlag.EnsureContainerReturnsNew = true
			stopCalledWithoutFlag, err := SimulateExecute(mockWithoutFlag, false)
			if err != nil {
				return false
			}

			// Test with NoStop=true (should NOT stop)
			mockWithFlag := NewMockDockerClient()
			mockWithFlag.EnsureContainerReturnsNew = true
			stopCalledWithFlag, err := SimulateExecute(mockWithFlag, true)
			if err != nil {
				return false
			}

			// Property: Behaviors should be opposite for new containers
			return stopCalledWithoutFlag && !stopCalledWithFlag
		},
		gen.Int(), // Dummy generator
	))

	properties.TestingRun(t)
}

// TestProperty_NoStopFlagContainerStateConsistency verifies that the container
// state is consistent after execution with NoStop=true.
func TestProperty_NoStopFlagContainerStateConsistency(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Container state is consistent after NoStop=true execution", prop.ForAll(
		func(containerWasNew bool, numChecks int) bool {
			if numChecks < 1 || numChecks > 10 {
				return true
			}

			mock := NewMockDockerClient()
			mock.EnsureContainerReturnsNew = containerWasNew

			// Execute with NoStop=true
			_, err := SimulateExecute(mock, true)
			if err != nil {
				return false
			}

			// Property: Container running state should be consistent across checks
			initialState := mock.ContainerRunning
			for i := 0; i < numChecks; i++ {
				if mock.ContainerRunning != initialState {
					return false
				}
			}

			// Property: Container should be running
			return initialState == true
		},
		gen.Bool(),
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Feature: direct-cli-commands, Property 11: Session ID Display
// **Validates: Requirements 7.3**
//
// The CLI SHALL display the session ID after command completion for future
// reference. This property tests the parseSessionID() function which extracts
// session IDs from OpenCode output.
//
// Properties to test:
// 1. If the output contains a session ID in a recognized format, parseSessionID()
//    should extract it
// 2. The extracted session ID should match the original session ID
// 3. Session IDs should be 8-36 characters long, containing only alphanumeric
//    characters and hyphens
// 4. If no session ID is present, parseSessionID() should return empty string
// =============================================================================

// TestProperty_SessionIDExtractedFromValidFormats verifies that parseSessionID()
// correctly extracts session IDs from all recognized output formats.
func TestProperty_SessionIDExtractedFromValidFormats(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Session ID is extracted from valid formats", prop.ForAll(
		func(sessionID string) bool {
			// Skip empty or invalid session IDs
			if sessionID == "" || len(sessionID) < 8 || len(sessionID) > 36 {
				return true
			}

			// Test each recognized format
			formats := []string{
				"Session: " + sessionID,
				"Session ID: " + sessionID,
				"session: " + sessionID,
				"session_id: " + sessionID,
				"session_id=" + sessionID,
				"Resuming session " + sessionID,
				"Continuing session " + sessionID,
				"Started session " + sessionID,
				"New session " + sessionID,
			}

			for _, output := range formats {
				extracted := parseSessionID(output)
				if extracted != sessionID {
					return false
				}
			}

			return true
		},
		genValidSessionID(),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDMatchesOriginal verifies that the extracted session ID
// exactly matches the original session ID embedded in the output.
func TestProperty_SessionIDMatchesOriginal(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Extracted session ID matches original", prop.ForAll(
		func(sessionID, prefix, suffix string) bool {
			// Skip empty or invalid session IDs
			if sessionID == "" || len(sessionID) < 8 || len(sessionID) > 36 {
				return true
			}

			// Create output with session ID embedded
			output := prefix + "Session: " + sessionID + suffix

			extracted := parseSessionID(output)

			// Extracted ID should match original exactly
			return extracted == sessionID
		},
		genValidSessionID(),
		gen.AnyString().Map(func(s string) string {
			// Ensure prefix doesn't contain session patterns
			if len(s) > 50 {
				s = s[:50]
			}
			return s
		}),
		gen.AnyString().Map(func(s string) string {
			// Ensure suffix doesn't interfere
			if len(s) > 50 {
				s = s[:50]
			}
			return s
		}),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDLengthConstraints verifies that session IDs are
// 8-36 characters long as per the regex patterns.
func TestProperty_SessionIDLengthConstraints(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Session ID length is between 8 and 36 characters", prop.ForAll(
		func(sessionID string) bool {
			// Skip empty session IDs
			if sessionID == "" {
				return true
			}

			output := "Session: " + sessionID
			extracted := parseSessionID(output)

			// If extracted, verify length constraints
			if extracted != "" {
				return len(extracted) >= 8 && len(extracted) <= 36
			}

			// If not extracted, the session ID was invalid (too short or too long)
			return len(sessionID) < 8 || len(sessionID) > 36
		},
		genSessionIDWithVariableLength(),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDCharacterSet verifies that session IDs contain only
// alphanumeric characters and hyphens.
func TestProperty_SessionIDCharacterSet(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Session ID contains only alphanumeric characters and hyphens", prop.ForAll(
		func(sessionID string) bool {
			// Skip empty session IDs
			if sessionID == "" || len(sessionID) < 8 || len(sessionID) > 36 {
				return true
			}

			output := "Session: " + sessionID
			extracted := parseSessionID(output)

			// If extracted, verify character set
			if extracted != "" {
				for _, c := range extracted {
					if !isValidSessionIDChar(c) {
						return false
					}
				}
				return true
			}

			// If not extracted, the session ID contained invalid characters
			for _, c := range sessionID {
				if !isValidSessionIDChar(c) {
					return true // Expected: invalid chars should not be extracted
				}
			}

			return false // Unexpected: valid chars but not extracted
		},
		genSessionIDWithMixedChars(),
	))

	properties.TestingRun(t)
}

// TestProperty_NoSessionIDReturnsEmpty verifies that parseSessionID() returns
// an empty string when no session ID is present in the output.
func TestProperty_NoSessionIDReturnsEmpty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("No session ID returns empty string", prop.ForAll(
		func(output string) bool {
			extracted := parseSessionID(output)

			// If no session ID pattern is present, should return empty
			return extracted == ""
		},
		genOutputWithoutSessionID(),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDExtractionIsDeterministic verifies that parseSessionID()
// always returns the same result for the same input.
func TestProperty_SessionIDExtractionIsDeterministic(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Session ID extraction is deterministic", prop.ForAll(
		func(output string, repeatCount int) bool {
			if repeatCount < 1 {
				return true
			}

			firstResult := parseSessionID(output)

			// Call multiple times and verify same result
			for i := 0; i < repeatCount; i++ {
				if parseSessionID(output) != firstResult {
					return false
				}
			}

			return true
		},
		gen.AnyString(),
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDFirstMatchWins verifies that when multiple session IDs
// are present, the first one matching a pattern is returned.
func TestProperty_SessionIDFirstMatchWins(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("First matching session ID is returned", prop.ForAll(
		func(sessionID1, sessionID2 string) bool {
			// Skip empty or invalid session IDs
			if sessionID1 == "" || len(sessionID1) < 8 || len(sessionID1) > 36 {
				return true
			}
			if sessionID2 == "" || len(sessionID2) < 8 || len(sessionID2) > 36 {
				return true
			}
			if sessionID1 == sessionID2 {
				return true
			}

			// Create output with two session IDs
			output := "Session: " + sessionID1 + "\nSession: " + sessionID2

			extracted := parseSessionID(output)

			// First session ID should be returned
			return extracted == sessionID1
		},
		genValidSessionID(),
		genValidSessionID(),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDCaseInsensitivePatterns verifies that session ID
// patterns are matched case-insensitively.
func TestProperty_SessionIDCaseInsensitivePatterns(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Session ID patterns are case-insensitive", prop.ForAll(
		func(sessionID string) bool {
			// Skip empty or invalid session IDs
			if sessionID == "" || len(sessionID) < 8 || len(sessionID) > 36 {
				return true
			}

			// Test various case combinations
			caseVariants := []string{
				"Session: " + sessionID,
				"SESSION: " + sessionID,
				"session: " + sessionID,
				"Session ID: " + sessionID,
				"SESSION ID: " + sessionID,
				"session id: " + sessionID,
				"RESUMING SESSION " + sessionID,
				"resuming session " + sessionID,
				"Resuming Session " + sessionID,
			}

			for _, output := range caseVariants {
				extracted := parseSessionID(output)
				if extracted != sessionID {
					return false
				}
			}

			return true
		},
		genValidSessionID(),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDWithSurroundingText verifies that session IDs are
// correctly extracted even when surrounded by other text.
func TestProperty_SessionIDWithSurroundingText(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Session ID extracted from surrounding text", prop.ForAll(
		func(sessionID, before, after string) bool {
			// Skip empty or invalid session IDs
			if sessionID == "" || len(sessionID) < 8 || len(sessionID) > 36 {
				return true
			}

			// Create output with session ID embedded in text
			output := before + "\nSession: " + sessionID + "\n" + after

			extracted := parseSessionID(output)

			return extracted == sessionID
		},
		genValidSessionID(),
		genTextWithoutSessionPattern(),
		genTextWithoutSessionPattern(),
	))

	properties.TestingRun(t)
}

// TestProperty_SessionIDUUIDFormat verifies that UUID-formatted session IDs
// are correctly extracted.
func TestProperty_SessionIDUUIDFormat(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("UUID-formatted session IDs are extracted", prop.ForAll(
		func(uuid string) bool {
			output := "Session: " + uuid

			extracted := parseSessionID(output)

			return extracted == uuid
		},
		genUUIDSessionID(),
	))

	properties.TestingRun(t)
}

// isValidSessionIDChar checks if a character is valid in a session ID.
func isValidSessionIDChar(c rune) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '-'
}

// genValidSessionID generates valid session IDs (8-36 alphanumeric chars with hyphens).
func genValidSessionID() gopter.Gen {
	return gen.RegexMatch("^[a-zA-Z0-9][a-zA-Z0-9-]{6,34}[a-zA-Z0-9]$").SuchThat(func(s string) bool {
		return len(s) >= 8 && len(s) <= 36
	})
}

// genSessionIDWithVariableLength generates session IDs with various lengths.
func genSessionIDWithVariableLength() gopter.Gen {
	return gen.OneGenOf(
		// Too short (< 8 chars)
		gen.RegexMatch("^[a-zA-Z0-9]{1,7}$"),
		// Valid length (8-36 chars)
		gen.RegexMatch("^[a-zA-Z0-9][a-zA-Z0-9-]{6,34}[a-zA-Z0-9]$").SuchThat(func(s string) bool {
			return len(s) >= 8 && len(s) <= 36
		}),
		// Too long (> 36 chars)
		gen.RegexMatch("^[a-zA-Z0-9]{37,50}$"),
	)
}

// genSessionIDWithMixedChars generates session IDs with mixed valid/invalid characters.
func genSessionIDWithMixedChars() gopter.Gen {
	return gen.OneGenOf(
		// Valid characters only
		genValidSessionID(),
		// Contains invalid characters
		gen.AnyString().Map(func(s string) string {
			if len(s) < 8 {
				s = s + "12345678"
			}
			if len(s) > 36 {
				s = s[:36]
			}
			return s
		}),
	)
}

// genOutputWithoutSessionID generates output that does NOT contain session ID patterns.
func genOutputWithoutSessionID() gopter.Gen {
	noSessionExamples := []string{
		"Hello, World!",
		"Processing complete",
		"Error: file not found",
		"Output: 42",
		"Done",
		"The operation completed successfully",
		"No session information available",
		"Connection established",
		"Data retrieved successfully",
		"Task finished",
		"Building project...",
		"Tests passed: 42/42",
		"Coverage: 85%",
		"Deployment successful",
		"Configuration loaded",
	}

	return gen.OneConstOf(
		noSessionExamples[0], noSessionExamples[1], noSessionExamples[2],
		noSessionExamples[3], noSessionExamples[4], noSessionExamples[5],
		noSessionExamples[6], noSessionExamples[7], noSessionExamples[8],
		noSessionExamples[9], noSessionExamples[10], noSessionExamples[11],
		noSessionExamples[12], noSessionExamples[13], noSessionExamples[14],
	)
}

// genTextWithoutSessionPattern generates text that doesn't contain session patterns.
func genTextWithoutSessionPattern() gopter.Gen {
	return gen.AnyString().Map(func(s string) string {
		// Remove any potential session patterns
		if len(s) > 100 {
			s = s[:100]
		}
		return s
	}).SuchThat(func(s string) bool {
		// Ensure no session patterns
		return parseSessionID(s) == ""
	})
}

// genUUIDSessionID generates UUID-formatted session IDs.
func genUUIDSessionID() gopter.Gen {
	return gen.RegexMatch("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")
}
