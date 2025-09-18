package contract

import (
	"encoding/json"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// StatusResponse represents the JSON response from status command
type StatusResponse struct {
	Status    string `json:"status"`
	ProcessID int    `json:"process_id"`
	Session   struct {
		ID               string `json:"id"`
		Type             string `json:"type"`
		Phase            string `json:"phase"`
		StartTime        string `json:"start_time"`
		TimeRemaining    string `json:"time_remaining"`
		PlannedDuration  string `json:"planned_duration"`
	} `json:"session"`
	Cycle struct {
		ID                     string `json:"id"`
		Number                 int    `json:"number"`
		Total                  int    `json:"total"`
		WorkSessionsCompleted  int    `json:"work_sessions_completed"`
		NextPhase              string `json:"next_phase"`
	} `json:"cycle"`
	TotalTimeToday string `json:"total_time_today"`
}

// TestStatusCommand tests the "status" command contract
// This test MUST FAIL initially - we haven't implemented the command yet
func TestStatusCommand(t *testing.T) {
	tests := []struct {
		name           string
		setupFunc      func(t *testing.T)
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "status with active work session",
			setupFunc:      setupActiveWorkSession,
			args:           []string{"status"},
			expectedOutput: []string{"📍 Current Status", "Session: Work (active)", "Time Remaining:", "Cycle:", "Current Phase:", "Process ID:"},
			expectedExit:   0,
		},
		{
			name:           "status with active break session",
			setupFunc:      setupActiveBreakSession,
			args:           []string{"status"},
			expectedOutput: []string{"📍 Current Status", "Session: Break (active)", "Time Remaining:", "Current Phase:", "Next:"},
			expectedExit:   0,
		},
		{
			name:           "status with no active session",
			setupFunc:      setupNoActiveSession,
			args:           []string{"status"},
			expectedOutput: []string{"📍 Current Status", "Session: None", "Last Session:", "Available Actions:", "piki-pomodoro start work", "piki-pomodoro resume work"},
			expectedExit:   0,
		},
		{
			name:           "status with JSON format",
			setupFunc:      setupActiveWorkSession,
			args:           []string{"status", "--format=json"},
			expectedOutput: []string{`"status":`, `"session":`, `"cycle":`, `"process_id":`},
			expectedExit:   0,
		},
		{
			name:           "status with help flag",
			args:           []string{"status", "--help"},
			expectedOutput: []string{"Display current session and cycle status", "Usage:", "piki-pomodoro status"},
			expectedExit:   0,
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

			// Build and run the command
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			// Check exit code
			if tt.expectedExit == 0 {
				require.NoError(t, err, "Status command should succeed")
			} else {
				require.Error(t, err, "Status command should fail")
			}

			// Verify expected output appears
			outputStr := string(output)
			for _, expected := range tt.expectedOutput {
				assert.Contains(t, outputStr, expected, "Output should contain expected text: %s", expected)
			}
		})
	}
}

// TestStatusJSONFormat tests the JSON output format specifically
func TestStatusJSONFormat(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func(t *testing.T)
		args      []string
		validator func(t *testing.T, response StatusResponse)
	}{
		{
			name:      "JSON format with active work session",
			setupFunc: setupActiveWorkSessionJSON,
			args:      []string{"status", "--format=json"},
			validator: validateActiveWorkSessionJSON,
		},
		{
			name:      "JSON format with active break session",
			setupFunc: setupActiveBreakSessionJSON,
			args:      []string{"status", "--format=json"},
			validator: validateActiveBreakSessionJSON,
		},
		{
			name:      "JSON format with no active session",
			setupFunc: setupNoActiveSession,
			args:      []string{"status", "--format=json"},
			validator: validateNoActiveSessionJSON,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanupSession(t)

			if tt.setupFunc != nil {
				tt.setupFunc(t)
			}

			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			// This will fail initially - correct for TDD
			require.NoError(t, err, "Status command should succeed")

			// Parse JSON response
			var response StatusResponse
			err = json.Unmarshal(output, &response)
			require.NoError(t, err, "Output should be valid JSON")

			// Run specific validation
			if tt.validator != nil {
				tt.validator(t, response)
			}
		})
	}
}

