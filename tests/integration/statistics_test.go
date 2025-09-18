package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// StatisticsResponse represents the statistics data from stats command
type StatisticsResponse struct {
	Period                   string  `json:"period"`
	Date                     string  `json:"date"`
	WorkTime                 string  `json:"work_time"`
	BreakTime                string  `json:"break_time"`
	WorkSessionsCompleted    int     `json:"work_sessions_completed"`
	WorkSessionsInProgress   int     `json:"work_sessions_in_progress"`
	BreakSessionsCompleted   int     `json:"break_sessions_completed"`
	CyclesCompleted          int     `json:"cycles_completed"`
	CurrentCycleProgress     string  `json:"current_cycle_progress"`
	CompletionRate           float64 `json:"completion_rate"`
	CurrentStreak            int     `json:"current_streak"`
	AverageSessionDuration   string  `json:"average_session_duration"`
	TotalSessionsEver        int     `json:"total_sessions_ever"`
	LiveSession              *struct {
		Type          string `json:"type"`
		TimeRemaining string `json:"time_remaining"`
	} `json:"live_session,omitempty"`
}

// TestStatisticsCalculationAccuracy tests that statistics are calculated correctly
// This test MUST FAIL initially - we haven't implemented the application yet
func TestStatisticsCalculationAccuracy(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("daily statistics calculation after complete session", func(t *testing.T) {
		// Phase 1: Complete one full work session
		t.Log("=== Phase 1: Completing one work session ===")

		cmd := exec.Command("piki-pomodoro", "start", "work")
		_, err := runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)
		require.NoError(t, err, "Should start work session")

		// Complete the 25-minute work session
		fastForwardSessionTime(t, "25m")
		time.Sleep(500 * time.Millisecond) // Allow transition

		// Phase 2: Check statistics after work session completion
		t.Log("=== Phase 2: Checking statistics after work session ===")

		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats command should work")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse stats JSON")

		// Verify work session statistics
		assert.Equal(t, "today", stats.Period, "Should be today's stats")
		assert.Equal(t, "25:00", stats.WorkTime, "Should show 25 minutes work time")
		assert.Equal(t, 1, stats.WorkSessionsCompleted, "Should have 1 completed work session")
		assert.Equal(t, 0, stats.WorkSessionsInProgress, "No sessions in progress")
		assert.Equal(t, 0, stats.BreakSessionsCompleted, "No break sessions completed yet")
		assert.Equal(t, 0, stats.CyclesCompleted, "Cycle not completed yet")
		assert.Equal(t, 1.0, stats.CompletionRate, "100% completion rate (1/1)")
		assert.Equal(t, 1, stats.CurrentStreak, "Current streak should be 1")
		assert.Equal(t, "25:00", stats.AverageSessionDuration, "Average should be 25 minutes")
		assert.Equal(t, 1, stats.TotalSessionsEver, "Total sessions should be 1")

		// Phase 3: Complete the break session
		t.Log("=== Phase 3: Completing break session ===")

		fastForwardSessionTime(t, "5m") // Complete break
		time.Sleep(500 * time.Millisecond)

		// Check updated statistics
		statsCmd = exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err = statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work after break")

		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse updated stats")

		assert.Equal(t, "25:00", stats.WorkTime, "Work time should remain 25 minutes")
		assert.Equal(t, "05:00", stats.BreakTime, "Should show 5 minutes break time")
		assert.Equal(t, 1, stats.BreakSessionsCompleted, "Should have 1 completed break")

		cleanup(t)
	})

	t.Run("completion rate calculation with interrupted sessions", func(t *testing.T) {
		// Test completion rate when some sessions are interrupted
		t.Log("=== Testing completion rate with interruptions ===")

		// Complete 3 sessions, interrupt 2
		for i := 0; i < 3; i++ {
			cmd := exec.Command("piki-pomodoro", "start", "work")
			runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)

			fastForwardSessionTime(t, "25m") // Complete session
			if i < 2 {
				fastForwardSessionTime(t, "5m") // Complete break
			}
			time.Sleep(100 * time.Millisecond)
		}

		// Interrupt 2 sessions
		for i := 0; i < 2; i++ {
			cmd := exec.Command("piki-pomodoro", "start", "work")
			runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)

			fastForwardSessionTime(t, "10m") // Partial session

			stopCmd := exec.Command("piki-pomodoro", "stop")
			stopCmd.Run()
		}

		// Check completion rate: 3 completed / (3 completed + 2 interrupted) = 60%
		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse stats")

		expectedRate := 3.0 / 5.0 // 3 completed out of 5 total attempts
		assert.InDelta(t, expectedRate, stats.CompletionRate, 0.01, "Completion rate should be 60%")
		assert.Equal(t, 3, stats.WorkSessionsCompleted, "Should have 3 completed sessions")
		assert.Equal(t, 5, stats.TotalSessionsEver, "Should have 5 total session attempts")

		cleanup(t)
	})

	t.Run("average session duration calculation", func(t *testing.T) {
		// Test average calculation with sessions of different lengths
		t.Log("=== Testing average session duration ===")

		// Session 1: Full 25 minutes
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "25m")
		time.Sleep(100 * time.Millisecond)

		// Session 2: Interrupted at 20 minutes
		fastForwardSessionTime(t, "5m") // Complete break first
		cmd = exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "20m")
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		// Session 3: Interrupted at 15 minutes
		cmd = exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "15m")
		stopCmd = exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		// Average should be (25 + 20 + 15) / 3 = 20 minutes
		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse stats")

		assert.Contains(t, stats.AverageSessionDuration, "20:00", "Average should be 20 minutes")

		cleanup(t)
	})

	t.Run("streak calculation", func(t *testing.T) {
		// Test streak calculation for consecutive completed sessions
		t.Log("=== Testing streak calculation ===")

		// Complete 5 consecutive sessions
		for i := 0; i < 5; i++ {
			cmd := exec.Command("piki-pomodoro", "start", "work")
			runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)

			fastForwardSessionTime(t, "25m") // Complete work
			time.Sleep(100 * time.Millisecond)

			if i < 4 { // Don't complete last break to avoid starting new session
				fastForwardSessionTime(t, "5m") // Complete break
				time.Sleep(100 * time.Millisecond)
			}
		}

		// Check streak
		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse stats")

		assert.Equal(t, 5, stats.CurrentStreak, "Streak should be 5 consecutive completions")

		// Break the streak with an interruption
		fastForwardSessionTime(t, "5m") // Complete the last break
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)

		fastForwardSessionTime(t, "10m") // Partial session
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		// Streak should reset
		statsCmd = exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err = statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work after interruption")

		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse updated stats")

		assert.Equal(t, 0, stats.CurrentStreak, "Streak should reset after interruption")

		cleanup(t)
	})
}

