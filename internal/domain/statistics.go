package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Statistics represents calculated statistics for a specific time period
type Statistics struct {
	ID                       string           `json:"id"`
	Date                     time.Time        `json:"date"`                        // The date this statistic is for
	PeriodType              StatisticsPeriod `json:"period_type"`                 // daily, weekly, monthly, all_time
	WorkTimeSeconds         int64            `json:"work_time_seconds"`           // Total work time in seconds
	BreakTimeSeconds        int64            `json:"break_time_seconds"`          // Total break time in seconds
	WorkSessionsCompleted   int              `json:"work_sessions_completed"`     // Number of completed work sessions
	WorkSessionsInProgress  int              `json:"work_sessions_in_progress"`   // Number of work sessions in progress
	BreakSessionsCompleted  int              `json:"break_sessions_completed"`    // Number of completed break sessions
	CyclesCompleted         int              `json:"cycles_completed"`            // Number of completed cycles
	CompletionRate          float64          `json:"completion_rate"`             // Percentage of sessions completed
	CurrentStreak           int              `json:"current_streak"`              // Current streak of completed sessions
	TotalSessionsEver       int              `json:"total_sessions_ever"`         // Total sessions attempted
	CreatedAt              time.Time        `json:"created_at"`
	UpdatedAt              time.Time        `json:"updated_at"`
}

