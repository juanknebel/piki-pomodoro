package contract

import (
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestResumeWorkCommand tests the "resume work" command contract
// This test MUST FAIL initially - we haven't implemented the command yet
func TestResumeWorkCommand(t *testing.T) {
	tests := []struct {
		name           string
		setupFunc      func(t *testing.T) // Set up interrupted session state
		args           []string
		expectedOutput []string
		expectedExit   int
		timeout        time.Duration
	}{
		{
			name:           "resume work with interrupted session",
			setupFunc:      setupInterruptedWorkSession,
			args:           []string{"resume", "work"},
			expectedOutput: []string{"🔄 Resuming Pomodoro Session", "Cycle:", "=== Work Session", "remaining) ==="},
			expectedExit:   0,
			timeout:        5 * time.Second,
		},
		{
			name:           "resume work with interrupted break",
			setupFunc:      setupInterruptedBreakSession,
			args:           []string{"resume", "work"},
			expectedOutput: []string{"🔄 Resuming Pomodoro Session", "=== Short Break", "remaining) ==="},
			expectedExit:   0,
			timeout:        5 * time.Second,
		},
		{
			name:           "resume work with no interrupted session",
			setupFunc:      setupNoInterruptedSession,
			args:           []string{"resume", "work"},
			expectedOutput: []string{"No interrupted session found", "Use 'piki-pomodoro start work' to begin a new session"},
			expectedExit:   0,
			timeout:        2 * time.Second,
		},
		{
			name:           "resume work with help flag",
			args:           []string{"resume", "work", "--help"},
			expectedOutput: []string{"Resume the last interrupted pomodoro session", "Usage:", "piki-pomodoro resume work"},
			expectedExit:   0,
			timeout:        2 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up any existing session state first
			cleanupSession(t)

			// Set up test condition
			if tt.setupFunc != nil {
				tt.setupFunc(t)
			}

			// Build the command
			cmd := exec.Command("piki-pomodoro", tt.args...)

			var output string
			var err error

			// For the actual resume commands that start sessions, handle timeout
			if tt.name == "resume work with interrupted session" || tt.name == "resume work with interrupted break" {
				output, err = runCommandWithTimeout(cmd, tt.timeout)
			} else {
				// For help and non-blocking commands
				outputBytes, cmdErr := cmd.CombinedOutput()
				output = string(outputBytes)
				err = cmdErr
			}

			// Check exit code expectations
			if tt.expectedExit == 0 {
				require.NoError(t, err, "Command should start/complete without error")
			} else {
				require.Error(t, err, "Command should exit with error")
			}

			// Verify expected output appears
			for _, expected := range tt.expectedOutput {
				assert.Contains(t, output, expected, fmt.Sprintf("Output should contain expected text: %s", expected))
			}

			// For resume commands that should work, verify session is running
			if tt.name == "resume work with interrupted session" || tt.name == "resume work with interrupted break" {
				statusCmd := exec.Command("piki-pomodoro", "status")
				statusOutput, statusErr := statusCmd.CombinedOutput()

				if statusErr == nil {
					// Verify status shows an active session
					statusStr := string(statusOutput)
					assert.Contains(t, statusStr, "active", "Status should show active session after resume")
				}
			}
		})
	}
}

// TestResumeWorkErrorCases tests error scenarios for resume work command
func TestResumeWorkErrorCases(t *testing.T) {
	tests := []struct {
		name           string
		setupFunc      func(t *testing.T)
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "resume work when session already active",
			setupFunc:      setupActiveSession,
			args:           []string{"resume", "work"},
			expectedOutput: []string{"Pomodoro session already running", "Use 'piki-pomodoro stop' first"},
			expectedExit:   2,
		},
		{
			name:           "resume work with corrupted session state",
			setupFunc:      setupCorruptedSessionState,
			args:           []string{"resume", "work"},
			expectedOutput: []string{"Cannot resume corrupted session", "Starting fresh session"},
			expectedExit:   0,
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
			} else {
				require.NoError(t, err, "Command should succeed")
			}

			// Check output
			for _, expected := range tt.expectedOutput {
				assert.Contains(t, string(output), expected, "Output should contain expected message")
			}
		})
	}
}

