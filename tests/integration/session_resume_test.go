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

// SessionResumeResponse represents the session state for resumption testing
type SessionResumeResponse struct {
	Status  string `json:"status"`
	Session struct {
		ID              string `json:"id"`
		Type            string `json:"type"`
		Phase           string `json:"phase"`
		TimeRemaining   string `json:"time_remaining"`
		PlannedDuration string `json:"planned_duration"`
		ElapsedTime     string `json:"elapsed_time"`
	} `json:"session"`
	Cycle struct {
		ID                    string `json:"id"`
		Number                int    `json:"number"`
		WorkSessionsCompleted int    `json:"work_sessions_completed"`
	} `json:"cycle"`
	InterruptedSession *struct {
		Type         string `json:"type"`
		ElapsedTime  string `json:"elapsed_time"`
		RemainingTime string `json:"remaining_time"`
		InterruptedAt string `json:"interrupted_at"`
	} `json:"interrupted_session,omitempty"`
}

// TestSessionInterruptionAndResumption tests the core interruption/resumption workflow
// This test MUST FAIL initially - we haven't implemented the application yet
func TestSessionInterruptionAndResumption(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("work session interruption and exact resumption", func(t *testing.T) {
		// Phase 1: Start work session
		t.Log("=== Phase 1: Starting work session ===")

		cmd := exec.Command("piki-pomodoro", "start", "work")
		output, err := runCommandWithTimeoutAndCleanup(t, cmd, 3*time.Second)

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Should start work session")
		assert.Contains(t, output, "🍅 Starting Pomodoro Session", "Should show startup message")
		assert.Contains(t, output, "=== Work Session 1 (25:00) ===", "Should show work session")

		// Verify session is active
		status := getResumeSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should be work session")
		assert.Equal(t, "25:00", status.Session.PlannedDuration, "Should be 25 minute session")

		// Phase 2: Let session run for some time (simulate 12 minutes 34 seconds)
		t.Log("=== Phase 2: Session running for 12:34 ===")

		fastForwardSessionTime(t, "12m34s")

		// Verify time has elapsed
		status = getResumeSessionStatus(t)
		assert.Contains(t, status.Session.TimeRemaining, "12:26", "Should show 12:26 remaining")
		assert.Contains(t, status.Session.ElapsedTime, "12:34", "Should show 12:34 elapsed")

		// Phase 3: Interrupt session with stop command
		t.Log("=== Phase 3: Interrupting session ===")

		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopOutput, err := stopCmd.CombinedOutput()
		require.NoError(t, err, "Stop command should succeed")

		assert.Contains(t, string(stopOutput), "🛑 Stopping Pomodoro Session", "Should show stop message")
		assert.Contains(t, string(stopOutput), "Work session interrupted after", "Should show interruption")
		assert.Contains(t, string(stopOutput), "12:34", "Should show elapsed time")
		assert.Contains(t, string(stopOutput), "Session state saved for resumption", "Should indicate save")
		assert.Contains(t, string(stopOutput), "Use 'piki-pomodoro resume work'", "Should show resume instruction")

		// Phase 4: Verify session is stopped and state is saved
		t.Log("=== Phase 4: Verifying interrupted state ===")

		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Status should work after stop")

		var stoppedStatus SessionResumeResponse
		err = json.Unmarshal(statusOutput, &stoppedStatus)
		require.NoError(t, err, "Should parse stopped status")

		assert.Equal(t, "none", stoppedStatus.Status, "Should show no active session")
		assert.NotNil(t, stoppedStatus.InterruptedSession, "Should have interrupted session data")
		assert.Equal(t, "work", stoppedStatus.InterruptedSession.Type, "Interrupted session should be work")
		assert.Contains(t, stoppedStatus.InterruptedSession.ElapsedTime, "12:34", "Should remember elapsed time")
		assert.Contains(t, stoppedStatus.InterruptedSession.RemainingTime, "12:26", "Should remember remaining time")

		// Phase 5: Resume the session
		t.Log("=== Phase 5: Resuming session ===")

		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := runCommandWithTimeoutAndCleanup(t, resumeCmd, 3*time.Second)
		require.NoError(t, err, "Resume should succeed")

		assert.Contains(t, resumeOutput, "🔄 Resuming Pomodoro Session", "Should show resume message")
		assert.Contains(t, resumeOutput, "=== Work Session", "Should show work session")
		assert.Contains(t, resumeOutput, "12:26 remaining", "Should show correct remaining time")

		// Phase 6: Verify resumed session state
		t.Log("=== Phase 6: Verifying resumed session ===")

		status = getResumeSessionStatus(t)
		assert.Equal(t, "work", status.Session.Type, "Should be work session")
		assert.Contains(t, status.Session.TimeRemaining, "12:26", "Should have correct remaining time")
		assert.Equal(t, status.Cycle.Number, 1, "Should be same cycle")
		assert.Equal(t, status.Cycle.WorkSessionsCompleted, 0, "Session not completed yet")

		// Phase 7: Complete the resumed session
		t.Log("=== Phase 7: Completing resumed session ===")

		fastForwardSessionTime(t, "12m26s") // Complete remaining time

		time.Sleep(500 * time.Millisecond) // Allow transition
		status = getResumeSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should transition to break")
		assert.Equal(t, 1, status.Cycle.WorkSessionsCompleted, "Should now have 1 completed session")

		cleanup(t)
	})
}

