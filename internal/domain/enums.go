package domain

import (
	"fmt"
	"strings"
)

// SessionType represents the type of pomodoro session
type SessionType string

const (
	SessionTypeWork       SessionType = "work"
	SessionTypeShortBreak SessionType = "short_break"
	SessionTypeLongBreak  SessionType = "long_break"
)

// String returns the string representation of SessionType
func (st SessionType) String() string {
	return string(st)
}

// IsValid checks if the SessionType is valid
func (st SessionType) IsValid() bool {
	switch st {
	case SessionTypeWork, SessionTypeShortBreak, SessionTypeLongBreak:
		return true
	default:
		return false
	}
}

// GetDisplayName returns a human-readable name for the session type
func (st SessionType) GetDisplayName() string {
	switch st {
	case SessionTypeWork:
		return "Work"
	case SessionTypeShortBreak:
		return "Short Break"
	case SessionTypeLongBreak:
		return "Long Break"
	default:
		return "Unknown"
	}
}

// IsBreak returns true if the session type is a break
func (st SessionType) IsBreak() bool {
	return st == SessionTypeShortBreak || st == SessionTypeLongBreak
}

// ParseSessionType parses a string into a SessionType
func ParseSessionType(s string) (SessionType, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "work":
		return SessionTypeWork, nil
	case "short_break", "short break", "break":
		return SessionTypeShortBreak, nil
	case "long_break", "long break":
		return SessionTypeLongBreak, nil
	default:
		return "", NewDomainError(ErrInvalidSessionType, fmt.Sprintf("invalid session type: %s", s))
	}
}

// SessionStatus represents the current status of a session
type SessionStatus string

const (
	SessionStatusActive      SessionStatus = "active"
	SessionStatusCompleted   SessionStatus = "completed"
	SessionStatusInterrupted SessionStatus = "interrupted"
)

// String returns the string representation of SessionStatus
func (ss SessionStatus) String() string {
	return string(ss)
}

// IsValid checks if the SessionStatus is valid
func (ss SessionStatus) IsValid() bool {
	switch ss {
	case SessionStatusActive, SessionStatusCompleted, SessionStatusInterrupted:
		return true
	default:
		return false
	}
}

// GetDisplayName returns a human-readable name for the session status
func (ss SessionStatus) GetDisplayName() string {
	switch ss {
	case SessionStatusActive:
		return "Active"
	case SessionStatusCompleted:
		return "Completed"
	case SessionStatusInterrupted:
		return "Interrupted"
	default:
		return "Unknown"
	}
}

// IsTerminal returns true if the status represents a finished session
func (ss SessionStatus) IsTerminal() bool {
	return ss == SessionStatusCompleted || ss == SessionStatusInterrupted
}

// ParseSessionStatus parses a string into a SessionStatus
func ParseSessionStatus(s string) (SessionStatus, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "active":
		return SessionStatusActive, nil
	case "completed":
		return SessionStatusCompleted, nil
	case "interrupted":
		return SessionStatusInterrupted, nil
	default:
		return "", NewDomainError(ErrInvalidSessionStatus, fmt.Sprintf("invalid session status: %s", s))
	}
}

// CycleStatus represents the current status of a cycle
type CycleStatus string

const (
	CycleStatusActive    CycleStatus = "active"
	CycleStatusCompleted CycleStatus = "completed"
	CycleStatusPaused    CycleStatus = "paused"
)

// String returns the string representation of CycleStatus
func (cs CycleStatus) String() string {
	return string(cs)
}

// IsValid checks if the CycleStatus is valid
func (cs CycleStatus) IsValid() bool {
	switch cs {
	case CycleStatusActive, CycleStatusCompleted, CycleStatusPaused:
		return true
	default:
		return false
	}
}

// GetDisplayName returns a human-readable name for the cycle status
func (cs CycleStatus) GetDisplayName() string {
	switch cs {
	case CycleStatusActive:
		return "Active"
	case CycleStatusCompleted:
		return "Completed"
	case CycleStatusPaused:
		return "Paused"
	default:
		return "Unknown"
	}
}

// ParseCycleStatus parses a string into a CycleStatus
func ParseCycleStatus(s string) (CycleStatus, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "active":
		return CycleStatusActive, nil
	case "completed":
		return CycleStatusCompleted, nil
	case "paused":
		return CycleStatusPaused, nil
	default:
		return "", NewDomainError(ErrInvalidCycleStatus, fmt.Sprintf("invalid cycle status: %s", s))
	}
}

// StatisticsPeriod represents different time periods for statistics
type StatisticsPeriod string

const (
	StatisticsPeriodDaily   StatisticsPeriod = "daily"
	StatisticsPeriodWeekly  StatisticsPeriod = "weekly"
	StatisticsPeriodMonthly StatisticsPeriod = "monthly"
	StatisticsPeriodAllTime StatisticsPeriod = "all_time"
)