// TestResumeWorkTimeCalculation tests that resume properly calculates remaining time
func TestResumeWorkTimeCalculation(t *testing.T) {
	t.Run("resume work shows correct remaining time", func(t *testing.T) {
		cleanupSession(t)

		// Set up a work session interrupted after 12 minutes and 34 seconds
		setupInterruptedWorkSessionWithTime(t, 12*time.Minute+34*time.Second)

		// Resume the session
		cmd := exec.Command("piki-pomodoro", "resume", "work")
		output, err := runCommandWithTimeout(cmd, 3*time.Second)

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Resume command should start successfully")

		// Should show remaining time: 25:00 - 12:34 = 12:26
		assert.Contains(t, output, "12:26 remaining", "Should show correct remaining time")
		assert.Contains(t, output, "Work Session", "Should indicate it's a work session")
	})

	t.Run("resume break shows correct remaining time", func(t *testing.T) {
		cleanupSession(t)

		// Set up a break session interrupted after 2 minutes and 15 seconds
		setupInterruptedBreakSessionWithTime(t, 2*time.Minute+15*time.Second)

		cmd := exec.Command("piki-pomodoro", "resume", "work")
		output, err := runCommandWithTimeout(cmd, 3*time.Second)

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Resume command should start successfully")

		// Should show remaining time: 5:00 - 2:15 = 2:45
		assert.Contains(t, output, "02:45 remaining", "Should show correct remaining break time")
		assert.Contains(t, output, "Short Break", "Should indicate it's a break session")
	})
}

// TestResumeWorkValidation tests input validation
func TestResumeWorkValidation(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		expectError  bool
		errorMessage string
	}{
		{
			name:         "invalid subcommand",
			args:         []string{"resume", "invalid"},
			expectError:  true,
			errorMessage: "unknown command",
		},
		{
			name:         "missing subcommand",
			args:         []string{"resume"},
			expectError:  true,
			errorMessage: "requires a subcommand",
		},
		{
			name:         "extra arguments",
			args:         []string{"resume", "work", "extra"},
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

// Helper functions to set up test scenarios
// These will fail initially but provide the correct test structure

func setupInterruptedWorkSession(t *testing.T) {
	// This function should create a database state where a work session
	// was interrupted and can be resumed
	// For now, this will be a no-op, but the test structure is correct
	t.Log("Setting up interrupted work session - not implemented yet")
}

func setupInterruptedBreakSession(t *testing.T) {
	// This function should create a database state where a break session
	// was interrupted and can be resumed
	t.Log("Setting up interrupted break session - not implemented yet")
}

func setupNoInterruptedSession(t *testing.T) {
	// This function should ensure no interrupted session exists
	// (clean database state)
	t.Log("Setting up no interrupted session state - not implemented yet")
}

func setupActiveSession(t *testing.T) {
	// This function should start an active session to test error case
	// when trying to resume while another session is running
	t.Log("Setting up active session - not implemented yet")
}

func setupCorruptedSessionState(t *testing.T) {
	// This function should create a corrupted session state to test
	// error handling and recovery
	t.Log("Setting up corrupted session state - not implemented yet")
}

func setupInterruptedWorkSessionWithTime(t *testing.T, elapsedTime time.Duration) {
	// This function should create a work session interrupted after specific time
	t.Log(fmt.Sprintf("Setting up interrupted work session with %v elapsed - not implemented yet", elapsedTime))
}

func setupInterruptedBreakSessionWithTime(t *testing.T, elapsedTime time.Duration) {
	// This function should create a break session interrupted after specific time
	t.Log(fmt.Sprintf("Setting up interrupted break session with %v elapsed - not implemented yet", elapsedTime))
}

