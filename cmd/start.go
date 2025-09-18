package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"piki-pomodoro/internal/application"
	"piki-pomodoro/internal/domain"
	"piki-pomodoro/internal/infrastructure"
)

var (
	workDuration      string
	breakDuration     string
	longBreakDuration string
)

// startCmd represents the start command
var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a Pomodoro cycle with work and break periods",
	Long: `Start a Pomodoro cycle that alternates between work and break sessions.

The application will run in the foreground and display a visual countdown.
After 4 work sessions, a long break is taken instead of a short break.
Press Ctrl+C to stop the current session.

Examples:
  piki-pomodoro start                                                    # Default: 25m work, 5m break, 15m long break
  piki-pomodoro start --work 30m --break 10m --long-break 20m           # Custom durations
  piki-pomodoro start --work 45m --break 15m --long-break 30m           # Longer sessions`,

	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Parse and validate durations
		workDur, breakDur, longBreakDur, err := parseDurations()
		if err != nil {
			return err
		}

		// Initialize application
		app, err := initializeApp()
		if err != nil {
			return fmt.Errorf("failed to initialize application: %w", err)
		}
		defer app.Close()

		fmt.Printf("🍅 Starting Pomodoro Timer\n")
		fmt.Printf("Work: %s | Break: %s | Long Break: %s\n", workDur, breakDur, longBreakDur)
		fmt.Printf("Press Ctrl+C to stop at any time\n")
		fmt.Println()

		// Always start with a completely new cycle - each app launch is a fresh start
		cycle, err := app.GetCycleManager().StartNewCycle()
		if err != nil {
			return fmt.Errorf("failed to start new cycle: %w", err)
		}

		// Run the Pomodoro cycle starting fresh (no completed cycles from previous runs)
		return runPomodoroLoop(app, cycle, workDur, breakDur, longBreakDur)
	},
}

// parseDurations parses and validates the duration flags
func parseDurations() (time.Duration, time.Duration, time.Duration, error) {
	// Check if any flags are provided
	hasWork := workDuration != ""
	hasBreak := breakDuration != ""
	hasLongBreak := longBreakDuration != ""

	// Either all flags must be provided, or none (use defaults)
	if hasWork || hasBreak || hasLongBreak {
		if !hasWork || !hasBreak || !hasLongBreak {
			return 0, 0, 0, fmt.Errorf("if providing custom durations, all three flags are required: --work, --break, --long-break")
		}
	}

	// Use defaults if no flags provided
	if !hasWork && !hasBreak && !hasLongBreak {
		workDuration = "25m"
		breakDuration = "5m"
		longBreakDuration = "15m"
	}

	// Parse durations
	workDur, err := time.ParseDuration(workDuration)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid work duration format: %s. Use format like '25m', '30m'", workDuration)
	}

	breakDur, err := time.ParseDuration(breakDuration)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid break duration format: %s. Use format like '5m', '10m'", breakDuration)
	}

	longBreakDur, err := time.ParseDuration(longBreakDuration)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid long break duration format: %s. Use format like '15m', '20m'", longBreakDuration)
	}

	return workDur, breakDur, longBreakDur, nil
}

// initializeApp initializes the application
func initializeApp() (*application.Application, error) {
	config := &application.ApplicationConfig{
		DatabasePath:  "", // Use default XDG path
		LogLevel:      infrastructure.LogLevelInfo,
		LogFormat:     infrastructure.LogFormatText,
		EnableVerbose: false,
	}

	app, err := application.NewApplication(config)
	if err != nil {
		return nil, err
	}

	return app, nil
}

