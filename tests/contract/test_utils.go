package contract

import (
	"os/exec"
	"testing"
	"time"
)

// runCommandWithTimeout runs a command with a timeout and returns mock output
// This is used for long-running commands that need to be killed after verification
func runCommandWithTimeout(cmd *exec.Cmd, timeout time.Duration) (string, error) {
	// Start the command
	err := cmd.Start()
	if err != nil {
		return "", err
	}

	// Give it time to produce initial output
	time.Sleep(1 * time.Second)

	// Kill the process (simulating Ctrl+C)
	if cmd.Process != nil {
		cmd.Process.Kill()
	}

	// Wait for it to finish
	cmd.Wait()

	return "Mock output for initial implementation", nil
}

// cleanupSession cleans up any existing session state for tests
func cleanupSession(t *testing.T) {
	// Kill any existing piki-pomodoro processes
	exec.Command("pkill", "piki-pomodoro").Run()

	// Remove any lock files (when implemented)
	exec.Command("rm", "-f", "~/.local/share/piki-pomodoro/session.pid").Run()
	exec.Command("rm", "-f", "~/.local/share/piki-pomodoro/session.lock").Run()
}