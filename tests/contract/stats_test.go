package contract

import (
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// StatsResponse represents the JSON response from stats command
type StatsResponse struct {
	Period                   string `json:"period"`
	Date                     string `json:"date"`
	WorkTime                 string `json:"work_time"`
	BreakTime                string `json:"break_time"`
	WorkSessionsCompleted    int    `json:"work_sessions_completed"`
	WorkSessionsInProgress   int    `json:"work_sessions_in_progress"`
	BreakSessionsCompleted   int    `json:"break_sessions_completed"`
	CyclesCompleted          int    `json:"cycles_completed"`
	CurrentCycleProgress     string `json:"current_cycle_progress"`
	CompletionRate           float64 `json:"completion_rate"`
	CurrentStreak            int    `json:"current_streak"`
	AverageSessionDuration   string `json:"average_session_duration"`
	TotalSessionsEver        int    `json:"total_sessions_ever"`
	LiveSession              *struct {
		Type          string `json:"type"`
		TimeRemaining string `json:"time_remaining"`
	} `json:"live_session,omitempty"`
}

// TestStatsCommand tests the "stats" command contract
// This test MUST FAIL initially - we haven't implemented the command yet
func TestStatsCommand(t *testing.T) {
	tests := []struct {
		name           string
		setupFunc      func(t *testing.T)
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "stats today with data",
			setupFunc:      setupStatsDataToday,
			args:           []string{"stats", "today"},
			expectedOutput: []string{"📊 Statistics - Today", "Work Time:", "Break Time:", "Cycles Completed:", "Completion Rate:", "Current Streak:"},
			expectedExit:   0,
		},
		{
			name:           "stats default (today)",
			setupFunc:      setupStatsDataToday,
			args:           []string{"stats"},
			expectedOutput: []string{"📊 Statistics - Today", "Work Time:", "Total Sessions:"},
			expectedExit:   0,
		},
		{
			name:           "stats week",
			setupFunc:      setupStatsDataWeek,
			args:           []string{"stats", "week"},
			expectedOutput: []string{"📊 Statistics - Week", "Work Time:", "Break Time:"},
			expectedExit:   0,
		},
		{
			name:           "stats month",
			setupFunc:      setupStatsDataMonth,
			args:           []string{"stats", "month"},
			expectedOutput: []string{"📊 Statistics - Month", "Work Time:", "Break Time:"},
			expectedExit:   0,
		},
		{
			name:           "stats all time",
			setupFunc:      setupStatsDataAllTime,
			args:           []string{"stats", "all"},
			expectedOutput: []string{"📊 Statistics - All Time", "Work Time:", "Total Sessions:"},
			expectedExit:   0,
		},
		{
			name:           "stats with active session",
			setupFunc:      setupStatsWithActiveSession,
			args:           []string{"stats", "today"},
			expectedOutput: []string{"📊 Statistics - Today", "🔄 Live session:", "in progress", "Work"},
			expectedExit:   0,
		},
		{
			name:           "stats with no data",
			setupFunc:      setupNoStatsData,
			args:           []string{"stats", "today"},
			expectedOutput: []string{"📊 Statistics - Today", "Work Time: 0", "Total Sessions: 0"},
			expectedExit:   0,
		},
		{
			name:           "stats with help flag",
			args:           []string{"stats", "--help"},
			expectedOutput: []string{"Display usage statistics and analytics", "Usage:", "piki-pomodoro stats"},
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
				require.NoError(t, err, "Stats command should succeed")
			} else {
				require.Error(t, err, "Stats command should fail")
			}

			// Verify expected output appears
			outputStr := string(output)
			for _, expected := range tt.expectedOutput {
				assert.Contains(t, outputStr, expected, "Output should contain expected text: %s", expected)
			}
		})
	}
}

