package contract

import (
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStartWorkCommand tests the "start work" command contract
// This test MUST FAIL initially - we haven't implemented the command yet
func TestStartWorkCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedExit   int
		timeout        time.Duration
	}{
		{
			name:           "start work creates new session",
			args:           []string{"start", "work"},
			expectedOutput: []string{"🍅 Starting Pomodoro Session", "Cycle: 1 of 4", "=== Work Session 1 (25:00) ==="},
			expectedExit:   0, // Will be 1 (interrupted) when we stop it
			timeout:        5 * time.Second,
		},
		{
			name:           "start work with help flag",
			args:           []string{"start", "work", "--help"},
			expectedOutput: []string{"Start a new pomodoro session", "Usage:", "piki-pomodoro start work"},
			expectedExit:   0,
			timeout:        2 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up any existing session state
			cleanupSession(t)

			// Build the command
			cmd := exec.Command("piki-pomodoro", tt.args...)

			// For the actual start work command, we need to kill it after verification
			if tt.name == "start work creates new session" {
				// Start the command
				output, err := runCommandWithTimeout(cmd, tt.timeout)

				// The command should start successfully and show initial output
				if tt.expectedExit == 0 {
					require.NoError(t, err, "Command should start without error")
				}

				// Verify expected output appears
				for _, expected := range tt.expectedOutput {
					assert.Contains(t, output, expected, "Output should contain expected text")
				}

				// Verify the session is running by checking status
				statusCmd := exec.Command("piki-pomodoro", "status")
				statusOutput, statusErr := statusCmd.CombinedOutput()

				if statusErr == nil {
					// If status works, verify it shows an active session
					assert.Contains(t, string(statusOutput), "Session: Work (active)", "Status should show active work session")
				}
			} else {
				// For help and other non-blocking commands
				output, err := cmd.CombinedOutput()

				if tt.expectedExit == 0 {
					require.NoError(t, err, "Command should exit successfully")
				} else {
					require.Error(t, err, "Command should exit with error")
				}

				for _, expected := range tt.expectedOutput {
					assert.Contains(t, string(output), expected, "Output should contain expected text")
				}
			}
		})
	}
}

// TestStartWorkErrorCases tests error scenarios for start work command
func TestStartWorkErrorCases(t *testing.T) {
	tests := []struct {
		name           string
		setupFunc      func(t *testing.T) // Function to set up error condition
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name: "start work when session already active",
			setupFunc: func(t *testing.T) {
				// This will fail initially since we haven't implemented anything yet
				// But the test structure is correct for when we do implement
			},
			args:           []string{"start", "work"},
			expectedOutput: []string{"Pomodoro session already running", "Use 'piki-pomodoro stop' first"},
			expectedExit:   2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up first
			cleanupSession(t)

			// Set up error condition
			if tt.setupFunc != nil {
				tt.setupFunc(t)
			}

			// Run the command
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			// Check exit code
			if tt.expectedExit != 0 {
				require.Error(t, err, "Command should exit with error")

				if exitError, ok := err.(*exec.ExitError); ok {
					assert.Equal(t, tt.expectedExit, exitError.ExitCode(), "Exit code should match expected")
				}
			}

			// Check output
			for _, expected := range tt.expectedOutput {
				assert.Contains(t, string(output), expected, "Output should contain expected error message")
			}
		})
	}
}


// TestStartWorkProcessManagement tests process-related aspects
func TestStartWorkProcessManagement(t *testing.T) {
	t.Run("start work creates background process", func(t *testing.T) {
		cleanupSession(t)

		// This test will fail initially - we haven't implemented process management
		cmd := exec.Command("piki-pomodoro", "start", "work")

		// Start command should create a background process
		err := cmd.Start()

		// For now, this will fail because the binary doesn't exist
		// When implemented, we should be able to:
		// 1. Start the process
		// 2. Verify it's running in background
		// 3. Check that PID is tracked
		// 4. Verify session state is saved

		// This assertion will fail initially, which is correct for TDD
		assert.NoError(t, err, "Should be able to start background process")

		// Clean up
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	})
}

// TestStartWorkSignalHandling tests signal handling behavior
func TestStartWorkSignalHandling(t *testing.T) {
	t.Run("SIGINT saves session state", func(t *testing.T) {
		cleanupSession(t)

		// This test structure is correct but will fail initially
		// When implemented, should test:
		// 1. Start work session
		// 2. Send SIGINT
		// 3. Verify session state is saved for resumption
		// 4. Verify clean shutdown

		t.Skip("Skipping until basic command implementation is complete")
	})

	t.Run("SIGTERM graceful shutdown", func(t *testing.T) {
		cleanupSession(t)

		// Similar to above - correct structure, will fail initially
		t.Skip("Skipping until basic command implementation is complete")
	})
}

// TestStartWorkOutputFormat tests the output formatting
func TestStartWorkOutputFormat(t *testing.T) {
	t.Run("output contains required elements", func(t *testing.T) {
		cleanupSession(t)

		// Test that output contains all required elements from contract
		expectedElements := []string{
			"🍅 Starting Pomodoro Session",
			"Cycle: 1 of 4",
			"=== Work Session 1 (25:00) ===",
			"⏰", // Timer display
		}

		// This will fail initially - correct for TDD
		cmd := exec.Command("piki-pomodoro", "start", "work")
		output, err := runCommandWithTimeout(cmd, 3*time.Second)

		// These assertions will fail initially
		require.NoError(t, err, "Command should start successfully")

		for _, element := range expectedElements {
			assert.Contains(t, output, element, fmt.Sprintf("Output should contain: %s", element))
		}
	})
}

// TestStartWorkValidation tests input validation
func TestStartWorkValidation(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		expectError  bool
		errorMessage string
	}{
		{
			name:         "invalid subcommand",
			args:         []string{"start", "invalid"},
			expectError:  true,
			errorMessage: "unknown command",
		},
		{
			name:         "missing subcommand",
			args:         []string{"start"},
			expectError:  true,
			errorMessage: "requires a subcommand",
		},
		{
			name:         "extra arguments",
			args:         []string{"start", "work", "extra"},
			expectError:  true,
			errorMessage: "too many arguments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			if tt.expectError {
				assert.Error(t, err, "Command should return error for invalid input")
				assert.Contains(t, string(output), tt.errorMessage, "Should contain expected error message")
			} else {
				assert.NoError(t, err, "Command should succeed")
			}
		})
	}
}