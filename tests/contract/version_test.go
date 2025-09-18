package contract

import (
	"encoding/json"
	"os/exec"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// VersionResponse represents the JSON response from version command
type VersionResponse struct {
	Version     string `json:"version"`
	GoVersion   string `json:"go_version"`
	BuildDate   string `json:"build_date"`
	Platform    string `json:"platform"`
}

// TestVersionCommand tests the "version" command contract
// This test MUST FAIL initially - we haven't implemented the command yet
func TestVersionCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedExit   int
	}{
		{
			name:           "version default format",
			args:           []string{"version"},
			expectedOutput: []string{"piki-pomodoro v", "Go version:", "Build date:", "Platform:"},
			expectedExit:   0,
		},
		{
			name:           "version table format",
			args:           []string{"version", "--format=table"},
			expectedOutput: []string{"piki-pomodoro v", "Go version:", "Build date:", "Platform:"},
			expectedExit:   0,
		},
		{
			name:           "version JSON format",
			args:           []string{"version", "--format=json"},
			expectedOutput: []string{`"version":`, `"go_version":`, `"build_date":`, `"platform":`},
			expectedExit:   0,
		},
		{
			name:           "version with help flag",
			args:           []string{"version", "--help"},
			expectedOutput: []string{"Display version information", "Usage:", "piki-pomodoro version"},
			expectedExit:   0,
		},
		{
			name:           "short version flag",
			args:           []string{"--version"},
			expectedOutput: []string{"piki-pomodoro v"},
			expectedExit:   0,
		},
		{
			name:           "v flag",
			args:           []string{"-v"},
			expectedOutput: []string{"piki-pomodoro v"},
			expectedExit:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Build and run the command
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			// Check exit code
			if tt.expectedExit == 0 {
				require.NoError(t, err, "Version command should succeed")
			} else {
				require.Error(t, err, "Version command should fail")
			}

			// Verify expected output appears
			outputStr := string(output)
			for _, expected := range tt.expectedOutput {
				assert.Contains(t, outputStr, expected, "Output should contain expected text: %s", expected)
			}
		})
	}
}

// TestVersionFormat tests the specific version format requirements
func TestVersionFormat(t *testing.T) {
	t.Run("version follows semantic versioning", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version")
		output, err := cmd.CombinedOutput()

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Version command should succeed")

		// Should match semantic versioning pattern (e.g., v0.1.0, v1.2.3)
		versionRegex := regexp.MustCompile(`piki-pomodoro v\d+\.\d+\.\d+`)
		assert.Regexp(t, versionRegex, string(output), "Version should follow semantic versioning")
	})

	t.Run("version shows build information", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Version command should succeed")

		outputStr := string(output)
		// Should contain Go version
		goVersionRegex := regexp.MustCompile(`Go version: go\d+\.\d+`)
		assert.Regexp(t, goVersionRegex, outputStr, "Should show Go version")

		// Should contain build date in ISO format
		buildDateRegex := regexp.MustCompile(`Build date: \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`)
		assert.Regexp(t, buildDateRegex, outputStr, "Should show build date in ISO format")

		// Should contain platform information
		platformRegex := regexp.MustCompile(`Platform: (linux|darwin)/(amd64|arm64)`)
		assert.Regexp(t, platformRegex, outputStr, "Should show platform information")
	})
}

// TestVersionJSONFormat tests the JSON output format specifically
func TestVersionJSONFormat(t *testing.T) {
	t.Run("JSON format structure", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version", "--format=json")
		output, err := cmd.CombinedOutput()

		// This will fail initially - correct for TDD
		require.NoError(t, err, "Version command should succeed")

		// Parse JSON response
		var response VersionResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Output should be valid JSON")

		// Validate structure
		assert.NotEmpty(t, response.Version, "Version should not be empty")
		assert.NotEmpty(t, response.GoVersion, "Go version should not be empty")
		assert.NotEmpty(t, response.BuildDate, "Build date should not be empty")
		assert.NotEmpty(t, response.Platform, "Platform should not be empty")
	})

	t.Run("JSON format validation", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version", "--format=json")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Version command should succeed")

		var response VersionResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Should parse as valid JSON")

		// Validate version format (semantic versioning)
		versionRegex := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
		assert.Regexp(t, versionRegex, response.Version, "Version should be semantic version without 'v' prefix in JSON")

		// Validate Go version format
		goVersionRegex := regexp.MustCompile(`^go\d+\.\d+`)
		assert.Regexp(t, goVersionRegex, response.GoVersion, "Go version should start with 'go'")

		// Validate build date format (ISO 8601)
		buildDateRegex := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)
		assert.Regexp(t, buildDateRegex, response.BuildDate, "Build date should be ISO 8601 format")

		// Validate platform format
		platformRegex := regexp.MustCompile(`^(linux|darwin)/(amd64|arm64)$`)
		assert.Regexp(t, platformRegex, response.Platform, "Platform should be OS/ARCH format")
	})
}

