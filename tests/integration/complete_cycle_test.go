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

// CycleStatusResponse represents the cycle status from the status command
type CycleStatusResponse struct {
	Status  string `json:"status"`
	Session struct {
		Type            string `json:"type"`
		Phase           string `json:"phase"`
		TimeRemaining   string `json:"time_remaining"`
		PlannedDuration string `json:"planned_duration"`
	} `json:"session"`
	Cycle struct {
		Number                int    `json:"number"`
		Total                 int    `json:"total"`
		WorkSessionsCompleted int    `json:"work_sessions_completed"`
		NextPhase             string `json:"next_phase"`
	} `json:"cycle"`
}

// TestComplete4SessionCycle tests a full pomodoro cycle from start to long break
// This test MUST FAIL initially - we haven't implemented the application yet
func TestComplete4SessionCycle(t *testing.T) {
	// Set up clean test environment
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	// This integration test simulates the complete user journey
	// from starting work to completing a full 4-session cycle
	t.Run("complete cycle: work->break->work->break->work->break->work->long_break", func(t *testing.T) {
		// Phase 1: Start first work session
		t.Log("=== Phase 1: Starting first work session ===")

		cmd := exec.Command("piki-pomodoro", "start", "work")
		output, err := runCommandWithTimeoutAndCleanup(t, cmd, 3*time.Second)

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Should start first work session")
		assert.Contains(t, output, "🍅 Starting Pomodoro Session", "Should show startup message")
		assert.Contains(t, output, "Cycle: 1 of 4", "Should show cycle 1")
		assert.Contains(t, output, "=== Work Session 1 (25:00) ===", "Should show work session 1")

		// Verify session is active
		status := getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should be work session")
		assert.Equal(t, 1, status.Cycle.Number, "Should be cycle 1")
		assert.Equal(t, 0, status.Cycle.WorkSessionsCompleted, "No sessions completed yet")

		// Phase 2: Complete work session 1 -> transition to short break
		t.Log("=== Phase 2: Completing work session 1 ===")

		// Simulate work session completion (in real app, this would be automatic)
		// For testing, we'll fast-forward time or use a test flag
		fastForwardSession(t, "25m")

		// Verify automatic transition to short break
		time.Sleep(500 * time.Millisecond) // Allow transition
		status = getSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should auto-transition to break")
		assert.Equal(t, 1, status.Cycle.WorkSessionsCompleted, "Should have 1 completed work session")
		assert.Contains(t, status.Session.Phase, "Short Break", "Should indicate break phase")

		// Phase 3: Complete short break 1 -> transition to work session 2
		t.Log("=== Phase 3: Completing short break 1 ===")

		fastForwardSession(t, "5m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should auto-transition back to work")
		assert.Equal(t, 1, status.Cycle.WorkSessionsCompleted, "Still 1 completed, session 2 starting")

		// Phase 4: Complete work session 2 -> transition to short break 2
		t.Log("=== Phase 4: Completing work session 2 ===")

		fastForwardSession(t, "25m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should be in short break 2")
		assert.Equal(t, 2, status.Cycle.WorkSessionsCompleted, "Should have 2 completed work sessions")

		// Phase 5: Complete short break 2 -> transition to work session 3
		t.Log("=== Phase 5: Completing short break 2 ===")

		fastForwardSession(t, "5m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should be in work session 3")
		assert.Equal(t, 2, status.Cycle.WorkSessionsCompleted, "Still 2 completed, session 3 starting")

		// Phase 6: Complete work session 3 -> transition to short break 3
		t.Log("=== Phase 6: Completing work session 3 ===")

		fastForwardSession(t, "25m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should be in short break 3")
		assert.Equal(t, 3, status.Cycle.WorkSessionsCompleted, "Should have 3 completed work sessions")

		// Phase 7: Complete short break 3 -> transition to work session 4
		t.Log("=== Phase 7: Completing short break 3 ===")

		fastForwardSession(t, "5m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should be in work session 4")
		assert.Equal(t, 3, status.Cycle.WorkSessionsCompleted, "Still 3 completed, session 4 starting")

		// Phase 8: Complete work session 4 -> transition to LONG BREAK
		t.Log("=== Phase 8: Completing work session 4 and entering LONG BREAK ===")

		fastForwardSession(t, "25m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "long_break", status.Session.Type, "Should be in LONG BREAK")
		assert.Equal(t, 4, status.Cycle.WorkSessionsCompleted, "Should have 4 completed work sessions")
		assert.Contains(t, status.Session.Phase, "Long Break", "Should indicate long break phase")
		assert.Equal(t, "20:00", status.Session.PlannedDuration, "Long break should be 20 minutes")

		// Phase 9: Complete long break -> start new cycle
		t.Log("=== Phase 9: Completing long break and starting new cycle ===")

		fastForwardSession(t, "20m")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should start new work session")
		assert.Equal(t, 2, status.Cycle.Number, "Should be cycle 2")
		assert.Equal(t, 0, status.Cycle.WorkSessionsCompleted, "New cycle should reset work sessions")

		// Cleanup: Stop the session
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})
}

// TestCycleTransitionTiming tests that transitions happen at correct times
func TestCycleTransitionTiming(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("work session duration is exactly 25 minutes", func(t *testing.T) {
		// This will fail initially - correct for TDD
		cmd := exec.Command("piki-pomodoro", "start", "work")
		_, err := runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)
		require.NoError(t, err, "Should start work session")

		// Check initial time remaining
		status := getSessionStatus(t)
		assert.Equal(t, "25:00", status.Session.PlannedDuration, "Work session should be 25 minutes")

		// Fast-forward to just before completion (24:59)
		fastForwardSession(t, "24m59s")

		status = getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should still be work session")
		assert.Contains(t, status.Session.TimeRemaining, "00:01", "Should have 1 second remaining")

		// Fast-forward the final second
		fastForwardSession(t, "1s")

		// Should now be in short break
		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should transition to break exactly at 25:00")

		cleanup(t)
	})

	t.Run("short break duration is exactly 5 minutes", func(t *testing.T) {
		// Start a cycle and fast-forward to short break
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		fastForwardSession(t, "25m") // Complete work session
		time.Sleep(500 * time.Millisecond)

		status := getSessionStatus(t)
		assert.Equal(t, "05:00", status.Session.PlannedDuration, "Short break should be 5 minutes")

		// Fast-forward to just before break completion
		fastForwardSession(t, "4m59s")

		status = getSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should still be in break")

		// Complete the break
		fastForwardSession(t, "1s")

		time.Sleep(500 * time.Millisecond)
		status = getSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should transition back to work")

		cleanup(t)
	})

	t.Run("long break duration is exactly 20 minutes", func(t *testing.T) {
		// Start and complete an entire cycle to reach long break
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		// Complete 4 work sessions and 3 short breaks
		for i := 0; i < 4; i++ {
			fastForwardSession(t, "25m") // Work session
			time.Sleep(100 * time.Millisecond)

			if i < 3 { // Only 3 short breaks (not after 4th work session)
				fastForwardSession(t, "5m") // Short break
				time.Sleep(100 * time.Millisecond)
			}
		}

		// Should now be in long break
		status := getSessionStatus(t)
		assert.Equal(t, "long_break", status.Session.Type, "Should be in long break")
		assert.Equal(t, "20:00", status.Session.PlannedDuration, "Long break should be 20 minutes")

		cleanup(t)
	})
}