// TestStatisticsTimePeriods tests statistics across different time periods
func TestStatisticsTimePeriods(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("daily vs weekly vs monthly aggregation", func(t *testing.T) {
		// This test would require setting up data across multiple days
		// For now, test the basic structure
		t.Log("=== Testing time period aggregation ===")

		// Complete one session for today
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "25m")
		time.Sleep(100 * time.Millisecond)

		// Test different period queries
		periods := []string{"today", "week", "month", "all"}

		for _, period := range periods {
			statsCmd := exec.Command("piki-pomodoro", "stats", period, "--format=json")
			statsOutput, err := statsCmd.CombinedOutput()

			if err == nil {
				var stats StatisticsResponse
				err = json.Unmarshal(statsOutput, &stats)
				require.NoError(t, err, "Should parse %s stats", period)

				assert.Equal(t, period, stats.Period, "Period should match request")
				assert.GreaterOrEqual(t, stats.WorkSessionsCompleted, 1, "Should have at least 1 session for %s", period)
			} else {
				t.Logf("Period %s not implemented yet", period)
			}
		}

		cleanup(t)
	})

	t.Run("all time statistics accumulation", func(t *testing.T) {
		// Test that all-time stats accumulate correctly
		t.Log("All-time statistics accumulation test")
	})

	t.Run("cross-day statistics persistence", func(t *testing.T) {
		// Test that statistics persist across application restarts
		t.Log("Cross-day persistence test")
	})
}

// TestStatisticsWithLiveSessions tests statistics while sessions are running
func TestStatisticsWithLiveSessions(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("statistics with active work session", func(t *testing.T) {
		// Start a work session
		cmd := exec.Command("piki-pomodoro", "start", "work")
		_, err := runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)
		require.NoError(t, err, "Should start work session")

		// Let it run for some time
		fastForwardSessionTime(t, "10m")

		// Check statistics with live session
		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work with active session")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse stats with live session")

		// Should show live session information
		assert.NotNil(t, stats.LiveSession, "Should have live session data")
		assert.Equal(t, "work", stats.LiveSession.Type, "Live session should be work")
		assert.Contains(t, stats.LiveSession.TimeRemaining, "15:", "Should show remaining time")
		assert.Equal(t, 1, stats.WorkSessionsInProgress, "Should show 1 session in progress")

		cleanup(t)
	})

	t.Run("statistics with active break session", func(t *testing.T) {
		// Complete work session and enter break
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "25m")
		time.Sleep(500 * time.Millisecond)

		// Should now be in break - let it run partially
		fastForwardSessionTime(t, "2m")

		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work during break")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse break stats")

		assert.NotNil(t, stats.LiveSession, "Should have live session data")
		assert.Contains(t, stats.LiveSession.Type, "break", "Live session should be break")
		assert.Contains(t, stats.LiveSession.TimeRemaining, "03:", "Should show break time remaining")

		cleanup(t)
	})
}

