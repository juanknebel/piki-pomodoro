package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Cycle represents a complete pomodoro cycle (4 work sessions + 3 short breaks + 1 long break)
type Cycle struct {
	ID                    string      `json:"id"`
	Number                int         `json:"number"`                   // Cycle number (1, 2, 3, ...)
	TotalCycles           int         `json:"total_cycles"`             // Total cycles planned (usually 4)
	WorkSessionsCompleted int         `json:"work_sessions_completed"`  // Number of completed work sessions
	CurrentSessionID      *string     `json:"current_session_id"`       // ID of currently active session
	Status                CycleStatus `json:"status"`                   // Current cycle status
	StartTime             time.Time   `json:"start_time"`               // When the cycle started
	EndTime               *time.Time  `json:"end_time,omitempty"`       // When the cycle completed
	CreatedAt             time.Time   `json:"created_at"`
	UpdatedAt             time.Time   `json:"updated_at"`
}

// NewCycle creates a new cycle with the given number
func NewCycle(number int) *Cycle {
	now := time.Now()

	return &Cycle{
		ID:                    uuid.New().String(),
		Number:                number,
		TotalCycles:           4, // Standard pomodoro cycle
		WorkSessionsCompleted: 0,
		Status:                CycleStatusActive,
		StartTime:             now,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
}

// IsComplete returns true if the cycle has completed all work sessions
func (c *Cycle) IsComplete() bool {
	return c.WorkSessionsCompleted >= c.TotalCycles
}

// IsActive returns true if the cycle is currently active
func (c *Cycle) IsActive() bool {
	return c.Status == CycleStatusActive
}

// GetNextSessionType returns the type of session that should come next in the cycle
func (c *Cycle) GetNextSessionType() SessionType {
	if c.WorkSessionsCompleted >= c.TotalCycles {
		// Cycle is complete, next session would be work in a new cycle
		return SessionTypeWork
	}

	// If we have an active work session, next would be a break
	if c.CurrentSessionID != nil {
		// We need to know the current session type to determine next
		// For now, assume we're alternating work->break->work->break...
		if c.WorkSessionsCompleted < c.TotalCycles {
			// After work session completion, determine break type
			if c.WorkSessionsCompleted+1 >= c.TotalCycles {
				// After 4th work session -> long break
				return SessionTypeLongBreak
			} else {
				// After 1st, 2nd, 3rd work session -> short break
				return SessionTypeShortBreak
			}
		}
	}

	// Default to work session
	return SessionTypeWork
}

// CanStartNextSession returns true if the cycle can start another session
func (c *Cycle) CanStartNextSession() bool {
	// Can start if no session is currently active and cycle is not complete
	return c.CurrentSessionID == nil && !c.IsComplete() && c.Status == CycleStatusActive
}

// StartSession marks a session as started in this cycle
func (c *Cycle) StartSession(sessionID string, sessionType SessionType) error {
	if c.CurrentSessionID != nil {
		return NewDomainError(ErrSessionInProgress, "cannot start session: another session is already active")
	}

	if c.Status != CycleStatusActive {
		return NewDomainError(ErrInvalidTransition, "cannot start session: cycle is not active")
	}

	if c.IsComplete() {
		return NewDomainError(ErrCycleInProgress, "cannot start session: cycle is already complete")
	}

	c.CurrentSessionID = &sessionID
	c.UpdatedAt = time.Now()

	return nil
}

// CompleteWorkSession marks a work session as completed
func (c *Cycle) CompleteWorkSession() error {
	if c.CurrentSessionID == nil {
		return NewDomainError(ErrNoActiveSession, "no active session to complete")
	}

	c.WorkSessionsCompleted++
	c.CurrentSessionID = nil
	c.UpdatedAt = time.Now()

	// Check if cycle is now complete
	if c.IsComplete() {
		c.CompleteCycle()
	}

	return nil
}

// CompleteBreakSession marks a break session as completed
func (c *Cycle) CompleteBreakSession() error {
	if c.CurrentSessionID == nil {
		return NewDomainError(ErrNoActiveSession, "no active session to complete")
	}

	c.CurrentSessionID = nil
	c.UpdatedAt = time.Now()

	return nil
}

// InterruptSession marks the current session as interrupted
func (c *Cycle) InterruptSession() error {
	if c.CurrentSessionID == nil {
		return NewDomainError(ErrNoActiveSession, "no active session to interrupt")
	}

	c.CurrentSessionID = nil
	c.UpdatedAt = time.Now()

	return nil
}

// CompleteCycle marks the cycle as completed
func (c *Cycle) CompleteCycle() {
	now := time.Now()
	c.Status = CycleStatusCompleted
	c.EndTime = &now
	c.CurrentSessionID = nil
	c.UpdatedAt = now
}

// PauseCycle marks the cycle as paused
func (c *Cycle) PauseCycle() error {
	if c.Status != CycleStatusActive {
		return NewDomainError(ErrInvalidTransition, "can only pause active cycles")
	}

	c.Status = CycleStatusPaused
	c.UpdatedAt = time.Now()

	return nil
}

// ResumeCycle marks the cycle as active again
func (c *Cycle) ResumeCycle() error {
	if c.Status != CycleStatusPaused {
		return NewDomainError(ErrInvalidTransition, "can only resume paused cycles")
	}

	c.Status = CycleStatusActive
	c.UpdatedAt = time.Now()

	return nil
}

// GetProgress returns the current progress of the cycle
func (c *Cycle) GetProgress() string {
	return fmt.Sprintf("%d/%d", c.WorkSessionsCompleted, c.TotalCycles)
}

// GetProgressFloat returns the progress as a float (0.0 to 1.0)
func (c *Cycle) GetProgressFloat() float64 {
	if c.TotalCycles == 0 {
		return 0.0
	}
	return float64(c.WorkSessionsCompleted) / float64(c.TotalCycles)
}

// GetRemainingWorkSessions returns the number of work sessions left in this cycle
func (c *Cycle) GetRemainingWorkSessions() int {
	remaining := c.TotalCycles - c.WorkSessionsCompleted
	if remaining < 0 {
		return 0
	}
	return remaining
}

// GetTimeSpent returns the total time spent on this cycle
func (c *Cycle) GetTimeSpent() time.Duration {
	if c.EndTime != nil {
		return c.EndTime.Sub(c.StartTime)
	}
	return time.Since(c.StartTime)
}

// GetEstimatedTimeRemaining returns estimated time remaining for cycle completion
func (c *Cycle) GetEstimatedTimeRemaining() time.Duration {
	remainingSessions := c.GetRemainingWorkSessions()

	// Each work session: 25 minutes
	// Each short break: 5 minutes
	// Long break at end: 20 minutes

	workTime := time.Duration(remainingSessions) * 25 * time.Minute

	// Short breaks (all remaining sessions except the last get a short break)
	shortBreaks := 0
	if remainingSessions > 1 {
		shortBreaks = remainingSessions - 1
	}
	shortBreakTime := time.Duration(shortBreaks) * 5 * time.Minute

	// Long break (only if this cycle will complete)
	longBreakTime := time.Duration(0)
	if remainingSessions > 0 && c.WorkSessionsCompleted + remainingSessions >= c.TotalCycles {
		longBreakTime = 20 * time.Minute
	}

	return workTime + shortBreakTime + longBreakTime
}

// Validate checks if the cycle is in a valid state
func (c *Cycle) Validate() error {
	if c.ID == "" {
		return NewDomainError(ErrInvalidCycle, "cycle ID cannot be empty")
	}

	if c.Number <= 0 {
		return NewDomainError(ErrInvalidCycle, "cycle number must be positive")
	}

	if c.TotalCycles <= 0 {
		return NewDomainError(ErrInvalidCycle, "total cycles must be positive")
	}

	if c.WorkSessionsCompleted < 0 {
		return NewDomainError(ErrInvalidCycle, "work sessions completed cannot be negative")
	}

	if c.WorkSessionsCompleted > c.TotalCycles {
		return NewDomainError(ErrInvalidCycle, "work sessions completed cannot exceed total cycles")
	}

	if c.StartTime.IsZero() {
		return NewDomainError(ErrInvalidCycle, "start time cannot be zero")
	}

	if c.EndTime != nil && c.EndTime.Before(c.StartTime) {
		return NewDomainError(ErrInvalidCycle, "end time cannot be before start time")
	}

	if !c.Status.IsValid() {
		return NewDomainError(ErrInvalidCycleStatus, "invalid cycle status")
	}

	return nil
}

// Clone creates a deep copy of the cycle
func (c *Cycle) Clone() *Cycle {
	clone := *c

	if c.CurrentSessionID != nil {
		sessionID := *c.CurrentSessionID
		clone.CurrentSessionID = &sessionID
	}

	if c.EndTime != nil {
		endTime := *c.EndTime
		clone.EndTime = &endTime
	}

	return &clone
}

// CycleAggregate provides aggregate operations for cycles
type CycleAggregate struct {
	cycles []*Cycle
}

// NewCycleAggregate creates a new cycle aggregate
func NewCycleAggregate(cycles []*Cycle) *CycleAggregate {
	return &CycleAggregate{cycles: cycles}
}

// TotalCyclesCompleted returns the number of completed cycles
func (ca *CycleAggregate) TotalCyclesCompleted() int {
	count := 0
	for _, cycle := range ca.cycles {
		if cycle.Status == CycleStatusCompleted {
			count++
		}
	}
	return count
}

// TotalWorkSessionsCompleted returns total work sessions across all cycles
func (ca *CycleAggregate) TotalWorkSessionsCompleted() int {
	count := 0
	for _, cycle := range ca.cycles {
		count += cycle.WorkSessionsCompleted
	}
	return count
}

// CurrentActiveCycle returns the currently active cycle, if any
func (ca *CycleAggregate) CurrentActiveCycle() *Cycle {
	for _, cycle := range ca.cycles {
		if cycle.Status == CycleStatusActive {
			return cycle
		}
	}
	return nil
}

// LastCompletedCycle returns the most recently completed cycle
func (ca *CycleAggregate) LastCompletedCycle() *Cycle {
	var lastCompleted *Cycle
	for _, cycle := range ca.cycles {
		if cycle.Status == CycleStatusCompleted {
			if lastCompleted == nil || cycle.EndTime.After(*lastCompleted.EndTime) {
				lastCompleted = cycle
			}
		}
	}
	return lastCompleted
}

// TotalTimeSpent returns total time spent across all cycles
func (ca *CycleAggregate) TotalTimeSpent() time.Duration {
	total := time.Duration(0)
	for _, cycle := range ca.cycles {
		total += cycle.GetTimeSpent()
	}
	return total
}

// AverageCycleTime returns the average time per completed cycle
func (ca *CycleAggregate) AverageCycleTime() time.Duration {
	completed := ca.TotalCyclesCompleted()
	if completed == 0 {
		return 0
	}

	totalTime := time.Duration(0)
	for _, cycle := range ca.cycles {
		if cycle.Status == CycleStatusCompleted {
			totalTime += cycle.GetTimeSpent()
		}
	}

	return totalTime / time.Duration(completed)
}

// GetCycleCompletionRate returns the rate of cycle completion (completed/total)
func (ca *CycleAggregate) GetCycleCompletionRate() float64 {
	total := len(ca.cycles)
	if total == 0 {
		return 0.0
	}

	completed := ca.TotalCyclesCompleted()
	return float64(completed) / float64(total)
}

// NeedToCreateNewCycle determines if a new cycle should be created
func (ca *CycleAggregate) NeedToCreateNewCycle() bool {
	activeCycle := ca.CurrentActiveCycle()

	// Need new cycle if no active cycle exists or if active cycle is complete
	return activeCycle == nil || activeCycle.IsComplete()
}

// GetNextCycleNumber returns the number for the next cycle to be created
func (ca *CycleAggregate) GetNextCycleNumber() int {
	maxNumber := 0
	for _, cycle := range ca.cycles {
		if cycle.Number > maxNumber {
			maxNumber = cycle.Number
		}
	}
	return maxNumber + 1
}