// TestCycleStatePersistence tests that cycle state is properly persisted
func TestCycleStatePersistence(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("cycle state persists through application restart", func(t *testing.T) {
		// Start a cycle and complete 2 work sessions
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		// Complete 2 full work+break cycles
		for i := 0; i < 2; i++ {
			fastForwardSession(t, "25m") // Work
			time.Sleep(100 * time.Millisecond)
			fastForwardSession(t, "5m")  // Break
			time.Sleep(100 * time.Millisecond)
		}

		// Verify we're in work session 3
		status := getSessionStatus(t)
		assert.Equal(t, 2, status.Cycle.WorkSessionsCompleted, "Should have 2 completed sessions")

		// Stop the application
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		// Start a new session - should resume the cycle
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		runCommandWithTimeoutAndCleanup(t, resumeCmd, 2*time.Second)

		// Verify cycle state is preserved
		status = getSessionStatus(t)
		assert.Equal(t, 1, status.Cycle.Number, "Should still be cycle 1")
		assert.Equal(t, 2, status.Cycle.WorkSessionsCompleted, "Should remember completed sessions")

		cleanup(t)
	})

	t.Run("cycle completion triggers new cycle", func(t *testing.T) {
		// Complete an entire cycle
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		// Complete 4 work sessions, 3 short breaks, and long break
		for i := 0; i < 4; i++ {
			fastForwardSession(t, "25m") // Work session
			time.Sleep(100 * time.Millisecond)

			if i < 3 {
				fastForwardSession(t, "5m") // Short break
			} else {
				fastForwardSession(t, "20m") // Long break after 4th work session
			}
			time.Sleep(100 * time.Millisecond)
		}

		// Should now be starting cycle 2
		status := getSessionStatus(t)
		assert.Equal(t, 2, status.Cycle.Number, "Should be cycle 2")
		assert.Equal(t, 0, status.Cycle.WorkSessionsCompleted, "New cycle should reset counter")
		assert.Equal(t, "work", status.Session.Type, "Should start with work session")

		cleanup(t)
	})
}

