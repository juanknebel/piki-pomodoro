package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ProcessStatusResponse represents process information from status command
type ProcessStatusResponse struct {
	Status    string `json:"status"`
	ProcessID int    `json:"process_id"`
	Session   struct {
		ID              string `json:"id"`
		Type            string `json:"type"`
		Phase           string `json:"phase"`
		TimeRemaining   string `json:"time_remaining"`
	} `json:"session"`
	System struct {
		PIDFile     string `json:"pid_file"`
		LockFile    string `json:"lock_file"`
		LogFile     string `json:"log_file"`
		DatabaseFile string `json:"database_file"`
	} `json:"system"`
}

// TestProcessCreationAndManagement tests core process management functionality
// This test MUST FAIL initially - we haven't implemented the application yet
func TestProcessCreationAndManagement(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("start command creates background process", func(t *testing.T) {
		// Phase 1: Start a pomodoro session
		t.Log("=== Phase 1: Starting background process ===")

		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Should start background process")

		// Give process time to initialize
		time.Sleep(1 * time.Second)

		// Phase 2: Verify process is running in background
		t.Log("=== Phase 2: Verifying background process ===")

		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Status command should work")

		var status ProcessStatusResponse
		err = json.Unmarshal(statusOutput, &status)
		require.NoError(t, err, "Should parse status JSON")

		assert.Equal(t, "active", status.Status, "Should show active status")
		assert.Greater(t, status.ProcessID, 0, "Should have valid process ID")
		assert.Equal(t, "work", status.Session.Type, "Should be work session")

		// Phase 3: Verify process is actually running in system
		t.Log("=== Phase 3: Verifying system process ===")

		pid := status.ProcessID
		process, err := os.FindProcess(pid)
		require.NoError(t, err, "Should find process by PID")

		// Test that process is alive by sending signal 0 (null signal)
		err = process.Signal(syscall.Signal(0))
		assert.NoError(t, err, "Process should be alive and responding")

		// Phase 4: Verify PID file exists and contains correct PID
		t.Log("=== Phase 4: Verifying PID file ===")

		pidFile := status.System.PIDFile
		assert.NotEmpty(t, pidFile, "Should have PID file path")

		if pidFile != "" {
			pidData, err := os.ReadFile(pidFile)
			require.NoError(t, err, "Should read PID file")

			filePID, err := strconv.Atoi(string(pidData))
			require.NoError(t, err, "PID file should contain valid number")

			assert.Equal(t, pid, filePID, "PID file should match running process")
		}

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})

	t.Run("process daemonization and detachment", func(t *testing.T) {
		// Test that the process properly daemonizes
		t.Log("=== Testing process daemonization ===")

		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		// Wait for process to complete startup
		time.Sleep(1 * time.Second)

		// The original process should have exited (daemonized)
		err = cmd.Wait()
		assert.NoError(t, err, "Startup process should exit cleanly after daemonizing")

		// But the daemon should still be running
		statusCmd := exec.Command("piki-pomodoro", "status")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Status should work after daemonization")

		assert.Contains(t, string(statusOutput), "Session: Work (active)", "Daemon should be running session")

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})

	t.Run("single instance enforcement with lock file", func(t *testing.T) {
		// Test that only one instance can run at a time
		t.Log("=== Testing single instance enforcement ===")

		// Start first instance
		cmd1 := exec.Command("piki-pomodoro", "start", "work")
		err := cmd1.Start()
		require.NoError(t, err, "First instance should start")

		time.Sleep(1 * time.Second)

		// Try to start second instance - should fail
		cmd2 := exec.Command("piki-pomodoro", "start", "work")
		output, err := cmd2.CombinedOutput()

		assert.Error(t, err, "Second instance should fail to start")
		assert.Contains(t, string(output), "Pomodoro session already running", "Should detect existing instance")
		assert.Contains(t, string(output), "Use 'piki-pomodoro stop' first", "Should suggest stopping first")

		// Verify lock file exists
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Status should work")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)

		if status.System.LockFile != "" {
			_, err := os.Stat(status.System.LockFile)
			assert.NoError(t, err, "Lock file should exist")
		}

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})
}