// runPomodoroLoop runs the main Pomodoro cycle loop
func runPomodoroLoop(app *application.Application, cycle *domain.Cycle, workDuration, breakDuration, longBreakDuration time.Duration) error {
	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	workSessionCount := 0
	completedCycles := 0 // Always start fresh - each app launch begins with 0 completed cycles

	for {
		workSessionCount++

		// Work session
		fmt.Printf("🍅 Cycle %d - Work Session %d (%s)\n", cycle.Number, workSessionCount, workDuration)

		// Start work session
		workSession, err := app.GetSessionManager().StartSession(domain.SessionTypeWork, workDuration)
		if err != nil {
			return fmt.Errorf("failed to start work session: %w", err)
		}

		completed := runSessionWithProgress("WORK", workDuration, sigChan, completedCycles, workSessionCount)
		if !completed {
			// User interrupted - mark as interrupted
			_, err := app.GetSessionManager().StopSession(false)
			if err != nil {
				fmt.Printf("Error recording interrupted session: %v\n", err)
			}
			fmt.Println("\n👋 Pomodoro timer stopped by user")
			return nil
		}

		// Complete the work session
		_, err = app.GetSessionManager().CompleteSession()
		if err != nil {
			fmt.Printf("Error completing work session: %v\n", err)
		}

		// Ensure no active session before starting break
		_ = workSession // Mark as used

		// Determine break type and duration
		var breakType domain.SessionType
		var breakDur time.Duration
		var breakName string

		if workSessionCount%4 == 0 {
			// Long break after 4 work sessions
			breakType = domain.SessionTypeLongBreak
			breakDur = longBreakDuration
			breakName = "Long Break"
		} else {
			// Short break
			breakType = domain.SessionTypeShortBreak
			breakDur = breakDuration
			breakName = "Break"
		}

		// Check if user wants to continue
		fmt.Printf("\n✅ Work session completed! Starting %s in 3 seconds...\n", breakName)
		if interrupted := waitOrInterrupt(3*time.Second, sigChan); interrupted {
			fmt.Println("\n👋 Pomodoro timer stopped by user")
			return nil
		}

		// Break session
		fmt.Printf("☕ Cycle %d - %s (%s)\n", cycle.Number, breakName, breakDur)

		// Start break session
		breakSession, err := app.GetSessionManager().StartSession(breakType, breakDur)
		if err != nil {
			return fmt.Errorf("failed to start break session: %w", err)
		}

		completed = runSessionWithProgress("BREAK", breakDur, sigChan, completedCycles, workSessionCount)
		if !completed {
			// User interrupted - mark as interrupted
			_, err := app.GetSessionManager().StopSession(false)
			if err != nil {
				fmt.Printf("Error recording interrupted session: %v\n", err)
			}
			fmt.Println("\n👋 Pomodoro timer stopped by user")
			return nil
		}

		// Complete the break session
		_, err = app.GetSessionManager().CompleteSession()
		if err != nil {
			fmt.Printf("Error completing break session: %v\n", err)
		}

		// Ensure no active session before next iteration
		_ = breakSession // Mark as used

		// If it was a long break, reset work session count and increment completed cycles
		if workSessionCount%4 == 0 {
			workSessionCount = 0
			completedCycles++ // Increment completed cycles after a full cycle

			// Check if user wants to continue to next cycle
			fmt.Printf("\n✅ Long break completed! Starting next cycle in 3 seconds...\n")
			if interrupted := waitOrInterrupt(3*time.Second, sigChan); interrupted {
				fmt.Println("\n👋 Pomodoro timer stopped by user")
				return nil
			}

			// Start a new cycle
			cycle, err = app.GetCycleManager().StartNewCycle()
			if err != nil {
				return fmt.Errorf("failed to start new cycle: %w", err)
			}
		} else {
			// Check if user wants to continue
			fmt.Printf("\n✅ Break completed! Starting next work session in 3 seconds...\n")
			if interrupted := waitOrInterrupt(3*time.Second, sigChan); interrupted {
				fmt.Println("\n👋 Pomodoro timer stopped by user")
				return nil
			}
		}
	}
}

// waitOrInterrupt waits for a duration or returns true if interrupted
func waitOrInterrupt(duration time.Duration, sigChan chan os.Signal) bool {
	select {
	case <-time.After(duration):
		return false
	case <-sigChan:
		return true
	}
}

// runSessionWithProgress runs a single session (work or break) with visual countdown and progress info
// Returns true if completed, false if interrupted
func runSessionWithProgress(sessionType string, duration time.Duration, sigChan chan os.Signal, completedCycles, currentRound int) bool {
	startTime := time.Now()

	// Clear screen and hide cursor
	fmt.Print("\033[2J\033[H\033[?25l")
	defer func() {
		// Restore cursor
		fmt.Print("\033[?25h")
	}()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sigChan:
			// Handle Ctrl+C gracefully
			fmt.Print("\033[2J\033[H\033[?25h")
			return false

		case <-ticker.C:
			elapsed := time.Since(startTime)
			remaining := duration - elapsed

			if remaining <= 0 {
				// Session completed
				fmt.Print("\033[2J\033[H\033[?25h")
				if sessionType == "WORK" {
					fmt.Println("🎉 Work session completed!")
				} else {
					fmt.Println("🎉 Break completed!")
				}
				return true
			}

			// Update display
			displaySessionWithProgress(sessionType, remaining, elapsed, duration, completedCycles, currentRound)
		}
	}
}

