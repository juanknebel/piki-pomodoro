package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// AppState represents a key-value configuration/state entry for the application
type AppState struct {
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	ValueType   ValueType `json:"value_type"`
	Description string    `json:"description,omitempty"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewAppState creates a new app state entry
func NewAppState(key, value string, valueType ValueType, description string, isSystem bool) *AppState {
	now := time.Now()

	return &AppState{
		Key:         key,
		Value:       value,
		ValueType:   valueType,
		Description: description,
		IsSystem:    isSystem,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// NewUserAppState creates a new user-configurable app state entry
func NewUserAppState(key, value string, valueType ValueType, description string) *AppState {
	return NewAppState(key, value, valueType, description, false)
}

// NewSystemAppState creates a new system app state entry
func NewSystemAppState(key, value string, valueType ValueType, description string) *AppState {
	return NewAppState(key, value, valueType, description, true)
}

// GetStringValue returns the value as a string (always works)
func (a *AppState) GetStringValue() string {
	return a.Value
}

// GetIntValue returns the value as an integer
func (a *AppState) GetIntValue() (int, error) {
	if a.ValueType != ValueTypeInteger {
		return 0, NewDomainError(ErrInvalidValueType, fmt.Sprintf("value type is %s, not integer", a.ValueType))
	}

	value, err := strconv.Atoi(a.Value)
	if err != nil {
		return 0, NewDomainError(ErrInvalidAppState, fmt.Sprintf("cannot parse '%s' as integer: %v", a.Value, err))
	}

	return value, nil
}

// GetBoolValue returns the value as a boolean
func (a *AppState) GetBoolValue() (bool, error) {
	if a.ValueType != ValueTypeBoolean {
		return false, NewDomainError(ErrInvalidValueType, fmt.Sprintf("value type is %s, not boolean", a.ValueType))
	}

	value, err := strconv.ParseBool(a.Value)
	if err != nil {
		return false, NewDomainError(ErrInvalidAppState, fmt.Sprintf("cannot parse '%s' as boolean: %v", a.Value, err))
	}

	return value, nil
}

// GetJSONValue unmarshals the value as JSON into the provided interface
func (a *AppState) GetJSONValue(dest interface{}) error {
	if a.ValueType != ValueTypeJSON {
		return NewDomainError(ErrInvalidValueType, fmt.Sprintf("value type is %s, not json", a.ValueType))
	}

	err := json.Unmarshal([]byte(a.Value), dest)
	if err != nil {
		return NewDomainError(ErrInvalidAppState, fmt.Sprintf("cannot parse value as JSON: %v", err))
	}

	return nil
}

// SetStringValue sets the value as a string
func (a *AppState) SetStringValue(value string) {
	a.Value = value
	a.ValueType = ValueTypeString
	a.UpdatedAt = time.Now()
}

// SetIntValue sets the value as an integer
func (a *AppState) SetIntValue(value int) {
	a.Value = strconv.Itoa(value)
	a.ValueType = ValueTypeInteger
	a.UpdatedAt = time.Now()
}

// SetBoolValue sets the value as a boolean
func (a *AppState) SetBoolValue(value bool) {
	a.Value = strconv.FormatBool(value)
	a.ValueType = ValueTypeBoolean
	a.UpdatedAt = time.Now()
}

// SetJSONValue marshals the provided interface as JSON and sets it as the value
func (a *AppState) SetJSONValue(value interface{}) error {
	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return NewDomainError(ErrInvalidAppState, fmt.Sprintf("cannot marshal value as JSON: %v", err))
	}

	a.Value = string(jsonBytes)
	a.ValueType = ValueTypeJSON
	a.UpdatedAt = time.Now()

	return nil
}

// IsValidValue checks if the current value is valid for its type
func (a *AppState) IsValidValue() bool {
	switch a.ValueType {
	case ValueTypeString:
		return true // Any string is valid
	case ValueTypeInteger:
		_, err := strconv.Atoi(a.Value)
		return err == nil
	case ValueTypeBoolean:
		_, err := strconv.ParseBool(a.Value)
		return err == nil
	case ValueTypeJSON:
		var temp interface{}
		err := json.Unmarshal([]byte(a.Value), &temp)
		return err == nil
	default:
		return false
	}
}

// Validate checks if the app state is in a valid state
func (a *AppState) Validate() error {
	if a.Key == "" {
		return NewDomainError(ErrInvalidAppState, "key cannot be empty")
	}

	if !isValidKey(a.Key) {
		return NewDomainError(ErrInvalidAppState, fmt.Sprintf("invalid key format: %s", a.Key))
	}

	if !a.ValueType.IsValid() {
		return NewDomainError(ErrInvalidValueType, fmt.Sprintf("invalid value type: %s", a.ValueType))
	}

	if !a.IsValidValue() {
		return NewDomainError(ErrInvalidAppState, fmt.Sprintf("value '%s' is not valid for type %s", a.Value, a.ValueType))
	}

	return nil
}

// Clone creates a deep copy of the app state
func (a *AppState) Clone() *AppState {
	clone := *a
	return &clone
}

// AppStateCollection manages a collection of app state entries
type AppStateCollection struct {
	states map[string]*AppState
}

// NewAppStateCollection creates a new app state collection
func NewAppStateCollection() *AppStateCollection {
	return &AppStateCollection{
		states: make(map[string]*AppState),
	}
}

// Set adds or updates an app state entry
func (c *AppStateCollection) Set(state *AppState) error {
	if err := state.Validate(); err != nil {
		return err
	}

	c.states[state.Key] = state
	return nil
}

// Get retrieves an app state entry by key
func (c *AppStateCollection) Get(key string) (*AppState, bool) {
	state, exists := c.states[key]
	return state, exists
}

// GetOrDefault retrieves an app state entry by key, or returns a default if not found
func (c *AppStateCollection) GetOrDefault(key, defaultValue string, valueType ValueType) *AppState {
	if state, exists := c.states[key]; exists {
		return state
	}

	return NewAppState(key, defaultValue, valueType, "", false)
}

// Has checks if a key exists in the collection
func (c *AppStateCollection) Has(key string) bool {
	_, exists := c.states[key]
	return exists
}

// Delete removes an app state entry by key
func (c *AppStateCollection) Delete(key string) error {
	if state, exists := c.states[key]; exists && state.IsSystem {
		return NewDomainError(ErrInvalidAppState, "cannot delete system app state")
	}

	delete(c.states, key)
	return nil
}

// GetAllKeys returns all keys in the collection
func (c *AppStateCollection) GetAllKeys() []string {
	keys := make([]string, 0, len(c.states))
	for key := range c.states {
		keys = append(keys, key)
	}
	return keys
}

// GetUserKeys returns all non-system keys
func (c *AppStateCollection) GetUserKeys() []string {
	keys := make([]string, 0)
	for key, state := range c.states {
		if !state.IsSystem {
			keys = append(keys, key)
		}
	}
	return keys
}

// GetSystemKeys returns all system keys
func (c *AppStateCollection) GetSystemKeys() []string {
	keys := make([]string, 0)
	for key, state := range c.states {
		if state.IsSystem {
			keys = append(keys, key)
		}
	}
	return keys
}

// GetAll returns all app state entries
func (c *AppStateCollection) GetAll() []*AppState {
	states := make([]*AppState, 0, len(c.states))
	for _, state := range c.states {
		states = append(states, state)
	}
	return states
}

// Size returns the number of entries in the collection
func (c *AppStateCollection) Size() int {
	return len(c.states)
}

// Clear removes all non-system entries
func (c *AppStateCollection) Clear() {
	for key, state := range c.states {
		if !state.IsSystem {
			delete(c.states, key)
		}
	}
}

// Merge merges another collection into this one
func (c *AppStateCollection) Merge(other *AppStateCollection) error {
	for _, state := range other.states {
		if err := c.Set(state); err != nil {
			return err
		}
	}
	return nil
}

// ToMap returns the states as a map
func (c *AppStateCollection) ToMap() map[string]*AppState {
	result := make(map[string]*AppState)
	for key, state := range c.states {
		result[key] = state.Clone()
	}
	return result
}

// SystemAppStateKeys defines the system app state keys used by the application
var SystemAppStateKeys = struct {
	CurrentSessionID   string
	CurrentCycleID     string
	AppVersion         string
	DatabaseVersion    string
	ProcessID          string
	LastCleanupTime    string
	LastBackupTime     string
	ConfigMigrationVersion string
}{
	CurrentSessionID:   "current_session_id",
	CurrentCycleID:     "current_cycle_id",
	AppVersion:         "app_version",
	DatabaseVersion:    "database_version",
	ProcessID:          "process_id",
	LastCleanupTime:    "last_cleanup_time",
	LastBackupTime:     "last_backup_time",
	ConfigMigrationVersion: "config_migration_version",
}

// InitializeSystemAppState creates the required system app state entries
func InitializeSystemAppState() *AppStateCollection {
	collection := NewAppStateCollection()

	// Current session ID
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.CurrentSessionID,
		"",
		ValueTypeString,
		"ID of currently active session",
	))

	// Current cycle ID
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.CurrentCycleID,
		"",
		ValueTypeString,
		"ID of currently active cycle",
	))

	// App version
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.AppVersion,
		"1.0.0",
		ValueTypeString,
		"Current application version",
	))

	// Database version
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.DatabaseVersion,
		"1",
		ValueTypeInteger,
		"Current database schema version",
	))

	// Process ID
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.ProcessID,
		"0",
		ValueTypeInteger,
		"PID of active pomodoro process",
	))

	// Last cleanup time
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.LastCleanupTime,
		"",
		ValueTypeString,
		"Timestamp of last database cleanup",
	))

	// Last backup time
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.LastBackupTime,
		"",
		ValueTypeString,
		"Timestamp of last database backup",
	))

	// Config migration version
	collection.Set(NewSystemAppState(
		SystemAppStateKeys.ConfigMigrationVersion,
		"1",
		ValueTypeInteger,
		"Version of configuration migration",
	))

	return collection
}

// AppStateManager provides high-level operations for app state management
type AppStateManager struct {
	collection *AppStateCollection
}

// NewAppStateManager creates a new app state manager
func NewAppStateManager() *AppStateManager {
	return &AppStateManager{
		collection: InitializeSystemAppState(),
	}
}

// GetCurrentSessionID returns the current session ID
func (m *AppStateManager) GetCurrentSessionID() string {
	if state, exists := m.collection.Get(SystemAppStateKeys.CurrentSessionID); exists {
		return state.GetStringValue()
	}
	return ""
}

// SetCurrentSessionID sets the current session ID
func (m *AppStateManager) SetCurrentSessionID(sessionID string) {
	if state, exists := m.collection.Get(SystemAppStateKeys.CurrentSessionID); exists {
		state.SetStringValue(sessionID)
	}
}

// GetCurrentCycleID returns the current cycle ID
func (m *AppStateManager) GetCurrentCycleID() string {
	if state, exists := m.collection.Get(SystemAppStateKeys.CurrentCycleID); exists {
		return state.GetStringValue()
	}
	return ""
}

// SetCurrentCycleID sets the current cycle ID
func (m *AppStateManager) SetCurrentCycleID(cycleID string) {
	if state, exists := m.collection.Get(SystemAppStateKeys.CurrentCycleID); exists {
		state.SetStringValue(cycleID)
	}
}

// GetProcessID returns the current process ID
func (m *AppStateManager) GetProcessID() int {
	if state, exists := m.collection.Get(SystemAppStateKeys.ProcessID); exists {
		if pid, err := state.GetIntValue(); err == nil {
			return pid
		}
	}
	return 0
}

// SetProcessID sets the current process ID
func (m *AppStateManager) SetProcessID(pid int) {
	if state, exists := m.collection.Get(SystemAppStateKeys.ProcessID); exists {
		state.SetIntValue(pid)
	}
}

// GetAppVersion returns the current app version
func (m *AppStateManager) GetAppVersion() string {
	if state, exists := m.collection.Get(SystemAppStateKeys.AppVersion); exists {
		return state.GetStringValue()
	}
	return "unknown"
}

// SetAppVersion sets the app version
func (m *AppStateManager) SetAppVersion(version string) {
	if state, exists := m.collection.Get(SystemAppStateKeys.AppVersion); exists {
		state.SetStringValue(version)
	}
}

// GetDatabaseVersion returns the current database version
func (m *AppStateManager) GetDatabaseVersion() int {
	if state, exists := m.collection.Get(SystemAppStateKeys.DatabaseVersion); exists {
		if version, err := state.GetIntValue(); err == nil {
			return version
		}
	}
	return 1
}

// SetDatabaseVersion sets the database version
func (m *AppStateManager) SetDatabaseVersion(version int) {
	if state, exists := m.collection.Get(SystemAppStateKeys.DatabaseVersion); exists {
		state.SetIntValue(version)
	}
}

// ClearActiveSession clears the current session and cycle IDs
func (m *AppStateManager) ClearActiveSession() {
	m.SetCurrentSessionID("")
	m.SetCurrentCycleID("")
	m.SetProcessID(0)
}

// HasActiveSession returns true if there's an active session
func (m *AppStateManager) HasActiveSession() bool {
	return m.GetCurrentSessionID() != "" && m.GetProcessID() > 0
}

// GetCollection returns the underlying collection
func (m *AppStateManager) GetCollection() *AppStateCollection {
	return m.collection
}

// Helper function to validate app state key format
func isValidKey(key string) bool {
	if key == "" {
		return false
	}

	// Key should be lowercase, underscore separated, no spaces
	if strings.Contains(key, " ") {
		return false
	}

	// Should not start with number
	if len(key) > 0 && key[0] >= '0' && key[0] <= '9' {
		return false
	}

	// Only allow lowercase letters, numbers, and underscores
	for _, char := range key {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '_') {
			return false
		}
	}

	return true
}