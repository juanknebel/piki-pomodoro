package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"piki-pomodoro/internal/application"
	"piki-pomodoro/internal/infrastructure"
)

var (
	showStats   bool
	showVersion bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "piki-pomodoro",
	Short: "A simple Pomodoro timer for the command line",
	Long: `Piki Pomodoro is a simple command-line Pomodoro timer.

The timer supports customizable intervals with defaults: 25m work, 5m break, 15m long break.
All sessions run in the foreground with a visual countdown.

Usage:
  piki-pomodoro start [flags]                                        # Start Pomodoro timer
  piki-pomodoro start --work 25m --break 5m --long-break 15m        # Custom durations
  piki-pomodoro stats [period]                                      # Show statistics
  piki-pomodoro version                                              # Show version
  piki-pomodoro completion [shell]                                   # Generate shell completion

Available Commands:
- start      Start a Pomodoro timer
- stats      Show usage statistics
- version    Show version information
- completion Generate shell completion

Press Ctrl+C to stop the timer at any time.`,

	Run: func(cmd *cobra.Command, args []string) {
		if showVersion {
			fmt.Printf("piki-pomodoro version %s\n", getVersion())
			return
		}
		if showStats {
			showStatistics()
			return
		}
		cmd.Help()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// showStatistics displays usage statistics
func showStatistics() {
	// Initialize application
	config := &application.ApplicationConfig{
		DatabasePath:  "", // Use default XDG path
		LogLevel:      infrastructure.LogLevelWarn, // Reduce logging for stats
		LogFormat:     infrastructure.LogFormatText,
		EnableVerbose: false,
	}

	app, err := application.NewApplication(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize application: %v\n", err)
		os.Exit(1)
	}
	defer app.Close()

	fmt.Println("📊 Piki Pomodoro - Usage Statistics")
	fmt.Println("===================================")
	fmt.Println()

	// Get current time for date calculations
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekStart := today.AddDate(0, 0, -int(today.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Show today's stats
	showPeriodStats(app, "📅 Today", today, today.AddDate(0, 0, 1))

	// Show this week's stats
	showPeriodStats(app, "📅 This Week", weekStart, weekStart.AddDate(0, 0, 7))

	// Show this month's stats
	showPeriodStats(app, "📅 This Month", monthStart, monthStart.AddDate(0, 1, 0))

	// Show all time stats
	showAllTimeStats(app)
}

// showPeriodStats shows statistics for a specific time period
func showPeriodStats(app *application.Application, periodName string, start, end time.Time) {
	fmt.Printf("%s (%s - %s):\n", periodName, start.Format("02/01"), end.AddDate(0, 0, -1).Format("02/01"))

	// Get sessions for the period
	sessions, err := getSessionsInPeriod(app, start, end)
	if err != nil {
		fmt.Printf("  Error getting data: %v\n\n", err)
		return
	}

	if len(sessions) == 0 {
		fmt.Println("  📭 No sessions recorded")
		fmt.Println()
		return
	}

	// Calculate statistics
	workSessions := 0
	breakSessions := 0
	completedWorkSessions := 0
	completedBreakSessions := 0
	totalWorkTime := time.Duration(0)
	totalBreakTime := time.Duration(0)
	interruptedSessions := 0

	for _, session := range sessions {
		switch session.Type {
		case "work":
			workSessions++
			if session.Phase == "completed" {
				completedWorkSessions++
				totalWorkTime += time.Duration(session.ActualDuration) * time.Second
			} else if session.Phase == "interrupted" {
				interruptedSessions++
				// Add partial time for interrupted sessions
				if session.ActualDuration > 0 {
					totalWorkTime += time.Duration(session.ActualDuration) * time.Second
				}
			}
		case "short_break", "long_break":
			breakSessions++
			if session.Phase == "completed" {
				completedBreakSessions++
				totalBreakTime += time.Duration(session.ActualDuration) * time.Second
			}
		}
	}

	completedCycles := completedWorkSessions / 4

	fmt.Printf("  🍅 Work Sessions: %d (completed: %d)\n", workSessions, completedWorkSessions)
	fmt.Printf("  ☕ Break Sessions: %d (completed: %d)\n", breakSessions, completedBreakSessions)
	fmt.Printf("  🔄 Completed Cycles: %d\n", completedCycles)
	fmt.Printf("  ⏱️  Work Time: %s\n", formatDuration(totalWorkTime))
	fmt.Printf("  ☕ Break Time: %s\n", formatDuration(totalBreakTime))
	if interruptedSessions > 0 {
		fmt.Printf("  ⚠️  Interrupted Sessions: %d\n", interruptedSessions)
	}
	fmt.Println()
}

// showAllTimeStats shows all-time statistics
func showAllTimeStats(app *application.Application) {
	fmt.Println("📈 All-Time Statistics:")

	// Get all sessions
	sessions, err := getAllSessions(app)
	if err != nil {
		fmt.Printf("  Error getting data: %v\n", err)
		return
	}

	if len(sessions) == 0 {
		fmt.Println("  📭 No sessions recorded")
		return
	}

	// Calculate all-time stats
	workSessions := 0
	breakSessions := 0
	completedWorkSessions := 0
	totalWorkTime := time.Duration(0)
	totalBreakTime := time.Duration(0)
	interruptedSessions := 0

	firstSession := time.Now()
	lastSession := time.Time{}

	for _, session := range sessions {
		sessionTime, _ := time.Parse(time.RFC3339, session.CreatedAt)
		if sessionTime.Before(firstSession) {
			firstSession = sessionTime
		}
		if sessionTime.After(lastSession) {
			lastSession = sessionTime
		}

		switch session.Type {
		case "work":
			workSessions++
			if session.Phase == "completed" {
				completedWorkSessions++
				totalWorkTime += time.Duration(session.ActualDuration) * time.Second
			} else if session.Phase == "interrupted" {
				interruptedSessions++
				if session.ActualDuration > 0 {
					totalWorkTime += time.Duration(session.ActualDuration) * time.Second
				}
			}
		case "short_break", "long_break":
			breakSessions++
			if session.Phase == "completed" {
				totalBreakTime += time.Duration(session.ActualDuration) * time.Second
			}
		}
	}

	completedCycles := completedWorkSessions / 4
	totalSessions := workSessions + breakSessions
	daysUsed := int(time.Since(firstSession).Hours() / 24) + 1

	fmt.Printf("  📊 Total Sessions: %d\n", totalSessions)
	fmt.Printf("  🍅 Work Sessions: %d (completed: %d)\n", workSessions, completedWorkSessions)
	fmt.Printf("  ☕ Break Sessions: %d\n", breakSessions)
	fmt.Printf("  🔄 Completed Cycles: %d\n", completedCycles)
	fmt.Printf("  ⏱️  Total Work Time: %s\n", formatDuration(totalWorkTime))
	fmt.Printf("  ☕ Total Break Time: %s\n", formatDuration(totalBreakTime))
	fmt.Printf("  📅 Days Used: %d\n", daysUsed)
	fmt.Printf("  📈 Daily Average: %.1f sessions\n", float64(totalSessions)/float64(daysUsed))
	if interruptedSessions > 0 {
		fmt.Printf("  ⚠️  Interrupted Sessions: %d (%.1f%%)\n", interruptedSessions, float64(interruptedSessions)/float64(totalSessions)*100)
	}
	fmt.Printf("  🎯 Completion Rate: %.1f%%\n", float64(completedWorkSessions)/float64(workSessions)*100)

	if !firstSession.IsZero() {
		fmt.Printf("  📅 First session: %s\n", firstSession.Format("02/01/2006"))
		fmt.Printf("  📅 Last session: %s\n", lastSession.Format("02/01/2006"))
	}
}

// Helper functions for database queries
type SessionData struct {
	Type           string
	Phase          string
	ActualDuration int64
	CreatedAt      string
}

func getSessionsInPeriod(app *application.Application, start, end time.Time) ([]SessionData, error) {
	db := app.GetDatabase().GetDB()
	query := `
		SELECT type, phase,
		       COALESCE(actual_duration, 0) as actual_duration,
		       created_at
		FROM sessions
		WHERE created_at >= ? AND created_at < ?
		ORDER BY created_at DESC
	`

	rows, err := db.Query(query, start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []SessionData
	for rows.Next() {
		var session SessionData
		err := rows.Scan(&session.Type, &session.Phase, &session.ActualDuration, &session.CreatedAt)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

func getAllSessions(app *application.Application) ([]SessionData, error) {
	db := app.GetDatabase().GetDB()
	query := `
		SELECT type, phase,
		       COALESCE(actual_duration, 0) as actual_duration,
		       created_at
		FROM sessions
		ORDER BY created_at ASC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []SessionData
	for rows.Next() {
		var session SessionData
		err := rows.Scan(&session.Type, &session.Phase, &session.ActualDuration, &session.CreatedAt)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

// formatDuration formats a duration into a human-readable string
func formatDuration(d time.Duration) string {
	if d == 0 {
		return "0m"
	}

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// getVersion returns the current version from the version command
func getVersion() string {
	return "0.1.0" // This should match the version in version.go
}

func init() {
	rootCmd.Flags().BoolVar(&showStats, "stats", false, "show usage statistics")
	rootCmd.Flags().BoolVarP(&showVersion, "version", "v", false, "show version information")
}