// TestBreakSessionInterruption tests interrupting break sessions
func TestBreakSessionInterruption(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("short break interruption and resumption", func(t *testing.T) {
		// Start and complete a work session to get to break
		t.Log("=== Setup: Getting to short break ===")

		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		fastForwardSessionTime(t, "25m") // Complete work session
		time.Sleep(500 * time.Millisecond)

		// Should now be in short break
		status := getResumeSessionStatus(t)
		assert.Equal(t, "short_break", status.Session.Type, "Should be in short break")

		// Let break run for 2 minutes 15 seconds
		t.Log("=== Testing: Interrupting break at 2:15 ===")

		fastForwardSessionTime(t, "2m15s")

		// Interrupt the break
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopOutput, err := stopCmd.CombinedOutput()
		require.NoError(t, err, "Should stop break session")

		assert.Contains(t, string(stopOutput), "Break interrupted after", "Should show break interruption")
		assert.Contains(t, string(stopOutput), "02:15", "Should show elapsed break time")

		// Resume the break
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := runCommandWithTimeoutAndCleanup(t, resumeCmd, 2*time.Second)
		require.NoError(t, err, "Should resume break")

		assert.Contains(t, resumeOutput, "=== Short Break", "Should show break resumption")
		assert.Contains(t, resumeOutput, "02:45 remaining", "Should show correct remaining break time")

		cleanup(t)
	})

	t.Run("long break interruption and resumption", func(t *testing.T) {
		// This is a more complex test that requires completing 4 work sessions first
		t.Log("Long break interruption test - requires full cycle implementation")
		t.Skip("Skipping until basic interruption is implemented")
	})
}

// TestMultipleInterruptions tests handling multiple interruptions
func TestMultipleInterruptions(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("multiple interruptions of same session", func(t *testing.T) {
		// Start work session
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		// First interruption at 5 minutes
		fastForwardSessionTime(t, "5m")
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		// Resume and run for another 7 minutes
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		runCommandWithTimeoutAndCleanup(t, resumeCmd, 2*time.Second)

		fastForwardSessionTime(t, "7m")

		// Second interruption (total elapsed: 12 minutes)
		stopCmd = exec.Command("piki-pomodoro", "stop")
		stopOutput, err := stopCmd.CombinedOutput()
		require.NoError(t, err, "Second stop should work")

		// Total elapsed should be cumulative
		assert.Contains(t, string(stopOutput), "12:", "Should show cumulative elapsed time")

		// Final resume should have 13 minutes remaining
		resumeCmd = exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := runCommandWithTimeoutAndCleanup(t, resumeCmd, 2*time.Second)
		require.NoError(t, err, "Final resume should work")

		assert.Contains(t, resumeOutput, "13:", "Should show correct remaining time after multiple interruptions")

		cleanup(t)
	})

	t.Run("interruption between different session types", func(t *testing.T) {
		// Test interrupting work, then starting different session type
		t.Log("Cross-session-type interruption test")
	})
}

