package application

import (
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// CycleRepository defines the interface for cycle persistence
type CycleRepository interface {
	Save(cycle *domain.Cycle) error
	FindByID(id string) (*domain.Cycle, error)
	FindActiveOrCurrentCycle() (*domain.Cycle, error)
	FindByStatus(status domain.CycleStatus) ([]*domain.Cycle, error)
	Update(cycle *domain.Cycle) error
	Delete(id string) error
	FindByDateRange(start, end time.Time) ([]*domain.Cycle, error)
	FindAll() ([]*domain.Cycle, error)
}

// CycleManager manages cycle progression and business logic
type CycleManager struct {
	cycleRepo       CycleRepository
	appStateManager *domain.AppStateManager
}

// NewCycleManager creates a new cycle manager
func NewCycleManager(cycleRepo CycleRepository, appStateManager *domain.AppStateManager) *CycleManager {
	return &CycleManager{
		cycleRepo:       cycleRepo,
		appStateManager: appStateManager,
	}
}

// StartNewCycle starts a new cycle, always creating a fresh one
func (cm *CycleManager) StartNewCycle() (*domain.Cycle, error) {
	// Get the latest cycle number
	allCycles, err := cm.cycleRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to find existing cycles: %w", err)
	}

	cycleNumber := 1
	if len(allCycles) > 0 {
		// Find the highest cycle number
		for _, cycle := range allCycles {
			if cycle.Number >= cycleNumber {
				cycleNumber = cycle.Number + 1
			}
		}
	}

	// Create new cycle
	cycle := domain.NewCycle(cycleNumber)
	if err := cm.cycleRepo.Save(cycle); err != nil {
		return nil, fmt.Errorf("failed to save new cycle: %w", err)
	}

	// Update app state
	cm.appStateManager.SetCurrentCycleID(cycle.ID)

	return cycle, nil
}

// GetOrCreateCurrentCycle gets the current active cycle or creates a new one
func (cm *CycleManager) GetOrCreateCurrentCycle() (*domain.Cycle, error) {
	// First try to get from app state
	currentCycleID := cm.appStateManager.GetCurrentCycleID()
	if currentCycleID != "" {
		if cycle, err := cm.cycleRepo.FindByID(currentCycleID); err == nil && cycle != nil {
			if cycle.IsActive() && !cycle.IsComplete() {
				return cycle, nil
			}
		}
	}

	// Try to find any active cycle
	activeCycle, err := cm.cycleRepo.FindActiveOrCurrentCycle()
	if err == nil && activeCycle != nil && !activeCycle.IsComplete() {
		// Update app state with found cycle
		cm.appStateManager.SetCurrentCycleID(activeCycle.ID)
		return activeCycle, nil
	}

	// Need to create a new cycle
	return cm.CreateNewCycle()
}

// CreateNewCycle creates a new cycle
func (cm *CycleManager) CreateNewCycle() (*domain.Cycle, error) {
	// Get next cycle number
	nextNumber := cm.getNextCycleNumber()

	// Create new cycle
	cycle := domain.NewCycle(nextNumber)

	// Validate cycle
	if err := cycle.Validate(); err != nil {
		return nil, err
	}

	// Save cycle
	if err := cm.cycleRepo.Save(cycle); err != nil {
		return nil, fmt.Errorf("failed to save cycle: %w", err)
	}

	// Update app state
	cm.appStateManager.SetCurrentCycleID(cycle.ID)

	return cycle, nil
}

// GetCycleByID returns a cycle by its ID
func (cm *CycleManager) GetCycleByID(id string) (*domain.Cycle, error) {
	cycle, err := cm.cycleRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to find cycle: %w", err)
	}

	if cycle == nil {
		return nil, domain.ErrCycleNotFoundError(id)
	}

	return cycle, nil
}

// UpdateCycle updates an existing cycle
func (cm *CycleManager) UpdateCycle(cycle *domain.Cycle) error {
	// Validate cycle
	if err := cycle.Validate(); err != nil {
		return err
	}

	// Update cycle
	if err := cm.cycleRepo.Update(cycle); err != nil {
		return fmt.Errorf("failed to update cycle: %w", err)
	}

	return nil
}

// CompleteCycle marks a cycle as completed and creates a new one if needed
func (cm *CycleManager) CompleteCycle(cycleID string) error {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return err
	}

	// Complete the cycle
	cycle.CompleteCycle()

	// Update cycle
	if err := cm.UpdateCycle(cycle); err != nil {
		return err
	}

	// Clear from app state since it's complete
	if cm.appStateManager.GetCurrentCycleID() == cycleID {
		cm.appStateManager.SetCurrentCycleID("")
	}

	return nil
}

