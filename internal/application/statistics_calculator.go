package application

import (
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// StatisticsRepository defines the interface for statistics persistence
type StatisticsRepository interface {
	Save(stats *domain.Statistics) error
	FindByDateAndPeriod(date time.Time, period domain.StatisticsPeriod) (*domain.Statistics, error)
	Update(stats *domain.Statistics) error
	Delete(id string) error
	FindByPeriod(period domain.StatisticsPeriod) ([]*domain.Statistics, error)
	FindByDateRange(start, end time.Time, period domain.StatisticsPeriod) ([]*domain.Statistics, error)
}

// StatisticsCalculator calculates and manages statistics
type StatisticsCalculator struct {
	statsRepo       StatisticsRepository
	sessionManager  *SessionManager
	cycleManager    *CycleManager
	appStateManager *domain.AppStateManager
}

// NewStatisticsCalculator creates a new statistics calculator
func NewStatisticsCalculator(
	statsRepo StatisticsRepository,
	sessionManager *SessionManager,
	cycleManager *CycleManager,
	appStateManager *domain.AppStateManager,
) *StatisticsCalculator {
	return &StatisticsCalculator{
		statsRepo:       statsRepo,
		sessionManager:  sessionManager,
		cycleManager:    cycleManager,
		appStateManager: appStateManager,
	}
}

// CalculateStatistics calculates statistics for a specific date and period
func (sc *StatisticsCalculator) CalculateStatistics(date time.Time, period domain.StatisticsPeriod) (*domain.Statistics, error) {
	// Get date range for the period
	start, end := sc.getDateRangeForPeriod(date, period)

	// Get sessions for the period
	sessions, err := sc.sessionManager.GetSessionsByDateRange(start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get sessions: %w", err)
	}

	// Get cycles for the period
	cycles, err := sc.cycleManager.GetCyclesByDateRange(start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get cycles: %w", err)
	}

	// Build statistics using the builder
	builder := domain.NewStatisticsBuilder(date, period)
	builder.AddSessions(sessions).AddCycles(cycles)

	stats := builder.Build()

	// Add live session information if there's an active session
	if activeSession, err := sc.sessionManager.GetActiveSession(); err == nil && activeSession != nil {
		// Update work sessions in progress
		stats.SetWorkSessionsInProgress(1)
	}

	return stats, nil
}

// GetTodayStatistics returns statistics for today
func (sc *StatisticsCalculator) GetTodayStatistics() (*domain.Statistics, error) {
	today := time.Now()
	return sc.CalculateStatistics(today, domain.StatisticsPeriodDaily)
}

// GetWeekStatistics returns statistics for the current week
func (sc *StatisticsCalculator) GetWeekStatistics() (*domain.Statistics, error) {
	now := time.Now()
	// Use Monday as start of week
	startOfWeek := now.AddDate(0, 0, -int(now.Weekday())+1)
	return sc.CalculateStatistics(startOfWeek, domain.StatisticsPeriodWeekly)
}

// GetMonthStatistics returns statistics for the current month
func (sc *StatisticsCalculator) GetMonthStatistics() (*domain.Statistics, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return sc.CalculateStatistics(startOfMonth, domain.StatisticsPeriodMonthly)
}

// GetAllTimeStatistics returns statistics for all time
func (sc *StatisticsCalculator) GetAllTimeStatistics() (*domain.Statistics, error) {
	// Use a very early date for all-time statistics
	allTimeStart := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	return sc.CalculateStatistics(allTimeStart, domain.StatisticsPeriodAllTime)
}

// GetStatisticsWithLiveSession returns statistics with live session information
func (sc *StatisticsCalculator) GetStatisticsWithLiveSession(date time.Time, period domain.StatisticsPeriod) (*domain.StatisticsWithLiveSession, error) {
	stats, err := sc.CalculateStatistics(date, period)
	if err != nil {
		return nil, err
	}

	// Check for active session
	activeSession, err := sc.sessionManager.GetActiveSession()
	if err != nil || activeSession == nil {
		return domain.NewStatisticsWithLiveSession(stats, nil), nil
	}

	// Create live session info
	liveSession := &domain.LiveSessionInfo{
		Type:          activeSession.Type,
		TimeRemaining: activeSession.TimeRemaining(),
		ElapsedTime:   activeSession.ElapsedTime(),
	}

	return domain.NewStatisticsWithLiveSession(stats, liveSession), nil
}

// GetTodayStatisticsWithLiveSession returns today's statistics with live session info
func (sc *StatisticsCalculator) GetTodayStatisticsWithLiveSession() (*domain.StatisticsWithLiveSession, error) {
	today := time.Now()
	return sc.GetStatisticsWithLiveSession(today, domain.StatisticsPeriodDaily)
}

// UpdateStatisticsAfterSessionCompletion updates statistics after a session is completed
func (sc *StatisticsCalculator) UpdateStatisticsAfterSessionCompletion(session *domain.Session) error {
	// Update daily statistics
	dailyStats, err := sc.getOrCreateStatistics(session.StartTime, domain.StatisticsPeriodDaily)
	if err != nil {
		return fmt.Errorf("failed to get daily statistics: %w", err)
	}

	if session.Type == domain.SessionTypeWork {
		dailyStats.IncrementWorkSessionsCompleted()
		if session.ActualDuration != nil {
			dailyStats.AddWorkTime(*session.ActualDuration)
		} else {
			dailyStats.AddWorkTime(session.PlannedDuration)
		}
	} else {
		dailyStats.IncrementBreakSessionsCompleted()
		if session.ActualDuration != nil {
			dailyStats.AddBreakTime(*session.ActualDuration)
		} else {
			dailyStats.AddBreakTime(session.PlannedDuration)
		}
	}

	if err := sc.saveOrUpdateStatistics(dailyStats); err != nil {
		return fmt.Errorf("failed to save daily statistics: %w", err)
	}

	// Update weekly statistics
	weekStart := sc.getWeekStart(session.StartTime)
	weeklyStats, err := sc.getOrCreateStatistics(weekStart, domain.StatisticsPeriodWeekly)
	if err != nil {
		return fmt.Errorf("failed to get weekly statistics: %w", err)
	}

	if session.Type == domain.SessionTypeWork {
		weeklyStats.IncrementWorkSessionsCompleted()
		if session.ActualDuration != nil {
			weeklyStats.AddWorkTime(*session.ActualDuration)
		} else {
			weeklyStats.AddWorkTime(session.PlannedDuration)
		}
	} else {
		weeklyStats.IncrementBreakSessionsCompleted()
		if session.ActualDuration != nil {
			weeklyStats.AddBreakTime(*session.ActualDuration)
		} else {
			weeklyStats.AddBreakTime(session.PlannedDuration)
		}
	}

	if err := sc.saveOrUpdateStatistics(weeklyStats); err != nil {
		return fmt.Errorf("failed to save weekly statistics: %w", err)
	}

	// Update monthly statistics
	monthStart := sc.getMonthStart(session.StartTime)
	monthlyStats, err := sc.getOrCreateStatistics(monthStart, domain.StatisticsPeriodMonthly)
	if err != nil {
		return fmt.Errorf("failed to get monthly statistics: %w", err)
	}

	if session.Type == domain.SessionTypeWork {
		monthlyStats.IncrementWorkSessionsCompleted()
		if session.ActualDuration != nil {
			monthlyStats.AddWorkTime(*session.ActualDuration)
		} else {
			monthlyStats.AddWorkTime(session.PlannedDuration)
		}
	} else {
		monthlyStats.IncrementBreakSessionsCompleted()
		if session.ActualDuration != nil {
			monthlyStats.AddBreakTime(*session.ActualDuration)
		} else {
			monthlyStats.AddBreakTime(session.PlannedDuration)
		}
	}

	if err := sc.saveOrUpdateStatistics(monthlyStats); err != nil {
		return fmt.Errorf("failed to save monthly statistics: %w", err)
	}

	// Update all-time statistics
	allTimeStart := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	allTimeStats, err := sc.getOrCreateStatistics(allTimeStart, domain.StatisticsPeriodAllTime)
	if err != nil {
		return fmt.Errorf("failed to get all-time statistics: %w", err)
	}

	if session.Type == domain.SessionTypeWork {
		allTimeStats.IncrementWorkSessionsCompleted()
		if session.ActualDuration != nil {
			allTimeStats.AddWorkTime(*session.ActualDuration)
		} else {
			allTimeStats.AddWorkTime(session.PlannedDuration)
		}
	} else {
		allTimeStats.IncrementBreakSessionsCompleted()
		if session.ActualDuration != nil {
			allTimeStats.AddBreakTime(*session.ActualDuration)
		} else {
			allTimeStats.AddBreakTime(session.PlannedDuration)
		}
	}

	if err := sc.saveOrUpdateStatistics(allTimeStats); err != nil {
		return fmt.Errorf("failed to save all-time statistics: %w", err)
	}

	return nil
}

// UpdateStatisticsAfterCycleCompletion updates statistics after a cycle is completed
func (sc *StatisticsCalculator) UpdateStatisticsAfterCycleCompletion(cycle *domain.Cycle) error {
	cycleDate := cycle.StartTime

	// Update daily statistics
	dailyStats, err := sc.getOrCreateStatistics(cycleDate, domain.StatisticsPeriodDaily)
	if err != nil {
		return fmt.Errorf("failed to get daily statistics: %w", err)
	}
	dailyStats.IncrementCyclesCompleted()
	if err := sc.saveOrUpdateStatistics(dailyStats); err != nil {
		return fmt.Errorf("failed to save daily statistics: %w", err)
	}

	// Update weekly statistics
	weekStart := sc.getWeekStart(cycleDate)
	weeklyStats, err := sc.getOrCreateStatistics(weekStart, domain.StatisticsPeriodWeekly)
	if err != nil {
		return fmt.Errorf("failed to get weekly statistics: %w", err)
	}
	weeklyStats.IncrementCyclesCompleted()
	if err := sc.saveOrUpdateStatistics(weeklyStats); err != nil {
		return fmt.Errorf("failed to save weekly statistics: %w", err)
	}

	// Update monthly statistics
	monthStart := sc.getMonthStart(cycleDate)
	monthlyStats, err := sc.getOrCreateStatistics(monthStart, domain.StatisticsPeriodMonthly)
	if err != nil {
		return fmt.Errorf("failed to get monthly statistics: %w", err)
	}
	monthlyStats.IncrementCyclesCompleted()
	if err := sc.saveOrUpdateStatistics(monthlyStats); err != nil {
		return fmt.Errorf("failed to save monthly statistics: %w", err)
	}

	// Update all-time statistics
	allTimeStart := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	allTimeStats, err := sc.getOrCreateStatistics(allTimeStart, domain.StatisticsPeriodAllTime)
	if err != nil {
		return fmt.Errorf("failed to get all-time statistics: %w", err)
	}
	allTimeStats.IncrementCyclesCompleted()
	if err := sc.saveOrUpdateStatistics(allTimeStats); err != nil {
		return fmt.Errorf("failed to save all-time statistics: %w", err)
	}

	return nil
}

// RecalculateStreak recalculates the current streak for a specific period
func (sc *StatisticsCalculator) RecalculateStreak(date time.Time, period domain.StatisticsPeriod) error {
	// Get recent sessions to calculate streak
	endDate := date.Add(24 * time.Hour)
	startDate := endDate.AddDate(0, 0, -30) // Look back 30 days for streak calculation

	sessions, err := sc.sessionManager.GetSessionsByDateRange(startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to get sessions for streak calculation: %w", err)
	}

	// Calculate streak using session aggregate
	sessionAgg := domain.NewSessionAggregate(sessions)
	streak := sessionAgg.CurrentStreak()

	// Update statistics with new streak
	stats, err := sc.getOrCreateStatistics(date, period)
	if err != nil {
		return fmt.Errorf("failed to get statistics: %w", err)
	}

	stats.SetCurrentStreak(streak)

	return sc.saveOrUpdateStatistics(stats)
}

// GetStatisticsByPeriod returns statistics for a specific period
func (sc *StatisticsCalculator) GetStatisticsByPeriod(period domain.StatisticsPeriod) ([]*domain.Statistics, error) {
	return sc.statsRepo.FindByPeriod(period)
}

// GetStatisticsByDateRange returns statistics within a date range for a specific period
func (sc *StatisticsCalculator) GetStatisticsByDateRange(start, end time.Time, period domain.StatisticsPeriod) ([]*domain.Statistics, error) {
	return sc.statsRepo.FindByDateRange(start, end, period)
}

// DeleteStatistics deletes statistics by ID
func (sc *StatisticsCalculator) DeleteStatistics(id string) error {
	return sc.statsRepo.Delete(id)
}

// Helper methods

// getOrCreateStatistics gets existing statistics or creates new ones
func (sc *StatisticsCalculator) getOrCreateStatistics(date time.Time, period domain.StatisticsPeriod) (*domain.Statistics, error) {
	// Try to find existing statistics
	stats, err := sc.statsRepo.FindByDateAndPeriod(date, period)
	if err == nil && stats != nil {
		return stats, nil
	}

	// Create new statistics
	return domain.NewStatistics(date, period), nil
}

// saveOrUpdateStatistics saves new statistics or updates existing ones
func (sc *StatisticsCalculator) saveOrUpdateStatistics(stats *domain.Statistics) error {
	// Validate statistics
	if err := stats.Validate(); err != nil {
		return err
	}

	// Try to find existing statistics first
	existing, err := sc.statsRepo.FindByDateAndPeriod(stats.Date, stats.PeriodType)
	if err == nil && existing != nil {
		// Update existing
		return sc.statsRepo.Update(stats)
	}

	// Save new
	return sc.statsRepo.Save(stats)
}

// getDateRangeForPeriod returns the start and end dates for a period
func (sc *StatisticsCalculator) getDateRangeForPeriod(date time.Time, period domain.StatisticsPeriod) (time.Time, time.Time) {
	switch period {
	case domain.StatisticsPeriodDaily:
		start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		end := start.Add(24 * time.Hour)
		return start, end

	case domain.StatisticsPeriodWeekly:
		// Start from Monday
		start := date.AddDate(0, 0, -int(date.Weekday())+1)
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, date.Location())
		end := start.Add(7 * 24 * time.Hour)
		return start, end

	case domain.StatisticsPeriodMonthly:
		start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
		end := start.AddDate(0, 1, 0)
		return start, end

	case domain.StatisticsPeriodAllTime:
		start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		end := time.Now().Add(24 * time.Hour)
		return start, end

	default:
		// Default to daily
		start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		end := start.Add(24 * time.Hour)
		return start, end
	}
}

// getWeekStart returns the start of the week for a given date
func (sc *StatisticsCalculator) getWeekStart(date time.Time) time.Time {
	// Start from Monday
	start := date.AddDate(0, 0, -int(date.Weekday())+1)
	return time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, date.Location())
}

// getMonthStart returns the start of the month for a given date
func (sc *StatisticsCalculator) getMonthStart(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
}

// CalculateGlobalStatistics calculates overall statistics across all periods
func (sc *StatisticsCalculator) CalculateGlobalStatistics() (*domain.StatisticsAggregate, error) {
	// Get all-time statistics
	allTimeStats, err := sc.GetAllTimeStatistics()
	if err != nil {
		return nil, fmt.Errorf("failed to get all-time statistics: %w", err)
	}

	// Create aggregate with single all-time statistics
	return domain.NewStatisticsAggregate([]*domain.Statistics{allTimeStats}), nil
}