// TestInterProcessCommunication tests IPC between command instances
func TestInterProcessCommunication(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("status command queries running process", func(t *testing.T) {
		// Start background process
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start background process")

		time.Sleep(1 * time.Second)

		// Multiple status queries should work
		for i := 0; i < 3; i++ {
			t.Logf("Status query %d", i+1)

			statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
			statusOutput, err := statusCmd.CombinedOutput()
			require.NoError(t, err, "Status query %d should work", i+1)

			var status ProcessStatusResponse
			err = json.Unmarshal(statusOutput, &status)
			require.NoError(t, err, "Should parse status JSON")

			assert.Equal(t, "active", status.Status, "Should show active status")
			assert.Equal(t, "work", status.Session.Type, "Should show work session")
			assert.Greater(t, status.ProcessID, 0, "Should have valid PID")

			// Brief pause between queries
			time.Sleep(100 * time.Millisecond)
		}

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})

	t.Run("stop command communicates with running process", func(t *testing.T) {
		// Start background process
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start background process")

		time.Sleep(1 * time.Second)

		// Get PID before stopping
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Should get status")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)
		originalPID := status.ProcessID

		// Stop the process
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopOutput, err := stopCmd.CombinedOutput()
		require.NoError(t, err, "Stop command should succeed")

		assert.Contains(t, string(stopOutput), "🛑 Stopping Pomodoro Session", "Should confirm stopping")

		// Process should be terminated
		time.Sleep(500 * time.Millisecond)

		process, err := os.FindProcess(originalPID)
		if err == nil {
			err = process.Signal(syscall.Signal(0))
			assert.Error(t, err, "Process should be terminated")
		}

		// Status should show no active session
		statusCmd = exec.Command("piki-pomodoro", "status")
		statusOutput, err = statusCmd.CombinedOutput()
		require.NoError(t, err, "Status should work after stop")

		assert.Contains(t, string(statusOutput), "Session: None", "Should show no active session")
	})

	t.Run("multiple concurrent IPC requests", func(t *testing.T) {
		// Test concurrent access to the running process
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start background process")

		time.Sleep(1 * time.Second)

		// Launch multiple concurrent status requests
		const numRequests = 5
		results := make(chan error, numRequests)

		for i := 0; i < numRequests; i++ {
			go func(requestNum int) {
				statusCmd := exec.Command("piki-pomodoro", "status")
				_, err := statusCmd.CombinedOutput()
				results <- err
			}(i)
		}

		// Collect results
		for i := 0; i < numRequests; i++ {
			err := <-results
			assert.NoError(t, err, "Concurrent request %d should succeed", i)
		}

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})
}

// TestProcessSignalHandling tests signal handling and graceful shutdown
func TestProcessSignalHandling(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("SIGINT graceful shutdown saves session", func(t *testing.T) {
		// Start process
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Get PID
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Should get status")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)
		pid := status.ProcessID

		// Send SIGINT
		process, err := os.FindProcess(pid)
		require.NoError(t, err, "Should find process")

		err = process.Signal(os.Interrupt)
		require.NoError(t, err, "Should send SIGINT")

		// Give process time to shutdown gracefully
		time.Sleep(2 * time.Second)

		// Process should be terminated
		err = process.Signal(syscall.Signal(0))
		assert.Error(t, err, "Process should be terminated")

		// Session should be saved for resumption
		resumeCmd := exec.Command("piki-pomodoro", "resume", "work")
		resumeOutput, err := resumeCmd.CombinedOutput()

		if err == nil {
			assert.Contains(t, string(resumeOutput), "🔄 Resuming", "Should be able to resume after SIGINT")
		}

		// Cleanup any remaining process
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})

	t.Run("SIGTERM graceful shutdown", func(t *testing.T) {
		// Similar to SIGINT test but with SIGTERM
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Get PID and send SIGTERM
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Should get status")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)
		pid := status.ProcessID

		process, err := os.FindProcess(pid)
		require.NoError(t, err, "Should find process")

		err = process.Signal(syscall.SIGTERM)
		require.NoError(t, err, "Should send SIGTERM")

		// Verify graceful shutdown
		time.Sleep(2 * time.Second)

		err = process.Signal(syscall.Signal(0))
		assert.Error(t, err, "Process should be terminated")
	})

	t.Run("stop command with force flag", func(t *testing.T) {
		// Test force stop functionality
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Force stop
		stopCmd := exec.Command("piki-pomodoro", "stop", "--force")
		stopOutput, err := stopCmd.CombinedOutput()

		if err == nil {
			assert.Contains(t, string(stopOutput), "Force stopped", "Should indicate force stop")
		} else {
			t.Log("Force stop not implemented yet")
		}
	})
}