// TestVersionBuildInfo tests that version reflects actual build information
func TestVersionBuildInfo(t *testing.T) {
	t.Run("version reflects current version", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version", "--format=json")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Version command should succeed")

		var response VersionResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Should parse as JSON")

		// Should match expected version from plan (0.1.0)
		assert.Equal(t, "0.1.0", response.Version, "Version should match expected initial version")
	})

	t.Run("version shows current Go version", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version", "--format=json")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Version command should succeed")

		var response VersionResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Should parse as JSON")

		// Should show Go 1.21+ (per technical requirements)
		assert.Contains(t, response.GoVersion, "go1.2", "Should show Go 1.21 or later")
	})

	t.Run("version shows current platform", func(t *testing.T) {
		cmd := exec.Command("piki-pomodoro", "version", "--format=json")
		output, err := cmd.CombinedOutput()

		require.NoError(t, err, "Version command should succeed")

		var response VersionResponse
		err = json.Unmarshal(output, &response)
		require.NoError(t, err, "Should parse as JSON")

		// Should show linux (since we're testing on Linux)
		assert.Contains(t, response.Platform, "linux", "Should show linux platform")
	})
}

// TestVersionValidation tests input validation
func TestVersionValidation(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		expectError  bool
		errorMessage string
	}{
		{
			name:         "invalid format option",
			args:         []string{"version", "--format=invalid"},
			expectError:  true,
			errorMessage: "invalid format",
		},
		{
			name:         "extra arguments",
			args:         []string{"version", "extra"},
			expectError:  true,
			errorMessage: "too many arguments",
		},
		{
			name:         "valid table format",
			args:         []string{"version", "--format=table"},
			expectError:  false,
			errorMessage: "",
		},
		{
			name:         "valid json format",
			args:         []string{"version", "--format=json"},
			expectError:  false,
			errorMessage: "",
		},
		{
			name:         "conflicting flags",
			args:         []string{"version", "--format=json", "--format=table"},
			expectError:  true,
			errorMessage: "flag provided multiple times",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

// TestVersionPerformance tests that version command is fast
func TestVersionPerformance(t *testing.T) {
	t.Run("version command responds quickly", func(t *testing.T) {
		// Version should be one of the fastest commands
		start := time.Now()
		cmd := exec.Command("piki-pomodoro", "version")
		_, err := cmd.CombinedOutput()
		duration := time.Since(start)

		// This may fail initially due to implementation, but test structure is correct
		if err == nil {
			assert.Less(t, duration, 50*time.Millisecond, "Version command should be very fast")
		} else {
			t.Log("Command not implemented yet - performance test structure is correct")
		}
	})
}

// TestVersionGlobalFlags tests version can be accessed via global flags
func TestVersionGlobalFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "double dash version",
			args: []string{"--version"},
		},
		{
			name: "single dash v",
			args: []string{"-v"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("piki-pomodoro", tt.args...)
			output, err := cmd.CombinedOutput()

			// This will fail initially - correct for TDD
			require.NoError(t, err, "Version flag should work")

			// Should show version information
			assert.Contains(t, string(output), "piki-pomodoro v", "Should show version")
		})
	}
}

// TestVersionConsistency tests that version is consistent across different calls
func TestVersionConsistency(t *testing.T) {
	t.Run("version consistent across formats", func(t *testing.T) {
		// Get version in table format
		tableCmd := exec.Command("piki-pomodoro", "version")
		tableOutput, err := tableCmd.CombinedOutput()
		require.NoError(t, err, "Table version should work")

		// Get version in JSON format
		jsonCmd := exec.Command("piki-pomodoro", "version", "--format=json")
		jsonOutput, err := jsonCmd.CombinedOutput()
		require.NoError(t, err, "JSON version should work")

		// Parse JSON version
		var response VersionResponse
		err = json.Unmarshal(jsonOutput, &response)
		require.NoError(t, err, "Should parse JSON")

		// Extract version from table output
		tableStr := string(tableOutput)
		versionRegex := regexp.MustCompile(`piki-pomodoro v(\d+\.\d+\.\d+)`)
		matches := versionRegex.FindStringSubmatch(tableStr)
		require.Len(t, matches, 2, "Should find version in table output")

		// Versions should match
		assert.Equal(t, matches[1], response.Version, "Version should be consistent across formats")
	})
}