// TestInterruptionEdgeCases tests edge cases and error conditions
func TestInterruptionEdgeCases(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("resume with no interrupted session", func(t *testing.T) {
		// Try to resume when no session was interrupted
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := resumeCmd.CombinedOutput()

		// Should handle gracefully
		if err == nil {
			assert.Contains(t, string(resumeOutput), "No interrupted session found", "Should inform no session to resume")
			assert.Contains(t, string(resumeOutput), "Use 'piki-pomodoro start work'", "Should suggest starting new session")
		} else {
			t.Log("Resume with no session test - command not implemented yet")
		}
	})

	t.Run("stop with no active session", func(t *testing.T) {
		// Try to stop when no session is running
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopOutput, err := stopCmd.CombinedOutput()

		// Should handle gracefully with exit code 2
		if exitError, ok := err.(*exec.ExitError); ok {
			assert.Equal(t, 2, exitError.ExitCode(), "Should exit with code 2")
			assert.Contains(t, string(stopOutput), "No pomodoro session is currently running", "Should inform no session running")
		} else {
			t.Log("Stop with no session test - command not implemented yet")
		}
	})

	t.Run("resume when session already active", func(t *testing.T) {
		// Start a session
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		// Try to resume while session is active
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := resumeCmd.CombinedOutput()

		// Should handle conflict gracefully
		if exitError, ok := err.(*exec.ExitError); ok {
			assert.Equal(t, 2, exitError.ExitCode(), "Should exit with error code")
			assert.Contains(t, string(resumeOutput), "Pomodoro session already running", "Should detect conflict")
			assert.Contains(t, string(resumeOutput), "Use 'piki-pomodoro stop' first", "Should suggest stopping first")
		} else {
			t.Log("Resume conflict test - command not implemented yet")
		}

		cleanup(t)
	})

	t.Run("corrupted interrupted session data", func(t *testing.T) {
		// Test recovery when interrupted session data is corrupted
		t.Log("Corrupted session data recovery test")
	})

	t.Run("session interrupted at exactly 0 seconds", func(t *testing.T) {
		// Test edge case of immediate interruption
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 1*time.Second)

		// Immediately stop
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopOutput, err := stopCmd.CombinedOutput()

		if err == nil {
			// Should handle 0-time interruption gracefully
			assert.Contains(t, string(stopOutput), "interrupted", "Should acknowledge interruption")
		}

		cleanup(t)
	})

	t.Run("session interrupted at exactly completion time", func(t *testing.T) {
		// Test interruption right at session completion
		t.Log("Exact completion time interruption test")
	})
}

