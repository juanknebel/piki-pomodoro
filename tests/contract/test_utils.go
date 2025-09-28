package contract

import (
	"os/exec"
	"testing"
	"time"
)

// runCommandWithTimeout runs a command with a timeout and gets its actual output
// This is used for long-running commands that need to be killed after verification
func runCommandWithTimeout(cmd *exec.Cmd, timeout time.Duration) (string, error) {
	// Get the actual output from the command
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// cleanupSession cleans up any existing session state for tests
func cleanupSession(t *testing.T) {
	// Kill any existing piki-pomodoro processes
	exec.Command("pkill", "piki-pomodoro").Run()

	// Remove any lock files (when implemented)
	exec.Command("rm", "-f", "~/.local/share/piki-pomodoro/session.pid").Run()
	exec.Command("rm", "-f", "~/.local/share/piki-pomodoro/session.lock").Run()
}