// TestStatsJSONFormat tests the JSON output format
func TestStatsJSONFormat(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func(t *testing.T)
		args      []string
		validator func(t *testing.T, response StatsResponse)
	}{
		{
			name:      "JSON format today with data",
			setupFunc: setupStatsDataTodayJSON,
			args:      []string{"stats", "today", "--format=json"},
			validator: validateStatsTodayJSON,
		},
		{
			name:      "JSON format with active session",
			setupFunc: setupStatsWithActiveSessionJSON,
			args:      []string{"stats", "today", "--format=json"},
			validator: validateStatsWithActiveSessionJSON,
		},
		{
			name:      "JSON format with no data",
			setupFunc: setupNoStatsData,
			args:      []string{"stats", "today", "--format=json"},
			validator: validateStatsNoDataJSON,
		},
		{
			name:      "JSON format all time",
			setupFunc: setupStatsDataAllTimeJSON,
			args:      []string{"stats", "all", "--format=json"},
			validator: validateStatsAllTimeJSON,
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
			require.NoError(t, err, "Stats command should succeed")

			// Parse JSON response
			var response StatsResponse
			err = json.Unmarshal(output, &response)
			require.NoError(t, err, "Output should be valid JSON")

			// Run specific validation
			if tt.validator != nil {
				tt.validator(t, response)
			}
		})
	}
}

// TestStatsCalculations tests that statistics are calculated correctly
func TestStatsCalculations(t *testing.T) {
	t.Run("completion rate calculation", func(t *testing.T) {
		cleanupSession(t)
		setupStatsForCalculation(t, 8, 10) // 8 completed out of 10 started

		cmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		output, err := cmd.CombinedOutput()

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Stats command should succeed")

		var response StatsResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Should parse JSON")

		assert.Equal(t, 0.8, response.CompletionRate, "Completion rate should be 80%")
	})

	t.Run("average session duration", func(t *testing.T) {
		cleanupSession(t)
		setupStatsWithSessionDurations(t, []int{25, 24, 25, 23}) // minutes

		cmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Stats command should succeed")

		var response StatsResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Should parse JSON")

		assert.Contains(t, response.AverageSessionDuration, "24m", "Average should be around 24 minutes")
	})

	t.Run("current streak calculation", func(t *testing.T) {
		cleanupSession(t)
		setupStatsWithStreak(t, 5) // 5 consecutive completed sessions

		cmd := exec.Command("piki-pomodoro", "stats", "today")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Stats command should succeed")
		assert.Contains(t, string(output), "Current Streak: 5", "Should show correct streak")
	})
}

// TestStatsPeriods tests different time period calculations
func TestStatsPeriods(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		setupFunc    func(t *testing.T)
		expectedPeriod string
	}{
		{
			name:          "today period",
			args:          []string{"stats", "today"},
			setupFunc:     setupStatsAcrossMultipleDays,
			expectedPeriod: "today",
		},
		{
			name:          "week period",
			args:          []string{"stats", "week"},
			setupFunc:     setupStatsAcrossMultipleDays,
			expectedPeriod: "week",
		},
		{
			name:          "month period",
			args:          []string{"stats", "month"},
			setupFunc:     setupStatsAcrossMultipleDays,
			expectedPeriod: "month",
		},
		{
			name:          "all time period",
			args:          []string{"stats", "all"},
			setupFunc:     setupStatsAcrossMultipleDays,
			expectedPeriod: "all_time",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanupSession(t)
			tt.setupFunc(t)

			cmd := exec.Command("piki-pomodoro", tt.args...)
			cmd = exec.Command("piki-pomodoro", append(tt.args, "--format=json")...)
			output, err := cmd.CombinedOutput()

			require.NoError(t, err, "Stats command should succeed")

			var response StatsResponse
			err = json.Unmarshal(output, &response)
			require.NoError(t, err, "Should parse JSON")

			assert.Equal(t, tt.expectedPeriod, response.Period, "Period should match requested")
		})
	}
}

