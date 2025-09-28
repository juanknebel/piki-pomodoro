package application

import (
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// SessionRepository defines the interface for session persistence
type SessionRepository interface {
	Save(session *domain.Session) error
	FindByID(id string) (*domain.Session, error)
	FindActiveSession() (*domain.Session, error)
	FindInterruptedSession() (*domain.Session, error)
	FindByCycleID(cycleID string) ([]*domain.Session, error)
	Update(session *domain.Session) error
	Delete(id string) error
	FindByDateRange(start, end time.Time) ([]*domain.Session, error)
}

// SessionManager manages session lifecycle and business logic
type SessionManager struct {
	sessionRepo SessionRepository
	cycleManager *CycleManager
	appStateManager *domain.AppStateManager
}

// NewSessionManager creates a new session manager
func NewSessionManager(sessionRepo SessionRepository, cycleManager *CycleManager, appStateManager *domain.AppStateManager) *SessionManager {
	return &SessionManager{
		sessionRepo: sessionRepo,
		cycleManager: cycleManager,
		appStateManager: appStateManager,
	}
}

// StartSession starts a new pomodoro session with optional custom duration
func (sm *SessionManager) StartSession(sessionType domain.SessionType, customDuration ...time.Duration) (*domain.Session, error) {
	// Check if there's already an active session
	if activeSession, err := sm.sessionRepo.FindActiveSession(); err == nil && activeSession != nil {
		return nil, domain.ErrSessionInProgressError()
	}

	// Get or create current cycle
	cycle, err := sm.cycleManager.GetOrCreateCurrentCycle()
	if err != nil {
		return nil, fmt.Errorf("failed to get current cycle: %w", err)
	}

	// Note: For simplified Pomodoro timer, we don't validate transitions
	// The CLI manages the flow: work -> break -> work -> break...

	// Create new session
	session := domain.NewSession(sessionType, cycle.ID)

	// Apply custom duration if provided
	if len(customDuration) > 0 && customDuration[0] > 0 {
		session.PlannedDuration = customDuration[0]
	}

	// Validate session
	if err := session.Validate(); err != nil {
		return nil, err
	}

	// Save session
	if err := sm.sessionRepo.Save(session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	// Update cycle with new session
	if err := cycle.StartSession(session.ID, sessionType); err != nil {
		return nil, fmt.Errorf("failed to start session in cycle: %w", err)
	}

	if err := sm.cycleManager.UpdateCycle(cycle); err != nil {
		return nil, fmt.Errorf("failed to update cycle: %w", err)
	}

	// Update app state
	sm.appStateManager.SetCurrentSessionID(session.ID)
	sm.appStateManager.SetCurrentCycleID(cycle.ID)

	return session, nil
}

// StopSession stops the currently active session
func (sm *SessionManager) StopSession(saveForResumption bool) (*domain.Session, error) {
	// Find active session
	activeSession, err := sm.sessionRepo.FindActiveSession()
	if err != nil {
		return nil, fmt.Errorf("failed to find active session: %w", err)
	}

	if activeSession == nil {
		return nil, domain.ErrNoActiveSessionError()
	}

	// Stop the session
	if saveForResumption {
		activeSession.Interrupt()
	} else {
		activeSession.Complete()
	}

	// Update session in repository
	if err := sm.sessionRepo.Update(activeSession); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	// Update cycle
	cycle, err := sm.cycleManager.GetCycleByID(activeSession.CycleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cycle: %w", err)
	}

	if err := cycle.InterruptSession(); err != nil {
		return nil, fmt.Errorf("failed to interrupt session in cycle: %w", err)
	}

	if err := sm.cycleManager.UpdateCycle(cycle); err != nil {
		return nil, fmt.Errorf("failed to update cycle: %w", err)
	}

	// Clear app state if not saving for resumption
	if !saveForResumption {
		sm.appStateManager.SetCurrentSessionID("")
		// Don't clear cycle ID as cycle might continue
	}

	return activeSession, nil
}

// ResumeSession resumes the last interrupted session
func (sm *SessionManager) ResumeSession() (*domain.Session, error) {
	// Check if there's already an active session
	if activeSession, err := sm.sessionRepo.FindActiveSession(); err == nil && activeSession != nil {
		return nil, domain.ErrSessionInProgressError()
	}

	// Find interrupted session
	interruptedSession, err := sm.sessionRepo.FindInterruptedSession()
	if err != nil {
		return nil, fmt.Errorf("failed to find interrupted session: %w", err)
	}

	if interruptedSession == nil {
		return nil, domain.ErrNoInterruptedSessionError()
	}

	// Resume the session
	interruptedSession.Resume()

	// Update session in repository
	if err := sm.sessionRepo.Update(interruptedSession); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	// Update cycle
	cycle, err := sm.cycleManager.GetCycleByID(interruptedSession.CycleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cycle: %w", err)
	}

	if err := cycle.StartSession(interruptedSession.ID, interruptedSession.Type); err != nil {
		return nil, fmt.Errorf("failed to start session in cycle: %w", err)
	}

	if err := sm.cycleManager.UpdateCycle(cycle); err != nil {
		return nil, fmt.Errorf("failed to update cycle: %w", err)
	}

	// Update app state
	sm.appStateManager.SetCurrentSessionID(interruptedSession.ID)
	sm.appStateManager.SetCurrentCycleID(cycle.ID)

	return interruptedSession, nil
}

// CompleteSession marks the current session as completed and handles transitions
func (sm *SessionManager) CompleteSession() (*domain.Session, error) {
	// Find active session
	activeSession, err := sm.sessionRepo.FindActiveSession()
	if err != nil {
		return nil, fmt.Errorf("failed to find active session: %w", err)
	}

	if activeSession == nil {
		return nil, domain.ErrNoActiveSessionError()
	}

	// Check if session is actually complete
	if !activeSession.IsComplete() {
		return nil, domain.NewDomainError(
			domain.ErrInvalidTransition,
			"session has not reached its planned duration",
		)
	}

	// Complete the session
	activeSession.Complete()

	// Update session in repository
	if err := sm.sessionRepo.Update(activeSession); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	// Update cycle based on session type
	cycle, err := sm.cycleManager.GetCycleByID(activeSession.CycleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cycle: %w", err)
	}

	if activeSession.Type == domain.SessionTypeWork {
		if err := cycle.CompleteWorkSession(); err != nil {
			return nil, fmt.Errorf("failed to complete work session in cycle: %w", err)
		}
	} else {
		if err := cycle.CompleteBreakSession(); err != nil {
			return nil, fmt.Errorf("failed to complete break session in cycle: %w", err)
		}
	}

	if err := sm.cycleManager.UpdateCycle(cycle); err != nil {
		return nil, fmt.Errorf("failed to update cycle: %w", err)
	}

	// Clear current session from app state
	sm.appStateManager.SetCurrentSessionID("")

	return activeSession, nil
}

// GetActiveSession returns the currently active session, if any
func (sm *SessionManager) GetActiveSession() (*domain.Session, error) {
	return sm.sessionRepo.FindActiveSession()
}

// GetInterruptedSession returns the interrupted session, if any
func (sm *SessionManager) GetInterruptedSession() (*domain.Session, error) {
	return sm.sessionRepo.FindInterruptedSession()
}

// GetSessionByID returns a session by its ID
func (sm *SessionManager) GetSessionByID(id string) (*domain.Session, error) {
	return sm.sessionRepo.FindByID(id)
}

// GetSessionsByCycleID returns all sessions for a specific cycle
func (sm *SessionManager) GetSessionsByCycleID(cycleID string) ([]*domain.Session, error) {
	return sm.sessionRepo.FindByCycleID(cycleID)
}

// GetSessionsByDateRange returns sessions within a date range
func (sm *SessionManager) GetSessionsByDateRange(start, end time.Time) ([]*domain.Session, error) {
	return sm.sessionRepo.FindByDateRange(start, end)
}

// GetTodaySessions returns sessions for today
func (sm *SessionManager) GetTodaySessions() ([]*domain.Session, error) {
	today := time.Now()
	startOfDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	return sm.sessionRepo.FindByDateRange(startOfDay, endOfDay)
}

// GetWeekSessions returns sessions for the current week
func (sm *SessionManager) GetWeekSessions() ([]*domain.Session, error) {
	now := time.Now()
	startOfWeek := now.AddDate(0, 0, -int(now.Weekday()))
	startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, now.Location())
	endOfWeek := startOfWeek.Add(7 * 24 * time.Hour)

	return sm.sessionRepo.FindByDateRange(startOfWeek, endOfWeek)
}

// GetMonthSessions returns sessions for the current month
func (sm *SessionManager) GetMonthSessions() ([]*domain.Session, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	return sm.sessionRepo.FindByDateRange(startOfMonth, endOfMonth)
}

// GetAllSessions returns all sessions
func (sm *SessionManager) GetAllSessions() ([]*domain.Session, error) {
	// For all-time, we'll use a very early date to current time
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Now().Add(24 * time.Hour)

	return sm.sessionRepo.FindByDateRange(start, end)
}

// HasActiveSession returns true if there's an active session
func (sm *SessionManager) HasActiveSession() bool {
	activeSession, err := sm.sessionRepo.FindActiveSession()
	return err == nil && activeSession != nil
}

// HasInterruptedSession returns true if there's an interrupted session
func (sm *SessionManager) HasInterruptedSession() bool {
	interruptedSession, err := sm.sessionRepo.FindInterruptedSession()
	return err == nil && interruptedSession != nil
}

// DeleteSession deletes a session by ID
func (sm *SessionManager) DeleteSession(id string) error {
	// Get session first to check if it's active
	session, err := sm.sessionRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("failed to find session: %w", err)
	}

	if session.IsActive() {
		return domain.NewDomainError(
			domain.ErrSessionInProgress,
			"cannot delete active session",
		)
	}

	return sm.sessionRepo.Delete(id)
}

