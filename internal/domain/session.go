package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Session represents a pomodoro session (work, short break, or long break)
type Session struct {
	ID              string        `json:"id"`
	Type            SessionType   `json:"type"`
	Phase           SessionStatus `json:"phase"`
	StartTime       time.Time     `json:"start_time"`
	EndTime         *time.Time    `json:"end_time,omitempty"`
	PlannedDuration time.Duration `json:"planned_duration"`
	ActualDuration  *time.Duration `json:"actual_duration,omitempty"`
	CycleID         string        `json:"cycle_id"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// NewSession creates a new session with the given parameters
func NewSession(sessionType SessionType, cycleID string) *Session {
	now := time.Now()

	var plannedDuration time.Duration
	switch sessionType {
	case SessionTypeWork:
		plannedDuration = 25 * time.Minute
	case SessionTypeShortBreak:
		plannedDuration = 5 * time.Minute
	case SessionTypeLongBreak:
		plannedDuration = 20 * time.Minute
	default:
		plannedDuration = 25 * time.Minute
	}

	return &Session{
		ID:              uuid.New().String(),
		Type:            sessionType,
		Phase:           SessionStatusActive,
		StartTime:       now,
		PlannedDuration: plannedDuration,
		CycleID:         cycleID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// TimeRemaining calculates how much time is left in the session
func (s *Session) TimeRemaining() time.Duration {
	if s.Phase != SessionStatusActive {
		return 0
	}

	elapsed := time.Since(s.StartTime)
	remaining := s.PlannedDuration - elapsed

	if remaining < 0 {
		return 0
	}

	return remaining
}

// ElapsedTime calculates how much time has passed since session start
func (s *Session) ElapsedTime() time.Duration {
	if s.EndTime != nil {
		return s.EndTime.Sub(s.StartTime)
	}
	return time.Since(s.StartTime)
}

// IsComplete returns true if the session has reached its planned duration
func (s *Session) IsComplete() bool {
	return s.TimeRemaining() <= 0
}

// IsActive returns true if the session is currently running
func (s *Session) IsActive() bool {
	return s.Phase == SessionStatusActive
}

// Complete marks the session as completed
func (s *Session) Complete() {
	now := time.Now()
	s.Phase = SessionStatusCompleted
	s.EndTime = &now
	s.ActualDuration = &[]time.Duration{s.ElapsedTime()}[0]
	s.UpdatedAt = now
}

// Interrupt marks the session as interrupted
func (s *Session) Interrupt() {
	now := time.Now()
	s.Phase = SessionStatusInterrupted
	s.EndTime = &now
	s.ActualDuration = &[]time.Duration{s.ElapsedTime()}[0]
	s.UpdatedAt = now
}

// Resume resumes an interrupted session with adjusted timing
func (s *Session) Resume() {
	if s.Phase != SessionStatusInterrupted {
		return
	}

	now := time.Now()

	// Calculate remaining time based on previous elapsed time
	previousElapsed := time.Duration(0)
	if s.ActualDuration != nil {
		previousElapsed = *s.ActualDuration
	}

	// Adjust start time so that time remaining calculation works correctly
	s.StartTime = now.Add(-previousElapsed)
	s.Phase = SessionStatusActive
	s.EndTime = nil
	s.ActualDuration = nil
	s.UpdatedAt = now
}

// FormatTimeRemaining returns time remaining in MM:SS format
func (s *Session) FormatTimeRemaining() string {
	return formatDuration(s.TimeRemaining())
}

// FormatElapsedTime returns elapsed time in MM:SS format
func (s *Session) FormatElapsedTime() string {
	return formatDuration(s.ElapsedTime())
}

// FormatPlannedDuration returns planned duration in MM:SS format
func (s *Session) FormatPlannedDuration() string {
	return formatDuration(s.PlannedDuration)
}

// GetPhaseDisplay returns a human-readable phase description
func (s *Session) GetPhaseDisplay() string {
	switch s.Type {
	case SessionTypeWork:
		return "Work Session"
	case SessionTypeShortBreak:
		return "Short Break"
	case SessionTypeLongBreak:
		return "Long Break"
	default:
		return "Unknown Session"
	}
}

// Validate checks if the session is in a valid state
func (s *Session) Validate() error {
	if s.ID == "" {
		return NewDomainError(ErrInvalidSession, "session ID cannot be empty")
	}

	if s.CycleID == "" {
		return NewDomainError(ErrInvalidSession, "cycle ID cannot be empty")
	}

	if s.PlannedDuration <= 0 {
		return NewDomainError(ErrInvalidSession, "planned duration must be positive")
	}

	if s.StartTime.IsZero() {
		return NewDomainError(ErrInvalidSession, "start time cannot be zero")
	}

	if s.EndTime != nil && s.EndTime.Before(s.StartTime) {
		return NewDomainError(ErrInvalidSession, "end time cannot be before start time")
	}

	return nil
}

// Clone creates a deep copy of the session
func (s *Session) Clone() *Session {
	clone := *s

	if s.EndTime != nil {
		endTime := *s.EndTime
		clone.EndTime = &endTime
	}

	if s.ActualDuration != nil {
		actualDuration := *s.ActualDuration
		clone.ActualDuration = &actualDuration
	}

	return &clone
}

// SessionAggregate provides aggregate operations for sessions
type SessionAggregate struct {
	sessions []*Session
}

// NewSessionAggregate creates a new session aggregate
func NewSessionAggregate(sessions []*Session) *SessionAggregate {
	return &SessionAggregate{sessions: sessions}
}

// TotalWorkTime calculates total work time across all sessions
func (sa *SessionAggregate) TotalWorkTime() time.Duration {
	total := time.Duration(0)
	for _, session := range sa.sessions {
		if session.Type == SessionTypeWork && session.Phase == SessionStatusCompleted {
			if session.ActualDuration != nil {
				total += *session.ActualDuration
			} else {
				total += session.PlannedDuration
			}
		}
	}
	return total
}

// TotalBreakTime calculates total break time across all sessions
func (sa *SessionAggregate) TotalBreakTime() time.Duration {
	total := time.Duration(0)
	for _, session := range sa.sessions {
		if (session.Type == SessionTypeShortBreak || session.Type == SessionTypeLongBreak) &&
		   session.Phase == SessionStatusCompleted {
			if session.ActualDuration != nil {
				total += *session.ActualDuration
			} else {
				total += session.PlannedDuration
			}
		}
	}
	return total
}

// CompletedWorkSessions returns count of completed work sessions
func (sa *SessionAggregate) CompletedWorkSessions() int {
	count := 0
	for _, session := range sa.sessions {
		if session.Type == SessionTypeWork && session.Phase == SessionStatusCompleted {
			count++
		}
	}
	return count
}

// CompletedBreakSessions returns count of completed break sessions
func (sa *SessionAggregate) CompletedBreakSessions() int {
	count := 0
	for _, session := range sa.sessions {
		if (session.Type == SessionTypeShortBreak || session.Type == SessionTypeLongBreak) &&
		   session.Phase == SessionStatusCompleted {
			count++
		}
	}
	return count
}

// InProgressSessions returns count of sessions in progress
func (sa *SessionAggregate) InProgressSessions() int {
	count := 0
	for _, session := range sa.sessions {
		if session.Phase == SessionStatusActive {
			count++
		}
	}
	return count
}

// TotalSessions returns total count of all sessions
func (sa *SessionAggregate) TotalSessions() int {
	return len(sa.sessions)
}

// CompletionRate calculates the completion rate (completed / total)
func (sa *SessionAggregate) CompletionRate() float64 {
	total := sa.TotalSessions()
	if total == 0 {
		return 0.0
	}

	completed := 0
	for _, session := range sa.sessions {
		if session.Phase == SessionStatusCompleted {
			completed++
		}
	}

	return float64(completed) / float64(total)
}

// AverageSessionDuration calculates average duration of completed sessions
func (sa *SessionAggregate) AverageSessionDuration() time.Duration {
	totalDuration := time.Duration(0)
	count := 0

	for _, session := range sa.sessions {
		if session.Phase == SessionStatusCompleted && session.ActualDuration != nil {
			totalDuration += *session.ActualDuration
			count++
		}
	}

	if count == 0 {
		return 0
	}

	return totalDuration / time.Duration(count)
}

// CurrentStreak calculates consecutive completed sessions from the end
func (sa *SessionAggregate) CurrentStreak() int {
	streak := 0

	// Go through sessions in reverse order (most recent first)
	for i := len(sa.sessions) - 1; i >= 0; i-- {
		session := sa.sessions[i]
		if session.Phase == SessionStatusCompleted {
			streak++
		} else if session.Phase == SessionStatusInterrupted {
			// Interrupted session breaks the streak
			break
		}
		// Active sessions don't break the streak yet
	}

	return streak
}

// Helper function to format duration as MM:SS
func formatDuration(d time.Duration) string {
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}