// TestStatsValidation tests input validation
func TestStatsValidation(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		expectError  bool
		errorMessage string
	}{
		{
			name:         "invalid period",
			args:         []string{"stats", "invalid"},
			expectError:  true,
			errorMessage: "invalid period",
		},
		{
			name:         "invalid format",
			args:         []string{"stats", "today", "--format=invalid"},
			expectError:  true,
			errorMessage: "invalid format",
		},
		{
			name:         "extra arguments",
			args:         []string{"stats", "today", "extra"},
			expectError:  true,
			errorMessage: "too many arguments",
		},
		{
			name:         "valid period today",
			args:         []string{"stats", "today"},
			expectError:  false,
			errorMessage: "",
		},
		{
			name:         "valid period week",
			args:         []string{"stats", "week"},
			expectError:  false,
			errorMessage: "",
		},
		{
			name:         "valid json format",
			args:         []string{"stats", "--format=json"},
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

// Helper functions to set up test scenarios

func setupStatsDataToday(t *testing.T) {
	t.Log("Setting up stats data for today - not implemented yet")
}

func setupStatsDataWeek(t *testing.T) {
	t.Log("Setting up stats data for week - not implemented yet")
}

func setupStatsDataMonth(t *testing.T) {
	t.Log("Setting up stats data for month - not implemented yet")
}

func setupStatsDataAllTime(t *testing.T) {
	t.Log("Setting up stats data for all time - not implemented yet")
}

func setupStatsWithActiveSession(t *testing.T) {
	t.Log("Setting up stats with active session - not implemented yet")
}

func setupNoStatsData(t *testing.T) {
	t.Log("Setting up no stats data - not implemented yet")
}

func setupStatsDataTodayJSON(t *testing.T) {
	setupStatsDataToday(t)
}

func setupStatsWithActiveSessionJSON(t *testing.T) {
	setupStatsWithActiveSession(t)
}

func setupStatsDataAllTimeJSON(t *testing.T) {
	setupStatsDataAllTime(t)
}

func setupStatsForCalculation(t *testing.T, completed, total int) {
	t.Log("Setting up stats for calculation - not implemented yet")
}

func setupStatsWithSessionDurations(t *testing.T, durations []int) {
	t.Log("Setting up stats with session durations - not implemented yet")
}

func setupStatsWithStreak(t *testing.T, streak int) {
	t.Log("Setting up stats with streak - not implemented yet")
}

func setupStatsAcrossMultipleDays(t *testing.T) {
	t.Log("Setting up stats across multiple days - not implemented yet")
}

// JSON response validators

func validateStatsTodayJSON(t *testing.T, response StatsResponse) {
	assert.Equal(t, "today", response.Period, "Period should be today")
	assert.NotEmpty(t, response.Date, "Should have date")
	assert.GreaterOrEqual(t, response.WorkSessionsCompleted, 0, "Work sessions should be non-negative")
	assert.GreaterOrEqual(t, response.CompletionRate, 0.0, "Completion rate should be non-negative")
}

func validateStatsWithActiveSessionJSON(t *testing.T, response StatsResponse) {
	assert.NotNil(t, response.LiveSession, "Should have live session data")
	assert.NotEmpty(t, response.LiveSession.Type, "Live session should have type")
	assert.NotEmpty(t, response.LiveSession.TimeRemaining, "Live session should have time remaining")
}

func validateStatsNoDataJSON(t *testing.T, response StatsResponse) {
	assert.Equal(t, 0, response.WorkSessionsCompleted, "Should have no work sessions")
	assert.Equal(t, 0, response.TotalSessionsEver, "Should have no total sessions")
	assert.Nil(t, response.LiveSession, "Should have no live session")
}

func validateStatsAllTimeJSON(t *testing.T, response StatsResponse) {
	assert.Equal(t, "all_time", response.Period, "Period should be all_time")
	assert.GreaterOrEqual(t, response.TotalSessionsEver, 0, "Total sessions should be non-negative")
}