// NewStatistics creates a new statistics record for the given date and period
func NewStatistics(date time.Time, periodType StatisticsPeriod) *Statistics {
	now := time.Now()

	return &Statistics{
		ID:                       uuid.New().String(),
		Date:                     date,
		PeriodType:              periodType,
		WorkTimeSeconds:         0,
		BreakTimeSeconds:        0,
		WorkSessionsCompleted:   0,
		WorkSessionsInProgress:  0,
		BreakSessionsCompleted:  0,
		CyclesCompleted:         0,
		CompletionRate:          0.0,
		CurrentStreak:           0,
		TotalSessionsEver:       0,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
}

// GetWorkTime returns work time as a duration
func (s *Statistics) GetWorkTime() time.Duration {
	return time.Duration(s.WorkTimeSeconds) * time.Second
}

// GetBreakTime returns break time as a duration
func (s *Statistics) GetBreakTime() time.Duration {
	return time.Duration(s.BreakTimeSeconds) * time.Second
}

// GetTotalTime returns total time (work + break) as a duration
func (s *Statistics) GetTotalTime() time.Duration {
	return s.GetWorkTime() + s.GetBreakTime()
}

// SetWorkTime sets work time from a duration
func (s *Statistics) SetWorkTime(duration time.Duration) {
	s.WorkTimeSeconds = int64(duration.Seconds())
	s.UpdatedAt = time.Now()
}

// SetBreakTime sets break time from a duration
func (s *Statistics) SetBreakTime(duration time.Duration) {
	s.BreakTimeSeconds = int64(duration.Seconds())
	s.UpdatedAt = time.Now()
}

// AddWorkTime adds work time to the current total
func (s *Statistics) AddWorkTime(duration time.Duration) {
	s.WorkTimeSeconds += int64(duration.Seconds())
	s.UpdatedAt = time.Now()
}

// AddBreakTime adds break time to the current total
func (s *Statistics) AddBreakTime(duration time.Duration) {
	s.BreakTimeSeconds += int64(duration.Seconds())
	s.UpdatedAt = time.Now()
}

// IncrementWorkSessionsCompleted adds one to completed work sessions
func (s *Statistics) IncrementWorkSessionsCompleted() {
	s.WorkSessionsCompleted++
	s.TotalSessionsEver++
	s.UpdatedAt = time.Now()
	s.RecalculateCompletionRate()
}

// IncrementBreakSessionsCompleted adds one to completed break sessions
func (s *Statistics) IncrementBreakSessionsCompleted() {
	s.BreakSessionsCompleted++
	s.UpdatedAt = time.Now()
}

// IncrementCyclesCompleted adds one to completed cycles
func (s *Statistics) IncrementCyclesCompleted() {
	s.CyclesCompleted++
	s.UpdatedAt = time.Now()
}

// SetWorkSessionsInProgress sets the number of work sessions in progress
func (s *Statistics) SetWorkSessionsInProgress(count int) {
	s.WorkSessionsInProgress = count
	s.UpdatedAt = time.Now()
	s.RecalculateCompletionRate()
}

// RecalculateCompletionRate recalculates the completion rate based on current data
func (s *Statistics) RecalculateCompletionRate() {
	totalAttempts := s.WorkSessionsCompleted + s.WorkSessionsInProgress
	if totalAttempts == 0 {
		s.CompletionRate = 0.0
	} else {
		s.CompletionRate = float64(s.WorkSessionsCompleted) / float64(totalAttempts)
	}
}

// SetCurrentStreak sets the current streak
func (s *Statistics) SetCurrentStreak(streak int) {
	s.CurrentStreak = streak
	s.UpdatedAt = time.Now()
}

// SetTotalSessionsEver sets the total sessions ever attempted
func (s *Statistics) SetTotalSessionsEver(total int) {
	s.TotalSessionsEver = total
	s.UpdatedAt = time.Now()
}

// FormatWorkTime returns work time in HH:MM:SS format
func (s *Statistics) FormatWorkTime() string {
	return formatDurationLong(s.GetWorkTime())
}

// FormatBreakTime returns break time in HH:MM:SS format
func (s *Statistics) FormatBreakTime() string {
	return formatDurationLong(s.GetBreakTime())
}

// FormatTotalTime returns total time in HH:MM:SS format
func (s *Statistics) FormatTotalTime() string {
	return formatDurationLong(s.GetTotalTime())
}

// FormatCompletionRate returns completion rate as a percentage string
func (s *Statistics) FormatCompletionRate() string {
	return fmt.Sprintf("%.1f%%", s.CompletionRate*100)
}

// GetCurrentCycleProgress returns current cycle progress description
func (s *Statistics) GetCurrentCycleProgress() string {
	if s.CyclesCompleted == 0 && s.WorkSessionsCompleted == 0 {
		return "0/4"
	}

	// Calculate current cycle progress
	currentCycleWorkSessions := s.WorkSessionsCompleted % 4
	if currentCycleWorkSessions == 0 && s.WorkSessionsCompleted > 0 {
		// Just completed a cycle
		return "4/4"
	}

	return fmt.Sprintf("%d/4", currentCycleWorkSessions)
}

// GetAverageSessionDuration returns average session duration as a string
func (s *Statistics) GetAverageSessionDuration() string {
	if s.WorkSessionsCompleted == 0 {
		return "0:00"
	}

	averageSeconds := s.WorkTimeSeconds / int64(s.WorkSessionsCompleted)
	avgDuration := time.Duration(averageSeconds) * time.Second
	return formatDuration(avgDuration)
}

// Validate checks if the statistics are in a valid state
func (s *Statistics) Validate() error {
	if s.ID == "" {
		return NewDomainError(ErrInvalidStatistics, "statistics ID cannot be empty")
	}

	if s.Date.IsZero() {
		return NewDomainError(ErrInvalidStatistics, "date cannot be zero")
	}

	if !s.PeriodType.IsValid() {
		return NewDomainError(ErrInvalidStatisticsPeriod, "invalid statistics period")
	}

	if s.WorkTimeSeconds < 0 {
		return NewDomainError(ErrInvalidStatistics, "work time cannot be negative")
	}

	if s.BreakTimeSeconds < 0 {
		return NewDomainError(ErrInvalidStatistics, "break time cannot be negative")
	}

	if s.WorkSessionsCompleted < 0 {
		return NewDomainError(ErrInvalidStatistics, "work sessions completed cannot be negative")
	}

	if s.WorkSessionsInProgress < 0 {
		return NewDomainError(ErrInvalidStatistics, "work sessions in progress cannot be negative")
	}

	if s.WorkSessionsInProgress > 1 {
		return NewDomainError(ErrInvalidStatistics, "cannot have more than 1 session in progress")
	}

	if s.BreakSessionsCompleted < 0 {
		return NewDomainError(ErrInvalidStatistics, "break sessions completed cannot be negative")
	}

	if s.CyclesCompleted < 0 {
		return NewDomainError(ErrInvalidStatistics, "cycles completed cannot be negative")
	}

	if s.CompletionRate < 0.0 || s.CompletionRate > 1.0 {
		return NewDomainError(ErrInvalidStatistics, "completion rate must be between 0.0 and 1.0")
	}

	if s.CurrentStreak < 0 {
		return NewDomainError(ErrInvalidStatistics, "current streak cannot be negative")
	}

	if s.TotalSessionsEver < 0 {
		return NewDomainError(ErrInvalidStatistics, "total sessions ever cannot be negative")
	}

	return nil
}

// Clone creates a deep copy of the statistics
func (s *Statistics) Clone() *Statistics {
	clone := *s
	return &clone
}

// StatisticsBuilder helps build statistics from session and cycle data
type StatisticsBuilder struct {
	sessions []*Session
	cycles   []*Cycle
	date     time.Time
	period   StatisticsPeriod
}

// NewStatisticsBuilder creates a new statistics builder
func NewStatisticsBuilder(date time.Time, period StatisticsPeriod) *StatisticsBuilder {
	return &StatisticsBuilder{
		sessions: make([]*Session, 0),
		cycles:   make([]*Cycle, 0),
		date:     date,
		period:   period,
	}
}

// AddSession adds a session to be included in statistics calculation
func (sb *StatisticsBuilder) AddSession(session *Session) *StatisticsBuilder {
	sb.sessions = append(sb.sessions, session)
	return sb
}

// AddSessions adds multiple sessions to be included in statistics calculation
func (sb *StatisticsBuilder) AddSessions(sessions []*Session) *StatisticsBuilder {
	sb.sessions = append(sb.sessions, sessions...)
	return sb
}

// AddCycle adds a cycle to be included in statistics calculation
func (sb *StatisticsBuilder) AddCycle(cycle *Cycle) *StatisticsBuilder {
	sb.cycles = append(sb.cycles, cycle)
	return sb
}

// AddCycles adds multiple cycles to be included in statistics calculation
func (sb *StatisticsBuilder) AddCycles(cycles []*Cycle) *StatisticsBuilder {
	sb.cycles = append(sb.cycles, cycles...)
	return sb
}

// Build calculates and returns the statistics
func (sb *StatisticsBuilder) Build() *Statistics {
	stats := NewStatistics(sb.date, sb.period)

	// Calculate from sessions
	sessionAgg := NewSessionAggregate(sb.sessions)
	stats.SetWorkTime(sessionAgg.TotalWorkTime())
	stats.SetBreakTime(sessionAgg.TotalBreakTime())
	stats.WorkSessionsCompleted = sessionAgg.CompletedWorkSessions()
	stats.BreakSessionsCompleted = sessionAgg.CompletedBreakSessions()
	stats.WorkSessionsInProgress = sessionAgg.InProgressSessions()
	stats.TotalSessionsEver = sessionAgg.TotalSessions()
	stats.CurrentStreak = sessionAgg.CurrentStreak()

	// Calculate from cycles
	cycleAgg := NewCycleAggregate(sb.cycles)
	stats.CyclesCompleted = cycleAgg.TotalCyclesCompleted()

	// Recalculate completion rate
	stats.RecalculateCompletionRate()

	return stats
}

// StatisticsAggregate provides aggregate operations for multiple statistics
type StatisticsAggregate struct {
	statistics []*Statistics
}

// NewStatisticsAggregate creates a new statistics aggregate
func NewStatisticsAggregate(statistics []*Statistics) *StatisticsAggregate {
	return &StatisticsAggregate{statistics: statistics}
}

// GetTotalWorkTime returns total work time across all statistics
func (sa *StatisticsAggregate) GetTotalWorkTime() time.Duration {
	total := time.Duration(0)
	for _, stat := range sa.statistics {
		total += stat.GetWorkTime()
	}
	return total
}

// GetTotalBreakTime returns total break time across all statistics
func (sa *StatisticsAggregate) GetTotalBreakTime() time.Duration {
	total := time.Duration(0)
	for _, stat := range sa.statistics {
		total += stat.GetBreakTime()
	}
	return total
}

// GetTotalSessionsCompleted returns total completed sessions across all statistics
func (sa *StatisticsAggregate) GetTotalSessionsCompleted() int {
	total := 0
	for _, stat := range sa.statistics {
		total += stat.WorkSessionsCompleted
	}
	return total
}

// GetTotalCyclesCompleted returns total completed cycles across all statistics
func (sa *StatisticsAggregate) GetTotalCyclesCompleted() int {
	total := 0
	for _, stat := range sa.statistics {
		total += stat.CyclesCompleted
	}
	return total
}

// GetOverallCompletionRate calculates overall completion rate across all statistics
func (sa *StatisticsAggregate) GetOverallCompletionRate() float64 {
	totalCompleted := 0
	totalAttempted := 0

	for _, stat := range sa.statistics {
		totalCompleted += stat.WorkSessionsCompleted
		totalAttempted += stat.TotalSessionsEver
	}

	if totalAttempted == 0 {
		return 0.0
	}

	return float64(totalCompleted) / float64(totalAttempted)
}

// GetMaxStreak returns the maximum streak across all statistics
func (sa *StatisticsAggregate) GetMaxStreak() int {
	maxStreak := 0
	for _, stat := range sa.statistics {
		if stat.CurrentStreak > maxStreak {
			maxStreak = stat.CurrentStreak
		}
	}
	return maxStreak
}

// GetPeriodStatistics returns statistics for a specific period
func (sa *StatisticsAggregate) GetPeriodStatistics(period StatisticsPeriod) []*Statistics {
	result := make([]*Statistics, 0)
	for _, stat := range sa.statistics {
		if stat.PeriodType == period {
			result = append(result, stat)
		}
	}
	return result
}

// Helper function to format duration in HH:MM:SS format
func formatDurationLong(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
}

// LiveSessionInfo represents information about a currently active session
type LiveSessionInfo struct {
	Type          SessionType   `json:"type"`
	TimeRemaining time.Duration `json:"time_remaining"`
	ElapsedTime   time.Duration `json:"elapsed_time"`
}

// FormatTimeRemaining returns time remaining in MM:SS format
func (lsi *LiveSessionInfo) FormatTimeRemaining() string {
	return formatDuration(lsi.TimeRemaining)
}

// FormatElapsedTime returns elapsed time in MM:SS format
func (lsi *LiveSessionInfo) FormatElapsedTime() string {
	return formatDuration(lsi.ElapsedTime)
}

// StatisticsWithLiveSession combines statistics with live session information
type StatisticsWithLiveSession struct {
	*Statistics
	LiveSession *LiveSessionInfo `json:"live_session,omitempty"`
}

// NewStatisticsWithLiveSession creates statistics with live session info
func NewStatisticsWithLiveSession(stats *Statistics, liveSession *LiveSessionInfo) *StatisticsWithLiveSession {
	return &StatisticsWithLiveSession{
		Statistics:  stats,
		LiveSession: liveSession,
	}
}