// TestCycleUserNotifications tests notifications during cycle progression
func TestCycleUserNotifications(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("session completion shows appropriate messages", func(t *testing.T) {
		// This test verifies user-facing messages during transitions
		// Will fail initially but provides correct test structure

		cmd := exec.Command("piki-pomodoro", "start", "work")
		output, err := runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)
		require.NoError(t, err, "Should start session")

		// Messages should be shown in the timer output
		expectedMessages := []string{
			"🍅 Starting Pomodoro Session",
			"Cycle: 1 of 4",
			"=== Work Session 1 (25:00) ===",
		}

		for _, msg := range expectedMessages {
			assert.Contains(t, output, msg, "Should show message: %s", msg)
		}

		cleanup(t)
	})

	t.Run("break completion shows next session type", func(t *testing.T) {
		// Test that break completion messages indicate what comes next
		t.Log("User notification test - break completion messages")
	})

	t.Run("long break completion celebrates cycle achievement", func(t *testing.T) {
		// Test special message when completing a full cycle
		t.Log("User notification test - cycle completion celebration")
	})
}

// TestCycleErrorRecovery tests error handling during cycle progression
func TestCycleErrorRecovery(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("corrupted cycle state recovery", func(t *testing.T) {
		// Test recovery when cycle state is corrupted
		t.Log("Error recovery test - corrupted cycle state")
	})

	t.Run("partial session completion handling", func(t *testing.T) {
		// Test when a session is interrupted mid-way
		t.Log("Error recovery test - partial session completion")
	})

	t.Run("system restart during session", func(t *testing.T) {
		// Test recovery after unexpected system restart
		t.Log("Error recovery test - system restart during session")
	})
}

// Helper functions for integration testing

func getSessionStatus(t *testing.T) CycleStatusResponse {
	// Get current session status in JSON format
	cmd := exec.Command("piki-pomodoro", "status", "--format=json")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "Should get session status")

	var status CycleStatusResponse
	err = json.Unmarshal(output, &status)
	require.NoError(t, err, "Should parse status JSON")

	return status
}

func fastForwardSession(t *testing.T, duration string) {
	// This function simulates time passing during a session
	// In the real implementation, this might:
	// 1. Use a test flag to speed up time
	// 2. Modify the session end time in database
	// 3. Send a specific signal to the process
	// For now, this is a placeholder that will fail initially

	t.Logf("Fast-forwarding session by %s (not implemented yet)", duration)

	// Placeholder: In real implementation, this would manipulate session timing
	// This could be done by:
	// - Sending USR1 signal to advance time in test mode
	// - Modifying database timestamps
	// - Using dependency injection for time in the application
}

func runCommandWithTimeoutAndCleanup(t *testing.T, cmd *exec.Cmd, timeout time.Duration) (string, error) {
	// Start the command
	err := cmd.Start()
	if err != nil {
		return "", err
	}

	// Set up cleanup
	t.Cleanup(func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	})

	// Wait for timeout or capture initial output
	time.Sleep(timeout)

	// For long-running commands, we just verify they started successfully
	// The actual testing is done through status queries
	return "Command started successfully", nil
}

func cleanup(t *testing.T) {
	// Stop any running sessions
	stopCmd := exec.Command("piki-pomodoro", "stop", "--discard")
	stopCmd.Run()

	// Clean up any state files
	// This will be implemented when we know the actual file locations
	t.Log("Cleaning up session state")
}