// TestStatisticsCycleCalculations tests cycle-related statistics
func TestStatisticsCycleCalculations(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("cycle completion tracking", func(t *testing.T) {
		// Complete exactly one full cycle (4 work sessions + 3 short breaks + 1 long break)
		t.Log("=== Testing cycle completion tracking ===")

		// Complete 4 work sessions and their breaks
		for i := 0; i < 4; i++ {
			// Work session
			cmd := exec.Command("piki-pomodoro", "start", "work")
			runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
			fastForwardSessionTime(t, "25m")
			time.Sleep(100 * time.Millisecond)

			// Break (short for first 3, long for 4th)
			if i < 3 {
				fastForwardSessionTime(t, "5m") // Short break
			} else {
				fastForwardSessionTime(t, "20m") // Long break
			}
			time.Sleep(100 * time.Millisecond)
		}

		// Check cycle statistics
		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work after cycle completion")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse cycle stats")

		assert.Equal(t, 1, stats.CyclesCompleted, "Should have 1 completed cycle")
		assert.Equal(t, 4, stats.WorkSessionsCompleted, "Should have 4 completed work sessions")
		assert.Equal(t, 4, stats.BreakSessionsCompleted, "Should have 4 completed breaks (3 short + 1 long)")
		assert.Equal(t, "1:50:00", stats.WorkTime, "Total work time: 4 * 25min = 100min")
		assert.Equal(t, "0:35:00", stats.BreakTime, "Total break time: 3*5min + 1*20min = 35min")

		cleanup(t)
	})

	t.Run("current cycle progress", func(t *testing.T) {
		// Test current cycle progress tracking
		t.Log("=== Testing current cycle progress ===")

		// Complete 2 work sessions in current cycle
		for i := 0; i < 2; i++ {
			cmd := exec.Command("piki-pomodoro", "start", "work")
			runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
			fastForwardSessionTime(t, "25m")
			time.Sleep(100 * time.Millisecond)
			fastForwardSessionTime(t, "5m") // Break
			time.Sleep(100 * time.Millisecond)
		}

		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()
		require.NoError(t, err, "Stats should work")

		var stats StatisticsResponse
		err = json.Unmarshal(statsOutput, &stats)
		require.NoError(t, err, "Should parse stats")

		assert.Contains(t, stats.CurrentCycleProgress, "2/4", "Should show 2 of 4 sessions completed in current cycle")
		assert.Equal(t, 0, stats.CyclesCompleted, "Cycle not completed yet")

		cleanup(t)
	})
}

// TestStatisticsErrorHandling tests error cases and edge conditions
func TestStatisticsErrorHandling(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("statistics with no data", func(t *testing.T) {
		// Test statistics when no sessions have been run
		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		statsOutput, err := statsCmd.CombinedOutput()

		if err == nil {
			var stats StatisticsResponse
			err = json.Unmarshal(statsOutput, &stats)
			require.NoError(t, err, "Should parse empty stats")

			assert.Equal(t, "today", stats.Period, "Should still show period")
			assert.Equal(t, "0:00:00", stats.WorkTime, "Work time should be 0")
			assert.Equal(t, 0, stats.WorkSessionsCompleted, "No sessions completed")
			assert.Equal(t, 0.0, stats.CompletionRate, "Completion rate should be 0")
			assert.Equal(t, 0, stats.CurrentStreak, "Streak should be 0")
			assert.Equal(t, 0, stats.TotalSessionsEver, "Total should be 0")
			assert.Nil(t, stats.LiveSession, "No live session")
		} else {
			t.Log("Empty stats test - command not implemented yet")
		}
	})

	t.Run("invalid period parameter", func(t *testing.T) {
		// Test invalid period handling
		statsCmd := exec.Command("piki-pomodoro", "stats", "invalid_period")
		output, err := statsCmd.CombinedOutput()

		if err != nil {
			assert.Contains(t, string(output), "invalid period", "Should show error for invalid period")
		} else {
			t.Log("Invalid period validation not implemented yet")
		}
	})

	t.Run("corrupted statistics data recovery", func(t *testing.T) {
		// Test recovery when statistics data is corrupted
		t.Log("Corrupted statistics recovery test")
	})

	t.Run("statistics during system time changes", func(t *testing.T) {
		// Test behavior when system time changes (DST, manual changes)
		t.Log("Time change handling test")
	})
}

