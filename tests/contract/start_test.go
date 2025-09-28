package contract

import (
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStartCommand tests the "start" command contract
func TestStartCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedExit   int
		timeout        time.Duration
	}{
		{
			name:           "start creates new session",
			args:           []string{"start"},
			expectedOutput: []string{"🍅 Starting Pomodoro Timer", "Work: 25m0s | Break: 5m0s | Long Break: 15m0s", "Press Ctrl+C to stop"},
			expectedExit:   0, // Will be interrupted when we stop it
			timeout:        3 * time.Second,
		},
		{
			name:           "start with help flag",
			args:           []string{"start", "--help"},
			expectedOutput: []string{"Start a Pomodoro timer with fixed intervals", "Usage:", "piki-pomodoro start"},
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

			// For the actual start command, we need to kill it after verification
			if tt.name == "start creates new session" {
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

// TestStartCommandErrorCases tests error scenarios for start command
func TestStartCommandErrorCases(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "start with invalid argument",
			args:           []string{"start", "invalid"},
			expectedOutput: []string{"unknown command", "start"},
			expectedExit:   1,
		},
		{
			name:           "start with multiple arguments",
			args:           []string{"start", "arg1", "arg2"},
			expectedOutput: []string{"unknown command", "start"},
			expectedExit:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			if tt.expectedExit != 0 {
				assert.Error(t, err, "Command should return error for invalid input")
			} else {
				assert.NoError(t, err, "Command should succeed")
			}

			for _, expected := range tt.expectedOutput {
				assert.Contains(t, string(output), expected, "Should contain expected error message")
			}
		})
	}
}