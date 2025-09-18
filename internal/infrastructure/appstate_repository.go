package infrastructure

import (
	"database/sql"
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// AppStateRepository implements the app state repository interface using SQLite
type AppStateRepository struct {
	db *Database
}

// NewAppStateRepository creates a new app state repository
func NewAppStateRepository(db *Database) *AppStateRepository {
	return &AppStateRepository{
		db: db,
	}
}

// Save saves an app state entry
func (r *AppStateRepository) Save(state *domain.AppState) error {
	query := `
		INSERT INTO app_state (key, value, value_type, description, is_system, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.db.Exec(
		query,
		state.Key,
		state.Value,
		string(state.ValueType),
		state.Description,
		state.IsSystem,
		state.CreatedAt.Format("2006-01-02 15:04:05"),
		state.UpdatedAt.Format("2006-01-02 15:04:05"),
	)

	return err
}

// FindByKey finds an app state entry by key
func (r *AppStateRepository) FindByKey(key string) (*domain.AppState, error) {
	query := `
		SELECT key, value, value_type, description, is_system, created_at, updated_at
		FROM app_state WHERE key = ?
	`

	row := r.db.db.QueryRow(query, key)
	return r.scanAppState(row)
}

// Update updates an existing app state entry
func (r *AppStateRepository) Update(state *domain.AppState) error {
	query := `
		UPDATE app_state
		SET value = ?, value_type = ?, description = ?, updated_at = ?
		WHERE key = ?
	`

	_, err := r.db.db.Exec(
		query,
		state.Value,
		string(state.ValueType),
		state.Description,
		state.UpdatedAt.Format("2006-01-02 15:04:05"),
		state.Key,
	)

	return err
}

// Delete deletes an app state entry by key
func (r *AppStateRepository) Delete(key string) error {
	query := `DELETE FROM app_state WHERE key = ?`
	_, err := r.db.db.Exec(query, key)
	return err
}

// FindAll returns all app state entries
func (r *AppStateRepository) FindAll() ([]*domain.AppState, error) {
	query := `
		SELECT key, value, value_type, description, is_system, created_at, updated_at
		FROM app_state ORDER BY key
	`

	rows, err := r.db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*domain.AppState
	for rows.Next() {
		state, err := r.scanAppStateFromRows(rows)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}

	return states, rows.Err()
}

// FindSystemStates returns all system app state entries
func (r *AppStateRepository) FindSystemStates() ([]*domain.AppState, error) {
	query := `
		SELECT key, value, value_type, description, is_system, created_at, updated_at
		FROM app_state WHERE is_system = true ORDER BY key
	`

	rows, err := r.db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*domain.AppState
	for rows.Next() {
		state, err := r.scanAppStateFromRows(rows)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}

	return states, rows.Err()
}

// FindUserStates returns all user app state entries
func (r *AppStateRepository) FindUserStates() ([]*domain.AppState, error) {
	query := `
		SELECT key, value, value_type, description, is_system, created_at, updated_at
		FROM app_state WHERE is_system = false ORDER BY key
	`

	rows, err := r.db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*domain.AppState
	for rows.Next() {
		state, err := r.scanAppStateFromRows(rows)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}

	return states, rows.Err()
}

// Helper methods

func (r *AppStateRepository) scanAppState(row *sql.Row) (*domain.AppState, error) {
	var state domain.AppState
	var valueTypeStr string
	var createdAtStr, updatedAtStr string

	err := row.Scan(
		&state.Key,
		&state.Value,
		&valueTypeStr,
		&state.Description,
		&state.IsSystem,
		&createdAtStr,
		&updatedAtStr,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return r.populateAppStateTimes(&state, valueTypeStr, createdAtStr, updatedAtStr)
}

func (r *AppStateRepository) scanAppStateFromRows(rows *sql.Rows) (*domain.AppState, error) {
	var state domain.AppState
	var valueTypeStr string
	var createdAtStr, updatedAtStr string

	err := rows.Scan(
		&state.Key,
		&state.Value,
		&valueTypeStr,
		&state.Description,
		&state.IsSystem,
		&createdAtStr,
		&updatedAtStr,
	)

	if err != nil {
		return nil, err
	}

	return r.populateAppStateTimes(&state, valueTypeStr, createdAtStr, updatedAtStr)
}

func (r *AppStateRepository) populateAppStateTimes(state *domain.AppState, valueTypeStr, createdAtStr, updatedAtStr string) (*domain.AppState, error) {
	// Parse value type
	state.ValueType = domain.ValueType(valueTypeStr)

	// Parse timestamps
	createdAt, err := time.Parse("2006-01-02 15:04:05", createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}
	state.CreatedAt = createdAt

	updatedAt, err := time.Parse("2006-01-02 15:04:05", updatedAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse updated_at: %w", err)
	}
	state.UpdatedAt = updatedAt

	return state, nil
}