// displaySessionWithProgress shows the visual countdown interface with progress info
func displaySessionWithProgress(sessionType string, timeRemaining, elapsed, total time.Duration, completedCycles, currentRound int) {
	// Clear screen and move to top
	fmt.Print("\033[2J\033[H")

	// Calculate progress percentage
	progress := float64(elapsed) / float64(total)
	if progress > 1.0 {
		progress = 1.0
	}

	// ASCII art based on session type
	var art string
	var sessionEmoji string
	if sessionType == "WORK" {
		art = getTomatoArt()
		sessionEmoji = "🍅"
	} else {
		art = getCoffeeArt()
		sessionEmoji = "☕"
	}

	// Header
	fmt.Printf("   %s PIKI POMODORO %s\n", sessionEmoji, sessionEmoji)
	fmt.Println("   ==================")
	fmt.Println()

	// ASCII Art
	fmt.Println(art)
	fmt.Println()

	// Session info
	fmt.Printf("   Session: %s\n", sessionType)
	fmt.Println()

	// Progress info
	fmt.Printf("   📊 Completed cycles: %d\n", completedCycles)
	if sessionType == "WORK" {
		fmt.Printf("   🔄 Round: %d/4\n", currentRound)
	} else {
		// For breaks, show which break we're in
		if currentRound == 4 {
			fmt.Printf("   🔄 Long break after round 4\n")
		} else {
			fmt.Printf("   🔄 Break after round %d/4\n", currentRound)
		}
	}
	fmt.Println()

	// Time display
	fmt.Printf("   ⏰ Time Remaining: %s\n", formatTime(timeRemaining))
	fmt.Printf("   ⏱️  Elapsed Time:   %s\n", formatTime(elapsed))
	fmt.Printf("   📅 Total Duration: %s\n", formatTime(total))
	fmt.Println()

	// Progress bar
	displayProgressBar(progress, 50)
	fmt.Println()

	// Instructions
	fmt.Println("   💡 Press Ctrl+C to stop timer")
	fmt.Println()

	// Status
	if timeRemaining <= 30*time.Second {
		fmt.Println("   🔥 Almost done! Stay focused!")
	} else if timeRemaining <= 2*time.Minute {
		fmt.Println("   ⚡ Final stretch! You've got this!")
	} else {
		if sessionType == "WORK" {
			fmt.Println("   💪 Stay focused and productive!")
		} else {
			fmt.Println("   😌 Relax and recharge!")
		}
	}
}

// getTomatoArt returns ASCII art of a tomato
func getTomatoArt() string {
	return `
       🍃🍃
      ░░░░░░░░
     ░░▓▓▓▓▓▓░░
    ░░▓▓▓▓▓▓▓▓░░
    ░▓▓▓▓▓▓▓▓▓▓░
   ░▓▓▓▓▓▓▓▓▓▓▓░
   ░▓▓▓▓▓▓▓▓▓▓▓░
   ░▓▓▓▓▓▓▓▓▓▓▓░
    ░▓▓▓▓▓▓▓▓▓░
     ░▓▓▓▓▓▓▓░
      ░░▓▓▓░░
        ░░░`
}

// getCoffeeArt returns ASCII art of a coffee cup
func getCoffeeArt() string {
	return `
      ☁️ ☁️ ☁️
    ┌─────────────┐
    │  ☕ BREAK ☕  │
    │             │
    │    ◉   ◉    │
    │      ◡      │
    │             │
    │   RELAX &   │
    │   RECHARGE   │
    │             │
    └─────────────┘
     └───┘   └───┘`
}

// displayProgressBar shows a visual progress bar
func displayProgressBar(progress float64, width int) {
	fmt.Print("   [")
	filled := int(progress * float64(width))

	for i := 0; i < width; i++ {
		if i < filled {
			fmt.Print("█")
		} else if i == filled && progress < 1.0 {
			fmt.Print("▌")
		} else {
			fmt.Print("░")
		}
	}

	fmt.Printf("] %.1f%%\n", progress*100)
}

// formatTime formats duration into MM:SS format
func formatTime(d time.Duration) string {
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

func init() {
	rootCmd.AddCommand(startCmd)

	startCmd.Flags().StringVarP(&workDuration, "work", "w", "", "work session duration (e.g., 25m, 30m)")
	startCmd.Flags().StringVarP(&breakDuration, "break", "b", "", "break session duration (e.g., 5m, 10m)")
	startCmd.Flags().StringVarP(&longBreakDuration, "long-break", "l", "", "long break session duration (e.g., 15m, 20m)")
}