// PauseCycle pauses the specified cycle
func (cm *CycleManager) PauseCycle(cycleID string) error {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return err
	}

	if err := cycle.PauseCycle(); err != nil {
		return err
	}

	return cm.UpdateCycle(cycle)
}

// ResumeCycle resumes the specified cycle
func (cm *CycleManager) ResumeCycle(cycleID string) error {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return err
	}

	if err := cycle.ResumeCycle(); err != nil {
		return err
	}

	// Update app state if this becomes the current cycle
	cm.appStateManager.SetCurrentCycleID(cycle.ID)

	return cm.UpdateCycle(cycle)
}

// GetActiveCycle returns the currently active cycle
func (cm *CycleManager) GetActiveCycle() (*domain.Cycle, error) {
	// First check app state
	currentCycleID := cm.appStateManager.GetCurrentCycleID()
	if currentCycleID != "" {
		if cycle, err := cm.cycleRepo.FindByID(currentCycleID); err == nil && cycle != nil && cycle.IsActive() {
			return cycle, nil
		}
	}

	// Fall back to repository search
	return cm.cycleRepo.FindActiveOrCurrentCycle()
}

// GetCyclesByStatus returns cycles with the specified status
func (cm *CycleManager) GetCyclesByStatus(status domain.CycleStatus) ([]*domain.Cycle, error) {
	return cm.cycleRepo.FindByStatus(status)
}

// GetCompletedCycles returns all completed cycles
func (cm *CycleManager) GetCompletedCycles() ([]*domain.Cycle, error) {
	return cm.cycleRepo.FindByStatus(domain.CycleStatusCompleted)
}

// GetCyclesByDateRange returns cycles within a date range
func (cm *CycleManager) GetCyclesByDateRange(start, end time.Time) ([]*domain.Cycle, error) {
	return cm.cycleRepo.FindByDateRange(start, end)
}

// GetTodayCycles returns cycles for today
func (cm *CycleManager) GetTodayCycles() ([]*domain.Cycle, error) {
	today := time.Now()
	startOfDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	return cm.cycleRepo.FindByDateRange(startOfDay, endOfDay)
}

// GetWeekCycles returns cycles for the current week
func (cm *CycleManager) GetWeekCycles() ([]*domain.Cycle, error) {
	now := time.Now()
	startOfWeek := now.AddDate(0, 0, -int(now.Weekday()))
	startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, now.Location())
	endOfWeek := startOfWeek.Add(7 * 24 * time.Hour)

	return cm.cycleRepo.FindByDateRange(startOfWeek, endOfWeek)
}

// GetMonthCycles returns cycles for the current month
func (cm *CycleManager) GetMonthCycles() ([]*domain.Cycle, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	return cm.cycleRepo.FindByDateRange(startOfMonth, endOfMonth)
}

// GetAllCycles returns all cycles
func (cm *CycleManager) GetAllCycles() ([]*domain.Cycle, error) {
	return cm.cycleRepo.FindAll()
}

// DeleteCycle deletes a cycle by ID
func (cm *CycleManager) DeleteCycle(id string) error {
	// Get cycle first to check if it's active
	cycle, err := cm.cycleRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("failed to find cycle: %w", err)
	}

	if cycle.IsActive() && cycle.CurrentSessionID != nil {
		return domain.NewDomainError(
			domain.ErrCycleInProgress,
			"cannot delete cycle with active session",
		)
	}

	// Clear from app state if it's the current cycle
	if cm.appStateManager.GetCurrentCycleID() == id {
		cm.appStateManager.SetCurrentCycleID("")
	}

	return cm.cycleRepo.Delete(id)
}

// GetCycleProgress returns the progress of the specified cycle
func (cm *CycleManager) GetCycleProgress(cycleID string) (string, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return "", err
	}

	return cycle.GetProgress(), nil
}

// GetCycleProgressFloat returns the progress as a float (0.0 to 1.0)
func (cm *CycleManager) GetCycleProgressFloat(cycleID string) (float64, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return 0.0, err
	}

	return cycle.GetProgressFloat(), nil
}

// GetEstimatedTimeRemaining returns estimated time remaining for cycle completion
func (cm *CycleManager) GetEstimatedTimeRemaining(cycleID string) (time.Duration, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return 0, err
	}

	return cycle.GetEstimatedTimeRemaining(), nil
}

