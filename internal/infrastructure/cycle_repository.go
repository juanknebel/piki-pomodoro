package infrastructure

import (
	"database/sql"
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// CycleRepository implements the cycle repository interface using SQLite
type CycleRepository struct {
	db *Database
}

// NewCycleRepository creates a new cycle repository
func NewCycleRepository(db *Database) *CycleRepository {
	return &CycleRepository{
		db: db,
	}
}

// Save saves a cycle
func (r *CycleRepository) Save(cycle *domain.Cycle) error {
	query := `
		INSERT INTO cycles (id, number, total_cycles, work_sessions_completed,
		                   current_session_id, status, start_time, end_time,
		                   created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	var endTimeStr sql.NullString
	if cycle.EndTime != nil {
		endTimeStr.String = cycle.EndTime.Format(time.RFC3339)
		endTimeStr.Valid = true
	}

	var currentSessionID sql.NullString
	if cycle.CurrentSessionID != nil {
		currentSessionID.String = *cycle.CurrentSessionID
		currentSessionID.Valid = true
	}

	_, err := r.db.db.Exec(
		query,
		cycle.ID,
		cycle.Number,
		cycle.TotalCycles,
		cycle.WorkSessionsCompleted,
		currentSessionID,
		string(cycle.Status),
		cycle.StartTime.Format(time.RFC3339),
		endTimeStr,
		cycle.CreatedAt.Format(time.RFC3339),
		cycle.UpdatedAt.Format(time.RFC3339),
	)

	return err
}

// FindByID finds a cycle by ID
func (r *CycleRepository) FindByID(id string) (*domain.Cycle, error) {
	query := `
		SELECT id, number, total_cycles, work_sessions_completed,
		       current_session_id, status, start_time, end_time,
		       created_at, updated_at
		FROM cycles WHERE id = ?
	`

	row := r.db.db.QueryRow(query, id)
	return r.scanCycle(row)
}

// FindActiveOrCurrentCycle finds the active or current cycle
func (r *CycleRepository) FindActiveOrCurrentCycle() (*domain.Cycle, error) {
	query := `
		SELECT id, number, total_cycles, work_sessions_completed,
		       current_session_id, status, start_time, end_time,
		       created_at, updated_at
		FROM cycles
		WHERE status IN ('active', 'paused')
		ORDER BY created_at DESC
		LIMIT 1
	`

	row := r.db.db.QueryRow(query)
	return r.scanCycle(row)
}

// FindByStatus finds cycles by status
func (r *CycleRepository) FindByStatus(status domain.CycleStatus) ([]*domain.Cycle, error) {
	query := `
		SELECT id, number, total_cycles, work_sessions_completed,
		       current_session_id, status, start_time, end_time,
		       created_at, updated_at
		FROM cycles WHERE status = ? ORDER BY created_at DESC
	`

	rows, err := r.db.db.Query(query, string(status))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cycles []*domain.Cycle
	for rows.Next() {
		cycle, err := r.scanCycleFromRows(rows)
		if err != nil {
			return nil, err
		}
		cycles = append(cycles, cycle)
	}

	return cycles, rows.Err()
}

// Update updates an existing cycle
func (r *CycleRepository) Update(cycle *domain.Cycle) error {
	query := `
		UPDATE cycles
		SET number = ?, total_cycles = ?, work_sessions_completed = ?,
		    current_session_id = ?, status = ?, end_time = ?, updated_at = ?
		WHERE id = ?
	`

	var endTimeStr sql.NullString
	if cycle.EndTime != nil {
		endTimeStr.String = cycle.EndTime.Format(time.RFC3339)
		endTimeStr.Valid = true
	}

	var currentSessionID sql.NullString
	if cycle.CurrentSessionID != nil {
		currentSessionID.String = *cycle.CurrentSessionID
		currentSessionID.Valid = true
	}

	_, err := r.db.db.Exec(
		query,
		cycle.Number,
		cycle.TotalCycles,
		cycle.WorkSessionsCompleted,
		currentSessionID,
		string(cycle.Status),
		endTimeStr,
		cycle.UpdatedAt.Format(time.RFC3339),
		cycle.ID,
	)

	return err
}

// Delete deletes a cycle by ID
func (r *CycleRepository) Delete(id string) error {
	query := `DELETE FROM cycles WHERE id = ?`
	_, err := r.db.db.Exec(query, id)
	return err
}

// FindByDateRange finds cycles within a date range
func (r *CycleRepository) FindByDateRange(start, end time.Time) ([]*domain.Cycle, error) {
	query := `
		SELECT id, number, total_cycles, work_sessions_completed,
		       current_session_id, status, start_time, end_time,
		       created_at, updated_at
		FROM cycles
		WHERE start_time >= ? AND start_time < ?
		ORDER BY start_time DESC
	`

	rows, err := r.db.db.Query(query, start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cycles []*domain.Cycle
	for rows.Next() {
		cycle, err := r.scanCycleFromRows(rows)
		if err != nil {
			return nil, err
		}
		cycles = append(cycles, cycle)
	}

	return cycles, rows.Err()
}

// FindAll returns all cycles
func (r *CycleRepository) FindAll() ([]*domain.Cycle, error) {
	query := `
		SELECT id, number, total_cycles, work_sessions_completed,
		       current_session_id, status, start_time, end_time,
		       created_at, updated_at
		FROM cycles ORDER BY created_at DESC
	`

	rows, err := r.db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cycles []*domain.Cycle
	for rows.Next() {
		cycle, err := r.scanCycleFromRows(rows)
		if err != nil {
			return nil, err
		}
		cycles = append(cycles, cycle)
	}

	return cycles, rows.Err()
}

// Helper methods

func (r *CycleRepository) scanCycle(row *sql.Row) (*domain.Cycle, error) {
	var cycle domain.Cycle
	var endTimeStr sql.NullString
	var currentSessionID sql.NullString
	var startTimeStr, createdAtStr, updatedAtStr string
	var status string

	err := row.Scan(
		&cycle.ID,
		&cycle.Number,
		&cycle.TotalCycles,
		&cycle.WorkSessionsCompleted,
		&currentSessionID,
		&status,
		&startTimeStr,
		&endTimeStr,
		&createdAtStr,
		&updatedAtStr,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return r.populateCycleTimes(&cycle, status, currentSessionID, endTimeStr, startTimeStr, createdAtStr, updatedAtStr)
}

func (r *CycleRepository) scanCycleFromRows(rows *sql.Rows) (*domain.Cycle, error) {
	var cycle domain.Cycle
	var endTimeStr sql.NullString
	var currentSessionID sql.NullString
	var startTimeStr, createdAtStr, updatedAtStr string
	var status string

	err := rows.Scan(
		&cycle.ID,
		&cycle.Number,
		&cycle.TotalCycles,
		&cycle.WorkSessionsCompleted,
		&currentSessionID,
		&status,
		&startTimeStr,
		&endTimeStr,
		&createdAtStr,
		&updatedAtStr,
	)

	if err != nil {
		return nil, err
	}

	return r.populateCycleTimes(&cycle, status, currentSessionID, endTimeStr, startTimeStr, createdAtStr, updatedAtStr)
}

func (r *CycleRepository) populateCycleTimes(cycle *domain.Cycle, status string, currentSessionID sql.NullString, endTimeStr sql.NullString, startTimeStr, createdAtStr, updatedAtStr string) (*domain.Cycle, error) {
	// Parse status
	cycle.Status = domain.CycleStatus(status)

	// Parse current session ID
	if currentSessionID.Valid {
		cycle.CurrentSessionID = &currentSessionID.String
	}

	// Parse end time
	if endTimeStr.Valid {
		endTime, err := time.Parse(time.RFC3339, endTimeStr.String)
		if err != nil {
			return nil, fmt.Errorf("failed to parse end_time: %w", err)
		}
		cycle.EndTime = &endTime
	}

	// Parse timestamps
	startTime, err := time.Parse(time.RFC3339, startTimeStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse start_time: %w", err)
	}
	cycle.StartTime = startTime

	createdAt, err := time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}
	cycle.CreatedAt = createdAt

	updatedAt, err := time.Parse(time.RFC3339, updatedAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse updated_at: %w", err)
	}
	cycle.UpdatedAt = updatedAt

	return cycle, nil
}