// TickActiveSession checks if the active session is complete and handles auto-transitions
func (sm *SessionManager) TickActiveSession() (*domain.Session, bool, error) {
	activeSession, err := sm.sessionRepo.FindActiveSession()
	if err != nil {
		return nil, false, fmt.Errorf("failed to find active session: %w", err)
	}

	if activeSession == nil {
		return nil, false, nil // No active session
	}

	// Check if session is complete
	if activeSession.IsComplete() {
		// Auto-complete the session
		completedSession, err := sm.CompleteSession()
		if err != nil {
			return nil, false, fmt.Errorf("failed to auto-complete session: %w", err)
		}

		return completedSession, true, nil
	}

	return activeSession, false, nil
}

// ValidateTransition validates if a session transition is allowed
func (sm *SessionManager) ValidateTransition(fromType, toType domain.SessionType, cycleID string) error {
	cycle, err := sm.cycleManager.GetCycleByID(cycleID)
	if err != nil {
		return fmt.Errorf("failed to get cycle: %w", err)
	}

	expectedType := cycle.GetNextSessionType()
	if toType != expectedType {
		return domain.NewDomainError(
			domain.ErrInvalidTransition,
			fmt.Sprintf("expected session type %s, got %s", expectedType, toType),
		)
	}

	return nil
}

// CleanupOrphanedSessions cleans up any sessions that might have been left active
// due to abrupt application termination
func (sm *SessionManager) CleanupOrphanedSessions() error {
	// Find any active sessions
	activeSession, err := sm.sessionRepo.FindActiveSession()
	if err != nil {
		return fmt.Errorf("failed to find active sessions: %w", err)
	}

	// If there's an active session, mark it as interrupted
	if activeSession != nil {
		activeSession.Interrupt()
		if err := sm.sessionRepo.Update(activeSession); err != nil {
			return fmt.Errorf("failed to mark orphaned session as interrupted: %w", err)
		}
	}

	return nil
}

// GetSessionStatistics returns aggregated statistics for sessions
func (sm *SessionManager) GetSessionStatistics(sessions []*domain.Session) *domain.SessionAggregate {
	return domain.NewSessionAggregate(sessions)
}