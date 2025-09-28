package contract

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompletionCommand tests the completion command contract
func TestCompletionCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "completion bash",
			args:           []string{"completion", "bash"},
			expectedOutput: []string{"# bash completion", "_piki-pomodoro"},
			expectedExit:   0,
		},
		{
			name:           "completion zsh",
			args:           []string{"completion", "zsh"},
			expectedOutput: []string{"#compdef piki-pomodoro"},
			expectedExit:   0,
		},
		{
			name:           "completion fish",
			args:           []string{"completion", "fish"},
			expectedOutput: []string{"complete -c piki-pomodoro"},
			expectedExit:   0,
		},
		{
			name:           "completion powershell",
			args:           []string{"completion", "powershell"},
			expectedOutput: []string{"Register-ArgumentCompleter"},
			expectedExit:   0,
		},
		{
			name:           "completion with help flag",
			args:           []string{"completion", "--help"},
			expectedOutput: []string{"Generate completion script", "Usage:", "piki-pomodoro completion"},
			expectedExit:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			if tt.expectedExit == 0 {
				require.NoError(t, err, "Completion command should succeed")
			} else {
				require.Error(t, err, "Completion command should fail")
			}

			for _, expected := range tt.expectedOutput {
				assert.Contains(t, string(output), expected, "Output should contain expected text")
			}
		})
	}
}

// TestCompletionCommandErrorCases tests error scenarios for completion command
func TestCompletionCommandErrorCases(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "completion with invalid shell",
			args:           []string{"completion", "invalid"},
			expectedOutput: []string{"invalid argument"},
			expectedExit:   1,
		},
		{
			name:           "completion with no arguments",
			args:           []string{"completion"},
			expectedOutput: []string{"accepts 1 arg(s), received 0"},
			expectedExit:   1,
		},
		{
			name:           "completion with too many arguments",
			args:           []string{"completion", "bash", "extra"},
			expectedOutput: []string{"accepts 1 arg(s), received 2"},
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