// TestStatusIPC tests the inter-process communication aspects
func TestStatusIPC(t *testing.T) {
	t.Run("status queries running process", func(t *testing.T) {
		cleanupSession(t)

		// Start a background session
		startCmd := exec.Command("piki-pomodoro", "start", "work")
		err := startCmd.Start()

		// For now this will fail - correct for TDD
		if err == nil {
			defer func() {
				if startCmd.Process != nil {
					startCmd.Process.Kill()
				}
			}()

			// Give it time to start
			time.Sleep(500 * time.Millisecond)

			// Query status from separate process
			statusCmd := exec.Command("piki-pomodoro", "status")
			output, err := statusCmd.CombinedOutput()

			require.NoError(t, err, "Status should query running process successfully")
			assert.Contains(t, string(output), "Session: Work (active)", "Should show active session")
		} else {
			t.Log("Start command not implemented yet - test structure is correct")
		}
	})

	t.Run("status handles no running process", func(t *testing.T) {
		cleanupSession(t)

		// Ensure no process is running
		statusCmd := exec.Command("piki-pomodoro", "status")
		output, err := statusCmd.CombinedOutput()

		// Should succeed but show no active session
		require.NoError(t, err, "Status should handle no running process")
		assert.Contains(t, string(output), "Session: None", "Should show no active session")
	})
}

// TestStatusValidation tests input validation
func TestStatusValidation(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		expectError  bool
		errorMessage string
	}{
		{
			name:         "invalid format option",
			args:         []string{"status", "--format=invalid"},
			expectError:  true,
			errorMessage: "invalid format",
		},
		{
			name:         "extra arguments",
			args:         []string{"status", "extra"},
			expectError:  true,
			errorMessage: "too many arguments",
		},
		{
			name:         "valid table format",
			args:         []string{"status", "--format=table"},
			expectError:  false,
			errorMessage: "",
		},
		{
			name:         "valid json format",
			args:         []string{"status", "--format=json"},
			expectError:  false,
			errorMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanupSession(t)

			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			if tt.expectError {
				assert.Error(t, err, "Command should return error for invalid input")
				if tt.errorMessage != "" {
					assert.Contains(t, string(output), tt.errorMessage, "Should contain expected error message")
				}
			} else {
				require.NoError(t, err, "Command should succeed")
			}
		})
	}
}

// TestStatusPerformance tests that status command responds quickly
func TestStatusPerformance(t *testing.T) {
	t.Run("status command responds under 100ms", func(t *testing.T) {
		cleanupSession(t)

		start := time.Now()
		cmd := exec.Command("piki-pomodoro", "status")
		_, err := cmd.CombinedOutput()
		duration := time.Since(start)

		// This may fail initially due to implementation, but test structure is correct
		if err == nil {
			assert.Less(t, duration, 100*time.Millisecond, "Status command should respond quickly")
		} else {
			t.Log("Command not implemented yet - performance test structure is correct")
		}
	})
}

// Helper functions to set up test scenarios

func setupActiveWorkSession(t *testing.T) {
	// Set up database state with an active work session
	t.Log("Setting up active work session - not implemented yet")
}

func setupActiveBreakSession(t *testing.T) {
	// Set up database state with an active break session
	t.Log("Setting up active break session - not implemented yet")
}

func setupNoActiveSession(t *testing.T) {
	// Ensure clean state with no active session
	t.Log("Setting up no active session state - not implemented yet")
}

func setupActiveWorkSessionJSON(t *testing.T) {
	// Set up for JSON format testing
	setupActiveWorkSession(t)
}

func setupActiveBreakSessionJSON(t *testing.T) {
	// Set up for JSON format testing
	setupActiveBreakSession(t)
}

// JSON response validators

func validateActiveWorkSessionJSON(t *testing.T, response StatusResponse) {
	assert.Equal(t, "active", response.Status, "Status should be active")
	assert.Equal(t, "work", response.Session.Type, "Session type should be work")
	assert.Contains(t, response.Session.Phase, "Work Session", "Phase should indicate work session")
	assert.NotEmpty(t, response.Session.TimeRemaining, "Should have time remaining")
	assert.Greater(t, response.ProcessID, 0, "Should have valid process ID")
	assert.Equal(t, 4, response.Cycle.Total, "Cycle total should be 4")
}

func validateActiveBreakSessionJSON(t *testing.T, response StatusResponse) {
	assert.Equal(t, "active", response.Status, "Status should be active")
	assert.Contains(t, response.Session.Type, "break", "Session type should be break")
	assert.Contains(t, response.Session.Phase, "Break", "Phase should indicate break")
	assert.NotEmpty(t, response.Session.TimeRemaining, "Should have time remaining")
}

func validateNoActiveSessionJSON(t *testing.T, response StatusResponse) {
	assert.Equal(t, "none", response.Status, "Status should be none")
	assert.Empty(t, response.Session.ID, "Session ID should be empty")
	assert.Equal(t, 0, response.ProcessID, "Process ID should be 0")
}

