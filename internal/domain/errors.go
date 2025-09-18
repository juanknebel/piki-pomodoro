package domain

import "fmt"

// DomainErrorCode represents specific domain error types
type DomainErrorCode string

const (
	// Session-related errors
	ErrInvalidSession       DomainErrorCode = "INVALID_SESSION"
	ErrSessionNotFound      DomainErrorCode = "SESSION_NOT_FOUND"
	ErrSessionAlreadyExists DomainErrorCode = "SESSION_ALREADY_EXISTS"
	ErrInvalidSessionType   DomainErrorCode = "INVALID_SESSION_TYPE"
	ErrInvalidSessionStatus DomainErrorCode = "INVALID_SESSION_STATUS"

	// Cycle-related errors
	ErrInvalidCycle       DomainErrorCode = "INVALID_CYCLE"
	ErrCycleNotFound      DomainErrorCode = "CYCLE_NOT_FOUND"
	ErrCycleAlreadyExists DomainErrorCode = "CYCLE_ALREADY_EXISTS"
	ErrInvalidCycleStatus DomainErrorCode = "INVALID_CYCLE_STATUS"

	// Statistics-related errors
	ErrInvalidStatistics       DomainErrorCode = "INVALID_STATISTICS"
	ErrStatisticsNotFound      DomainErrorCode = "STATISTICS_NOT_FOUND"
	ErrInvalidStatisticsPeriod DomainErrorCode = "INVALID_STATISTICS_PERIOD"

	// AppState-related errors
	ErrInvalidAppState  DomainErrorCode = "INVALID_APP_STATE"
	ErrAppStateNotFound DomainErrorCode = "APP_STATE_NOT_FOUND"
	ErrInvalidValueType DomainErrorCode = "INVALID_VALUE_TYPE"

	// Process-related errors
	ErrInvalidProcess      DomainErrorCode = "INVALID_PROCESS"
	ErrProcessNotFound     DomainErrorCode = "PROCESS_NOT_FOUND"
	ErrProcessAlreadyRunning DomainErrorCode = "PROCESS_ALREADY_RUNNING"
	ErrInvalidProcessState DomainErrorCode = "INVALID_PROCESS_STATE"

	// Format-related errors
	ErrInvalidOutputFormat DomainErrorCode = "INVALID_OUTPUT_FORMAT"

	// Business logic errors
	ErrSessionInProgress    DomainErrorCode = "SESSION_IN_PROGRESS"
	ErrNoActiveSession      DomainErrorCode = "NO_ACTIVE_SESSION"
	ErrNoInterruptedSession DomainErrorCode = "NO_INTERRUPTED_SESSION"
	ErrCycleInProgress      DomainErrorCode = "CYCLE_IN_PROGRESS"
	ErrInvalidTransition    DomainErrorCode = "INVALID_TRANSITION"

	// Validation errors
	ErrInvalidDuration DomainErrorCode = "INVALID_DURATION"
	ErrInvalidTime     DomainErrorCode = "INVALID_TIME"
	ErrInvalidID       DomainErrorCode = "INVALID_ID"
)

// DomainError represents an error that occurred in the domain layer
type DomainError struct {
	Code    DomainErrorCode `json:"code"`
	Message string          `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Error implements the error interface
func (e *DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewDomainError creates a new domain error
func NewDomainError(code DomainErrorCode, message string) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// NewDomainErrorWithDetails creates a new domain error with additional details
func NewDomainErrorWithDetails(code DomainErrorCode, message string, details map[string]interface{}) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// WithDetail adds a detail to the error
func (e *DomainError) WithDetail(key string, value interface{}) *DomainError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// IsDomainError checks if an error is a domain error
func IsDomainError(err error) bool {
	_, ok := err.(*DomainError)
	return ok
}

// IsDomainErrorCode checks if an error is a specific domain error code
func IsDomainErrorCode(err error, code DomainErrorCode) bool {
	if domainErr, ok := err.(*DomainError); ok {
		return domainErr.Code == code
	}
	return false
}

// GetDomainError extracts a domain error from an error, or nil if not a domain error
func GetDomainError(err error) *DomainError {
	if domainErr, ok := err.(*DomainError); ok {
		return domainErr
	}
	return nil
}

// Common domain error constructors for frequently used errors

// ErrSessionNotFoundError creates a session not found error
func ErrSessionNotFoundError(sessionID string) *DomainError {
	return NewDomainError(ErrSessionNotFound, fmt.Sprintf("session not found: %s", sessionID))
}

// ErrCycleNotFoundError creates a cycle not found error
func ErrCycleNotFoundError(cycleID string) *DomainError {
	return NewDomainError(ErrCycleNotFound, fmt.Sprintf("cycle not found: %s", cycleID))
}

// ErrNoActiveSessionError creates a no active session error
func ErrNoActiveSessionError() *DomainError {
	return NewDomainError(ErrNoActiveSession, "no active session is currently running")
}

// ErrNoInterruptedSessionError creates a no interrupted session error
func ErrNoInterruptedSessionError() *DomainError {
	return NewDomainError(ErrNoInterruptedSession, "no interrupted session found to resume")
}

// ErrSessionInProgressError creates a session in progress error
func ErrSessionInProgressError() *DomainError {
	return NewDomainError(ErrSessionInProgress, "a pomodoro session is already running")
}

// ErrProcessAlreadyRunningError creates a process already running error
func ErrProcessAlreadyRunningError(pid int) *DomainError {
	return NewDomainError(ErrProcessAlreadyRunning, fmt.Sprintf("process already running with PID: %d", pid))
}

// ErrInvalidTransitionError creates an invalid transition error
func ErrInvalidTransitionError(from, to string) *DomainError {
	return NewDomainErrorWithDetails(
		ErrInvalidTransition,
		fmt.Sprintf("invalid transition from %s to %s", from, to),
		map[string]interface{}{
			"from": from,
			"to":   to,
		},
	)
}