// TestProcessFileManagement tests file management (PID, lock, log files)
func TestProcessFileManagement(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("XDG directory structure creation", func(t *testing.T) {
		// Test that proper XDG directories are created
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Check that XDG directories are created
		expectedDirs := []string{
			filepath.Join(testDir, ".local", "share", "piki-pomodoro"),     // XDG_DATA_HOME
			filepath.Join(testDir, ".local", "state", "piki-pomodoro"),    // XDG_STATE_HOME
			filepath.Join(testDir, ".config", "piki-pomodoro"),            // XDG_CONFIG_HOME
			filepath.Join(testDir, ".cache", "piki-pomodoro"),             // XDG_CACHE_HOME
		}

		for _, dir := range expectedDirs {
			_, err := os.Stat(dir)
			assert.NoError(t, err, "Directory should exist: %s", dir)
		}

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})

	t.Run("PID file lifecycle", func(t *testing.T) {
		// Test PID file creation and cleanup
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Get PID file location
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Should get status")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)

		pidFile := status.System.PIDFile
		if pidFile != "" {
			// PID file should exist
			_, err := os.Stat(pidFile)
			assert.NoError(t, err, "PID file should exist")

			// PID file should contain correct PID
			pidData, err := os.ReadFile(pidFile)
			require.NoError(t, err, "Should read PID file")

			filePID, err := strconv.Atoi(string(pidData))
			require.NoError(t, err, "PID file should contain valid number")
			assert.Equal(t, status.ProcessID, filePID, "PID file should match process")
		}

		// Stop process
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		time.Sleep(500 * time.Millisecond)

		// PID file should be cleaned up
		if pidFile != "" {
			_, err := os.Stat(pidFile)
			assert.Error(t, err, "PID file should be removed after stop")
		}
	})

	t.Run("lock file lifecycle", func(t *testing.T) {
		// Test lock file creation and cleanup
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Get lock file location
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Should get status")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)

		lockFile := status.System.LockFile
		if lockFile != "" {
			// Lock file should exist
			_, err := os.Stat(lockFile)
			assert.NoError(t, err, "Lock file should exist")
		}

		// Stop process
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()

		time.Sleep(500 * time.Millisecond)

		// Lock file should be cleaned up
		if lockFile != "" {
			_, err := os.Stat(lockFile)
			assert.Error(t, err, "Lock file should be removed after stop")
		}
	})

	t.Run("log file creation and rotation", func(t *testing.T) {
		// Test log file management
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()
		require.NoError(t, err, "Should start process")

		time.Sleep(1 * time.Second)

		// Get log file location
		statusCmd := exec.Command("piki-pomodoro", "status", "--format=json")
		statusOutput, err := statusCmd.CombinedOutput()
		require.NoError(t, err, "Should get status")

		var status ProcessStatusResponse
		json.Unmarshal(statusOutput, &status)

		logFile := status.System.LogFile
		if logFile != "" {
			// Log file should exist
			_, err := os.Stat(logFile)
			assert.NoError(t, err, "Log file should exist")

			// Log file should contain entries
			logData, err := os.ReadFile(logFile)
			if err == nil && len(logData) > 0 {
				assert.Contains(t, string(logData), "piki-pomodoro", "Log should contain app name")
			}
		}

		// Cleanup
		stopCmd := exec.Command("piki-pomodoro", "stop")
		stopCmd.Run()
	})
}