// CheckCycleAutoCompletion checks if a cycle should be auto-completed
func (cm *CycleManager) CheckCycleAutoCompletion(cycleID string) (bool, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return false, err
	}

	// Auto-complete if all work sessions are done and no current session
	if cycle.IsComplete() && cycle.CurrentSessionID == nil {
		if err := cm.CompleteCycle(cycleID); err != nil {
			return false, fmt.Errorf("failed to auto-complete cycle: %w", err)
		}
		return true, nil
	}

	return false, nil
}

// GetNextSessionType returns the type of session that should come next
func (cm *CycleManager) GetNextSessionType(cycleID string) (domain.SessionType, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return "", err
	}

	return cycle.GetNextSessionType(), nil
}

// CanStartNextSession checks if the cycle can start another session
func (cm *CycleManager) CanStartNextSession(cycleID string) (bool, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return false, err
	}

	return cycle.CanStartNextSession(), nil
}

// GetCycleStatistics returns aggregated statistics for cycles
func (cm *CycleManager) GetCycleStatistics(cycles []*domain.Cycle) *domain.CycleAggregate {
	return domain.NewCycleAggregate(cycles)
}

// ValidateCycleTransition validates if a cycle state transition is allowed
func (cm *CycleManager) ValidateCycleTransition(cycleID string, fromStatus, toStatus domain.CycleStatus) error {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return err
	}

	if cycle.Status != fromStatus {
		return domain.NewDomainError(
			domain.ErrInvalidTransition,
			fmt.Sprintf("cycle status is %s, not %s", cycle.Status, fromStatus),
		)
	}

	// Define valid transitions
	validTransitions := map[domain.CycleStatus][]domain.CycleStatus{
		domain.CycleStatusActive: {domain.CycleStatusPaused, domain.CycleStatusCompleted},
		domain.CycleStatusPaused: {domain.CycleStatusActive},
		domain.CycleStatusCompleted: {}, // Completed cycles cannot transition
	}

	allowed, exists := validTransitions[fromStatus]
	if !exists {
		return domain.NewDomainError(
			domain.ErrInvalidTransition,
			fmt.Sprintf("no transitions defined for status %s", fromStatus),
		)
	}

	for _, allowedStatus := range allowed {
		if allowedStatus == toStatus {
			return nil // Valid transition
		}
	}

	return domain.NewDomainError(
		domain.ErrInvalidTransition,
		fmt.Sprintf("cannot transition from %s to %s", fromStatus, toStatus),
	)
}

// ResetCurrentCycle clears the current cycle from app state
func (cm *CycleManager) ResetCurrentCycle() {
	cm.appStateManager.SetCurrentCycleID("")
}

// Helper method to get the next cycle number
func (cm *CycleManager) getNextCycleNumber() int {
	// Get all cycles to determine next number
	allCycles, err := cm.cycleRepo.FindAll()
	if err != nil || len(allCycles) == 0 {
		return 1 // First cycle
	}

	// Find highest cycle number
	maxNumber := 0
	for _, cycle := range allCycles {
		if cycle.Number > maxNumber {
			maxNumber = cycle.Number
		}
	}

	return maxNumber + 1
}

// HandleCycleTransition handles automatic transitions between sessions in a cycle
func (cm *CycleManager) HandleCycleTransition(cycleID string, completedSessionType domain.SessionType) (domain.SessionType, error) {
	cycle, err := cm.GetCycleByID(cycleID)
	if err != nil {
		return "", err
	}

	// Determine next session type based on current state
	switch completedSessionType {
	case domain.SessionTypeWork:
		// After work session, determine break type
		if cycle.WorkSessionsCompleted >= cycle.TotalCycles {
			// Cycle complete, next cycle starts with work
			return domain.SessionTypeWork, nil
		} else if cycle.WorkSessionsCompleted == cycle.TotalCycles-1 {
			// After 4th work session -> long break
			return domain.SessionTypeLongBreak, nil
		} else {
			// After 1st, 2nd, 3rd work session -> short break
			return domain.SessionTypeShortBreak, nil
		}

	case domain.SessionTypeShortBreak:
		// After short break -> work session
		return domain.SessionTypeWork, nil

	case domain.SessionTypeLongBreak:
		// After long break -> work session (new cycle)
		return domain.SessionTypeWork, nil

	default:
		return "", domain.NewDomainError(
			domain.ErrInvalidSessionType,
			fmt.Sprintf("unknown session type: %s", completedSessionType),
		)
	}
}