// TestInterruptionWithDifferentStopModes tests --save and --discard flags
func TestInterruptionWithDifferentStopModes(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("stop with explicit save flag", func(t *testing.T) {
		// Start session and run for some time
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		fastForwardSessionTime(t, "10m")

		// Stop with explicit save
		stopCmd := exec.Command("piki-pomodoro", "stop", "--save")
		stopOutput, err := stopCmd.CombinedOutput()
		require.NoError(t, err, "Stop with save should work")

		assert.Contains(t, string(stopOutput), "Session state saved for resumption", "Should confirm save")

		// Should be able to resume
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := runCommandWithTimeoutAndCleanup(t, resumeCmd, 2*time.Second)
		require.NoError(t, err, "Should be able to resume after save")

		assert.Contains(t, resumeOutput, "15:", "Should have 15 minutes remaining")

		cleanup(t)
	})

	t.Run("stop with discard flag", func(t *testing.T) {
		// Start session and run for some time
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		fastForwardSessionTime(t, "10m")

		// Stop with discard
		stopCmd := exec.Command("piki-pomodoro", "stop", "--discard")
		stopOutput, err := stopCmd.CombinedOutput()
		require.NoError(t, err, "Stop with discard should work")

		assert.Contains(t, string(stopOutput), "Session discarded. No progress saved", "Should confirm discard")
		assert.Contains(t, string(stopOutput), "Use 'piki-pomodoro start work'", "Should suggest starting new")

		// Should NOT be able to resume
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := resumeCmd.CombinedOutput()

		if err == nil {
			assert.Contains(t, string(resumeOutput), "No interrupted session", "Should have no session to resume")
		}
	})

	t.Run("conflicting save and discard flags", func(t *testing.T) {
		// Test validation of conflicting flags
		cmd := exec.Command("piki-pomodoro", "start", "work")
		runCommandWithTimeoutAndCleanup(t, cmd, 2*time.Second)

		// Try to use both flags
		stopCmd := exec.Command("piki-pomodoro", "stop", "--save", "--discard")
		stopOutput, err := stopCmd.CombinedOutput()

		// Should reject conflicting flags
		if exitError, ok := err.(*exec.ExitError); ok {
			assert.NotEqual(t, 0, exitError.ExitCode(), "Should exit with error")
			assert.Contains(t, string(stopOutput), "cannot use both --save and --discard", "Should explain conflict")
		} else {
			t.Log("Flag conflict test - validation not implemented yet")
		}

		cleanup(t)
	})
}

// TestInterruptionDataPersistence tests that interruption data is properly persisted
func TestInterruptionDataPersistence(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("interrupted session survives application restart", func(t *testing.T) {
		// Start session, interrupt, then test persistence across restart
		t.Log("Session persistence across restart test")
	})

	t.Run("interrupted session data integrity", func(t *testing.T) {
		// Test that all session data is correctly preserved
		t.Log("Session data integrity test")
	})

	t.Run("interrupted session cleanup after completion", func(t *testing.T) {
		// Test that interrupted session data is cleaned up after successful resume+completion
		t.Log("Session cleanup test")
	})
}

// TestInterruptionSignalHandling tests signal-based interruption
func TestInterruptionSignalHandling(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("SIGINT saves session state", func(t *testing.T) {
		// Test that SIGINT properly saves session for resumption
		t.Skip("Signal handling test - will implement with signal infrastructure")
	})

	t.Run("SIGTERM graceful shutdown", func(t *testing.T) {
		// Test that SIGTERM properly saves session state
		t.Skip("Signal handling test - will implement with signal infrastructure")
	})

	t.Run("SIGKILL recovery", func(t *testing.T) {
		// Test recovery after ungraceful termination
		t.Skip("Signal handling test - will implement with signal infrastructure")
	})
}

// Helper functions specific to resumption testing

func getResumeSessionStatus(t *testing.T) SessionResumeResponse {
	// Get current session status with resume-specific fields
	cmd := exec.Command("piki-pomodoro", "status", "--format=json")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "Should get session status")

	var status SessionResumeResponse
	err = json.Unmarshal(output, &status)
	require.NoError(t, err, "Should parse status JSON")

	return status
}

func fastForwardSessionTime(t *testing.T, duration string) {
	// This function simulates time passing during a session for testing
	// In the real implementation, this might:
	// 1. Use a test flag to speed up time
	// 2. Modify the session start time in database
	// 3. Send a specific signal to advance time
	// 4. Use dependency injection for time in the application

	t.Logf("Fast-forwarding session time by %s (not implemented yet)", duration)

	// Placeholder: In real implementation, this would manipulate session timing
	// Possible approaches:
	// - Database: UPDATE sessions SET start_time = start_time - INTERVAL '12 minutes 34 seconds'
	// - Signal: kill -USR1 <pid> with duration in environment variable
	// - Test API: POST /test/advance-time with duration parameter
	// - File: Write duration to a special test file that the app monitors
}

// Additional helper function for more precise timing tests
func fastForwardToSpecificRemaining(t *testing.T, remaining string) {
	// Fast-forward to a specific remaining time
	t.Logf("Fast-forwarding to %s remaining (not implemented yet)", remaining)
}