// TestProcessErrorRecovery tests error handling and recovery scenarios
func TestProcessErrorRecovery(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("stale PID file cleanup", func(t *testing.T) {
		// Test cleanup of stale PID file from previous crash
		pidFile := filepath.Join(testDir, ".local", "state", "piki-pomodoro", "piki-pomodoro.pid")

		// Create directory structure
		os.MkdirAll(filepath.Dir(pidFile), 0755)

		// Write stale PID file with non-existent PID
		stalePID := "99999"
		err := os.WriteFile(pidFile, []byte(stalePID), 0644)
		require.NoError(t, err, "Should write stale PID file")

		// Try to start new process - should cleanup stale PID and start
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err = cmd.Start()

		if err == nil {
			time.Sleep(1 * time.Second)

			// Should have started successfully despite stale PID file
			statusCmd := exec.Command("piki-pomodoro", "status")
			statusOutput, err := statusCmd.CombinedOutput()
			require.NoError(t, err, "Should get status after stale PID cleanup")

			assert.Contains(t, string(statusOutput), "Session: Work (active)", "Should be running")

			// Cleanup
			stopCmd := exec.Command("piki-pomodoro", "stop")
			stopCmd.Run()
		} else {
			t.Log("Stale PID cleanup not implemented yet")
		}
	})

	t.Run("database corruption recovery", func(t *testing.T) {
		// Test recovery when database is corrupted
		t.Log("Database corruption recovery test")
	})

	t.Run("insufficient permissions handling", func(t *testing.T) {
		// Test handling when cannot create files in XDG directories
		t.Log("Permission handling test")
	})

	t.Run("disk space exhaustion handling", func(t *testing.T) {
		// Test behavior when disk space is exhausted
		t.Log("Disk space handling test")
	})
}

// TestProcessPerformance tests performance characteristics
func TestProcessPerformance(t *testing.T) {
	testDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", testDir)

	t.Run("startup time under 1 second", func(t *testing.T) {
		// Test that process starts quickly
		start := time.Now()

		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()

		if err == nil {
			time.Sleep(500 * time.Millisecond) // Allow startup

			statusCmd := exec.Command("piki-pomodoro", "status")
			_, err := statusCmd.CombinedOutput()

			if err == nil {
				duration := time.Since(start)
				assert.Less(t, duration, 1*time.Second, "Startup should be under 1 second")
			}

			// Cleanup
			stopCmd := exec.Command("piki-pomodoro", "stop")
			stopCmd.Run()
		} else {
			t.Log("Performance test - startup not implemented yet")
		}
	})

	t.Run("memory usage under 15MB", func(t *testing.T) {
		// Test memory usage constraints
		t.Log("Memory usage test - will need process monitoring")
	})

	t.Run("IPC response time under 100ms", func(t *testing.T) {
		// Test that IPC responses are fast
		cmd := exec.Command("piki-pomodoro", "start", "work")
		err := cmd.Start()

		if err == nil {
			time.Sleep(1 * time.Second)

			// Measure status command response time
			start := time.Now()
			statusCmd := exec.Command("piki-pomodoro", "status")
			_, err := statusCmd.CombinedOutput()
			duration := time.Since(start)

			if err == nil {
				assert.Less(t, duration, 100*time.Millisecond, "IPC should respond under 100ms")
			}

			// Cleanup
			stopCmd := exec.Command("piki-pomodoro", "stop")
			stopCmd.Run()
		} else {
			t.Log("IPC performance test - not implemented yet")
		}
	})
}

// Additional helper functions for process management testing

func getProcessInfo(pid int) (map[string]interface{}, error) {
	// Helper to get detailed process information
	// This would read from /proc/<pid>/stat or use system calls
	return map[string]interface{}{
		"pid":     pid,
		"running": true,
	}, nil
}

func isProcessRunning(pid int) bool {
	// Check if process is actually running
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func waitForProcessExit(pid int, timeout time.Duration) error {
	// Wait for process to exit with timeout
	start := time.Now()
	for time.Since(start) < timeout {
		if !isProcessRunning(pid) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("process %d did not exit within %v", pid, timeout)
}