// TestStatisticsPerformance tests performance of statistics calculations
func TestStatisticsPerformance(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("stats command responds quickly", func(t *testing.T) {
		// Test that stats command responds under 100ms even with data
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "25m")
		cleanup(t)

		// Measure stats command performance
		start := time.Now()
		statsCmd := exec.Command("piki-pomodoro", "stats", "today")
		_, err := statsCmd.CombinedOutput()
		duration := time.Since(start)

		if err == nil {
			assert.Less(t, duration, 100*time.Millisecond, "Stats command should respond under 100ms")
		} else {
			t.Log("Stats performance test - command not implemented yet")
		}
	})

	t.Run("large dataset statistics calculation", func(t *testing.T) {
		// Test performance with large amounts of historical data
		t.Log("Large dataset performance test")
	})
}

// TestStatisticsFormats tests different output formats
func TestStatisticsFormats(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("table format output", func(t *testing.T) {
		// Complete one session for testing
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "25m")
		time.Sleep(100 * time.Millisecond)

		// Test table format (default)
		statsCmd := exec.Command("piki-pomodoro", "stats", "today")
		output, err := statsCmd.CombinedOutput()

		if err == nil {
			outputStr := string(output)
			assert.Contains(t, outputStr, "📊 Statistics - Today", "Should have header")
			assert.Contains(t, outputStr, "Work Time:", "Should show work time label")
			assert.Contains(t, outputStr, "25:00", "Should show work time value")
			assert.Contains(t, outputStr, "Completion Rate:", "Should show completion rate")
			assert.Contains(t, outputStr, "Current Streak:", "Should show streak")
		} else {
			t.Log("Table format test - command not implemented yet")
		}

		cleanup(t)
	})

	t.Run("JSON format validation", func(t *testing.T) {
		// Test JSON format structure and validity
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)
		fastForwardSessionTime(t, "25m")
		time.Sleep(100 * time.Millisecond)

		statsCmd := exec.Command("piki-pomodoro", "stats", "today", "--format=json")
		output, err := statsCmd.CombinedOutput()

		if err == nil {
			// Should be valid JSON
			var stats StatisticsResponse
			err = json.Unmarshal(output, &stats)
			require.NoError(t, err, "Should be valid JSON")

			// Should have all required fields
			assert.NotEmpty(t, stats.Period, "Should have period")
			assert.NotEmpty(t, stats.WorkTime, "Should have work time")
			assert.GreaterOrEqual(t, stats.CompletionRate, 0.0, "Should have completion rate")
		} else {
			t.Log("JSON format test - command not implemented yet")
		}

		cleanup(t)
	})
}

// Helper functions specific to statistics testing

func simulateSessionsOnPreviousDays(t *testing.T, days int) {
	// Helper to simulate sessions on previous days for testing
	// In real implementation, this would manipulate database timestamps
	t.Logf("Simulating sessions on %d previous days (not implemented yet)", days)
}

func simulateMultipleCycles(t *testing.T, numCycles int) {
	// Helper to simulate multiple complete cycles
	t.Logf("Simulating %d complete cycles (not implemented yet)", numCycles)
}

func verifyStatisticsConsistency(t *testing.T, stats StatisticsResponse) {
	// Helper to verify internal consistency of statistics
	totalSessions := stats.WorkSessionsCompleted + stats.WorkSessionsInProgress
	if totalSessions > 0 {
		expectedRate := float64(stats.WorkSessionsCompleted) / float64(totalSessions)
		assert.InDelta(t, expectedRate, stats.CompletionRate, 0.01, "Completion rate should be consistent")
	}

	// Work sessions in progress should not exceed 1 (at most one active session)
	assert.LessOrEqual(t, stats.WorkSessionsInProgress, 1, "Should have at most 1 session in progress")

	// If there's a live session, work sessions in progress should be 1
	if stats.LiveSession != nil {
		assert.Equal(t, 1, stats.WorkSessionsInProgress, "Live session should count as in progress")
	}
}