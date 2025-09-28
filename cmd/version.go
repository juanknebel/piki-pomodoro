package cmd

import (
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	version   = "0.1.0"
	buildDate = "unknown"
	versionFormat string
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display version information",
	Long: `Display version information for piki-pomodoro.

This command displays the current version, build date, and runtime information.

Usage:
  piki-pomodoro version

Examples:
  piki-pomodoro version                    # Show version in table format
  piki-pomodoro version --format=json     # Show version in JSON format`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if versionFormat == "json" {
			versionInfo := map[string]interface{}{
				"version":    version,
				"build_date": buildDate,
				"go_version": runtime.Version(),
				"platform":   fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
				"compiler":   runtime.Compiler,
			}
			jsonData, err := json.MarshalIndent(versionInfo, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal version info: %w", err)
			}
			fmt.Println(string(jsonData))
		} else {
			// Table format
			fmt.Printf("piki-pomodoro version %s\n", version)
			fmt.Printf("Build date: %s\n", buildDate)
			fmt.Printf("Go version: %s\n", runtime.Version())
			fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
			fmt.Printf("Compiler: %s\n", runtime.Compiler)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)

	versionCmd.Flags().StringVar(&versionFormat, "format", "table", "output format (table, json)")
}