// String returns the string representation of StatisticsPeriod
func (sp StatisticsPeriod) String() string {
	return string(sp)
}

// IsValid checks if the StatisticsPeriod is valid
func (sp StatisticsPeriod) IsValid() bool {
	switch sp {
	case StatisticsPeriodDaily, StatisticsPeriodWeekly, StatisticsPeriodMonthly, StatisticsPeriodAllTime:
		return true
	default:
		return false
	}
}

// GetDisplayName returns a human-readable name for the statistics period
func (sp StatisticsPeriod) GetDisplayName() string {
	switch sp {
	case StatisticsPeriodDaily:
		return "Today"
	case StatisticsPeriodWeekly:
		return "Week"
	case StatisticsPeriodMonthly:
		return "Month"
	case StatisticsPeriodAllTime:
		return "All Time"
	default:
		return "Unknown"
	}
}

// ParseStatisticsPeriod parses a string into a StatisticsPeriod
func ParseStatisticsPeriod(s string) (StatisticsPeriod, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "today", "daily":
		return StatisticsPeriodDaily, nil
	case "week", "weekly":
		return StatisticsPeriodWeekly, nil
	case "month", "monthly":
		return StatisticsPeriodMonthly, nil
	case "all", "all_time", "alltime":
		return StatisticsPeriodAllTime, nil
	default:
		return "", NewDomainError(ErrInvalidStatisticsPeriod, fmt.Sprintf("invalid statistics period: %s", s))
	}
}

// ValueType represents the type of value stored in app state
type ValueType string

const (
	ValueTypeString  ValueType = "string"
	ValueTypeInteger ValueType = "integer"
	ValueTypeBoolean ValueType = "boolean"
	ValueTypeJSON    ValueType = "json"
)

// String returns the string representation of ValueType
func (vt ValueType) String() string {
	return string(vt)
}

// IsValid checks if the ValueType is valid
func (vt ValueType) IsValid() bool {
	switch vt {
	case ValueTypeString, ValueTypeInteger, ValueTypeBoolean, ValueTypeJSON:
		return true
	default:
		return false
	}
}

// ParseValueType parses a string into a ValueType
func ParseValueType(s string) (ValueType, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "string":
		return ValueTypeString, nil
	case "integer", "int":
		return ValueTypeInteger, nil
	case "boolean", "bool":
		return ValueTypeBoolean, nil
	case "json":
		return ValueTypeJSON, nil
	default:
		return "", NewDomainError(ErrInvalidValueType, fmt.Sprintf("invalid value type: %s", s))
	}
}

// OutputFormat represents different output formats for commands
type OutputFormat string

const (
	OutputFormatTable OutputFormat = "table"
	OutputFormatJSON  OutputFormat = "json"
)

// String returns the string representation of OutputFormat
func (of OutputFormat) String() string {
	return string(of)
}

// IsValid checks if the OutputFormat is valid
func (of OutputFormat) IsValid() bool {
	switch of {
	case OutputFormatTable, OutputFormatJSON:
		return true
	default:
		return false
	}
}

// ParseOutputFormat parses a string into an OutputFormat
func ParseOutputFormat(s string) (OutputFormat, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "table":
		return OutputFormatTable, nil
	case "json":
		return OutputFormatJSON, nil
	default:
		return "", NewDomainError(ErrInvalidOutputFormat, fmt.Sprintf("invalid output format: %s", s))
	}
}

// ProcessState represents the state of the application process
type ProcessState string

const (
	ProcessStateRunning ProcessState = "running"
	ProcessStateStopped ProcessState = "stopped"
	ProcessStateError   ProcessState = "error"
)

// String returns the string representation of ProcessState
func (ps ProcessState) String() string {
	return string(ps)
}

// IsValid checks if the ProcessState is valid
func (ps ProcessState) IsValid() bool {
	switch ps {
	case ProcessStateRunning, ProcessStateStopped, ProcessStateError:
		return true
	default:
		return false
	}
}

// GetDisplayName returns a human-readable name for the process state
func (ps ProcessState) GetDisplayName() string {
	switch ps {
	case ProcessStateRunning:
		return "Running"
	case ProcessStateStopped:
		return "Stopped"
	case ProcessStateError:
		return "Error"
	default:
		return "Unknown"
	}
}

// ParseProcessState parses a string into a ProcessState
func ParseProcessState(s string) (ProcessState, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "running":
		return ProcessStateRunning, nil
	case "stopped":
		return ProcessStateStopped, nil
	case "error":
		return ProcessStateError, nil
	default:
		return "", NewDomainError(ErrInvalidProcessState, fmt.Sprintf("invalid process state: %s", s))
	}
}