package infrastructure

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"piki-pomodoro/internal/domain"
)

// Database represents the SQLite database connection and operations
type Database struct {
	db       *sql.DB
	dbPath   string
	migrator *Migrator
}

// NewDatabase creates a new database connection
func NewDatabase(dbPath string) (*Database, error) {
	// Ensure directory exists
	if err := ensureDirectoryExists(filepath.Dir(dbPath)); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on&_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(1) // SQLite works best with single connection
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	database := &Database{
		db:     db,
		dbPath: dbPath,
	}

	// Initialize migrator
	database.migrator = NewMigrator(db)

	return database, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// GetDB returns the underlying sql.DB instance
func (d *Database) GetDB() *sql.DB {
	return d.db
}

// GetPath returns the database file path
func (d *Database) GetPath() string {
	return d.dbPath
}

// Migrate runs database migrations
func (d *Database) Migrate() error {
	return d.migrator.Migrate()
}

// GetVersion returns the current database schema version
func (d *Database) GetVersion() (int, error) {
	return d.migrator.GetCurrentVersion()
}

// Transaction executes a function within a database transaction
func (d *Database) Transaction(fn func(*sql.Tx) error) error {
	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	err = fn(tx)
	return err
}

// Migrator handles database schema migrations
type Migrator struct {
	db *sql.DB
}

// NewMigrator creates a new migrator
func NewMigrator(db *sql.DB) *Migrator {
	return &Migrator{db: db}
}

// Migration represents a database migration
type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string
}

// GetMigrations returns all available migrations
func (m *Migrator) GetMigrations() []Migration {
	return []Migration{
		{
			Version: 1,
			Name:    "initial_schema",
			Up: `
				-- Schema version table
				CREATE TABLE IF NOT EXISTS schema_version (
					table_name TEXT PRIMARY KEY NOT NULL,
					version INTEGER NOT NULL,
					applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
				);

				-- Sessions table
				CREATE TABLE IF NOT EXISTS sessions (
					id TEXT PRIMARY KEY NOT NULL,
					type TEXT NOT NULL CHECK(type IN ('work', 'short_break', 'long_break')),
					phase TEXT NOT NULL CHECK(phase IN ('active', 'completed', 'interrupted')),
					start_time DATETIME NOT NULL,
					end_time DATETIME,
					planned_duration INTEGER NOT NULL,
					actual_duration INTEGER,
					cycle_id TEXT NOT NULL,
					created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					FOREIGN KEY (cycle_id) REFERENCES cycles(id)
				);

				-- Cycles table
				CREATE TABLE IF NOT EXISTS cycles (
					id TEXT PRIMARY KEY NOT NULL,
					number INTEGER NOT NULL,
					total_cycles INTEGER NOT NULL DEFAULT 4,
					work_sessions_completed INTEGER NOT NULL DEFAULT 0,
					current_session_id TEXT,
					status TEXT NOT NULL CHECK(status IN ('active', 'completed', 'paused')) DEFAULT 'active',
					start_time DATETIME NOT NULL,
					end_time DATETIME,
					created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					FOREIGN KEY (current_session_id) REFERENCES sessions(id)
				);

				-- Statistics table
				CREATE TABLE IF NOT EXISTS statistics (
					id TEXT PRIMARY KEY NOT NULL,
					date DATE NOT NULL,
					period_type TEXT NOT NULL CHECK(period_type IN ('daily', 'weekly', 'monthly', 'all_time')),
					work_time_seconds INTEGER NOT NULL DEFAULT 0,
					break_time_seconds INTEGER NOT NULL DEFAULT 0,
					work_sessions_completed INTEGER NOT NULL DEFAULT 0,
					work_sessions_in_progress INTEGER NOT NULL DEFAULT 0,
					break_sessions_completed INTEGER NOT NULL DEFAULT 0,
					cycles_completed INTEGER NOT NULL DEFAULT 0,
					completion_rate REAL NOT NULL DEFAULT 0.0,
					current_streak INTEGER NOT NULL DEFAULT 0,
					total_sessions_ever INTEGER NOT NULL DEFAULT 0,
					created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					UNIQUE(date, period_type)
				);

				-- App state table
				CREATE TABLE IF NOT EXISTS app_state (
					key TEXT PRIMARY KEY NOT NULL,
					value TEXT NOT NULL,
					value_type TEXT NOT NULL CHECK(value_type IN ('string', 'integer', 'boolean', 'json')) DEFAULT 'string',
					description TEXT,
					is_system BOOLEAN NOT NULL DEFAULT 0,
					created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
				);
			`,
			Down: `
				DROP TABLE IF EXISTS app_state;
				DROP TABLE IF EXISTS statistics;
				DROP TABLE IF EXISTS cycles;
				DROP TABLE IF EXISTS sessions;
				DROP TABLE IF EXISTS schema_version;
			`,
		},
		{
			Version: 2,
			Name:    "create_indexes",
			Up: `
				-- Indexes for sessions table
				CREATE INDEX IF NOT EXISTS idx_sessions_cycle_id ON sessions(cycle_id);
				CREATE INDEX IF NOT EXISTS idx_sessions_start_time ON sessions(start_time);
				CREATE INDEX IF NOT EXISTS idx_sessions_type_phase ON sessions(type, phase);

				-- Indexes for cycles table
				CREATE INDEX IF NOT EXISTS idx_cycles_status ON cycles(status);
				CREATE INDEX IF NOT EXISTS idx_cycles_start_time ON cycles(start_time);
				CREATE INDEX IF NOT EXISTS idx_cycles_current_session ON cycles(current_session_id);

				-- Indexes for statistics table
				CREATE INDEX IF NOT EXISTS idx_statistics_date ON statistics(date);
				CREATE INDEX IF NOT EXISTS idx_statistics_period_type ON statistics(period_type);
				CREATE INDEX IF NOT EXISTS idx_statistics_date_period ON statistics(date, period_type);
				CREATE INDEX IF NOT EXISTS idx_statistics_updated_at ON statistics(updated_at);

				-- Indexes for app_state table
				CREATE INDEX IF NOT EXISTS idx_app_state_is_system ON app_state(is_system);
				CREATE INDEX IF NOT EXISTS idx_app_state_value_type ON app_state(value_type);
				CREATE INDEX IF NOT EXISTS idx_app_state_updated_at ON app_state(updated_at);
			`,
			Down: `
				DROP INDEX IF EXISTS idx_app_state_updated_at;
				DROP INDEX IF EXISTS idx_app_state_value_type;
				DROP INDEX IF EXISTS idx_app_state_is_system;
				DROP INDEX IF EXISTS idx_statistics_updated_at;
				DROP INDEX IF EXISTS idx_statistics_date_period;
				DROP INDEX IF EXISTS idx_statistics_period_type;
				DROP INDEX IF EXISTS idx_statistics_date;
				DROP INDEX IF EXISTS idx_cycles_current_session;
				DROP INDEX IF EXISTS idx_cycles_start_time;
				DROP INDEX IF EXISTS idx_cycles_status;
				DROP INDEX IF EXISTS idx_sessions_type_phase;
				DROP INDEX IF EXISTS idx_sessions_start_time;
				DROP INDEX IF EXISTS idx_sessions_cycle_id;
			`,
		},
	}
}

// Migrate runs all pending migrations
func (m *Migrator) Migrate() error {
	// Create schema_version table if it doesn't exist
	if err := m.createSchemaVersionTable(); err != nil {
		return err
	}

	// Get current version
	currentVersion, err := m.GetCurrentVersion()
	if err != nil {
		return err
	}

	// Get all migrations
	migrations := m.GetMigrations()

	// Apply pending migrations
	for _, migration := range migrations {
		if migration.Version > currentVersion {
			if err := m.applyMigration(migration); err != nil {
				return fmt.Errorf("failed to apply migration %d: %w", migration.Version, err)
			}
		}
	}

	return nil
}

// GetCurrentVersion returns the current schema version
func (m *Migrator) GetCurrentVersion() (int, error) {
	var version int
	err := m.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get current version: %w", err)
	}
	return version, nil
}

// createSchemaVersionTable creates the schema_version table
func (m *Migrator) createSchemaVersionTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_version (
			table_name TEXT PRIMARY KEY NOT NULL,
			version INTEGER NOT NULL,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := m.db.Exec(query)
	return err
}

// applyMigration applies a single migration
func (m *Migrator) applyMigration(migration Migration) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Execute migration
	if _, err := tx.Exec(migration.Up); err != nil {
		return err
	}

	// Record migration in schema_version table
	insertQuery := `
		INSERT OR REPLACE INTO schema_version (table_name, version, applied_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
	`
	if _, err := tx.Exec(insertQuery, migration.Name, migration.Version); err != nil {
		return err
	}

	return tx.Commit()
}

// Rollback rolls back a migration
func (m *Migrator) Rollback(targetVersion int) error {
	currentVersion, err := m.GetCurrentVersion()
	if err != nil {
		return err
	}

	if targetVersion >= currentVersion {
		return fmt.Errorf("target version %d is not less than current version %d", targetVersion, currentVersion)
	}

	migrations := m.GetMigrations()

	// Roll back migrations in reverse order
	for i := len(migrations) - 1; i >= 0; i-- {
		migration := migrations[i]
		if migration.Version > targetVersion && migration.Version <= currentVersion {
			if err := m.rollbackMigration(migration); err != nil {
				return fmt.Errorf("failed to rollback migration %d: %w", migration.Version, err)
			}
		}
	}

	return nil
}

// rollbackMigration rolls back a single migration
func (m *Migrator) rollbackMigration(migration Migration) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Execute rollback
	if _, err := tx.Exec(migration.Down); err != nil {
		return err
	}

	// Remove from schema_version table
	deleteQuery := `DELETE FROM schema_version WHERE table_name = ?`
	if _, err := tx.Exec(deleteQuery, migration.Name); err != nil {
		return err
	}

	return tx.Commit()
}

// Repository implementations

// SessionRepository implementation
type SessionRepository struct {
	db *Database
}

// NewSessionRepository creates a new session repository
func NewSessionRepository(db *Database) *SessionRepository {
	return &SessionRepository{db: db}
}

// Save saves a session to the database
func (r *SessionRepository) Save(session *domain.Session) error {
	query := `
		INSERT INTO sessions (
			id, type, phase, start_time, end_time, planned_duration,
			actual_duration, cycle_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	var endTime *string
	if session.EndTime != nil {
		endTimeStr := session.EndTime.Format(time.RFC3339)
		endTime = &endTimeStr
	}

	var actualDuration *int64
	if session.ActualDuration != nil {
		duration := int64(session.ActualDuration.Seconds())
		actualDuration = &duration
	}

	_, err := r.db.db.Exec(query,
		session.ID,
		session.Type,
		session.Phase,
		session.StartTime.Format(time.RFC3339),
		endTime,
		int64(session.PlannedDuration.Seconds()),
		actualDuration,
		session.CycleID,
		session.CreatedAt.Format(time.RFC3339),
		session.UpdatedAt.Format(time.RFC3339),
	)

	return err
}

// FindByID finds a session by ID
func (r *SessionRepository) FindByID(id string) (*domain.Session, error) {
	query := `
		SELECT id, type, phase, start_time, end_time, planned_duration,
			   actual_duration, cycle_id, created_at, updated_at
		FROM sessions WHERE id = ?
	`

	row := r.db.db.QueryRow(query, id)
	return r.scanSession(row)
}

// FindActiveSession finds the currently active session
func (r *SessionRepository) FindActiveSession() (*domain.Session, error) {
	query := `
		SELECT id, type, phase, start_time, end_time, planned_duration,
			   actual_duration, cycle_id, created_at, updated_at
		FROM sessions WHERE phase = 'active' LIMIT 1
	`

	row := r.db.db.QueryRow(query)
	session, err := r.scanSession(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return session, err
}

// FindInterruptedSession finds the most recent interrupted session
func (r *SessionRepository) FindInterruptedSession() (*domain.Session, error) {
	query := `
		SELECT id, type, phase, start_time, end_time, planned_duration,
			   actual_duration, cycle_id, created_at, updated_at
		FROM sessions
		WHERE phase = 'interrupted'
		ORDER BY updated_at DESC
		LIMIT 1
	`

	row := r.db.db.QueryRow(query)
	session, err := r.scanSession(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return session, err
}

// FindByCycleID finds all sessions for a cycle
func (r *SessionRepository) FindByCycleID(cycleID string) ([]*domain.Session, error) {
	query := `
		SELECT id, type, phase, start_time, end_time, planned_duration,
			   actual_duration, cycle_id, created_at, updated_at
		FROM sessions
		WHERE cycle_id = ?
		ORDER BY start_time ASC
	`

	rows, err := r.db.db.Query(query, cycleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*domain.Session
	for rows.Next() {
		session, err := r.scanSessionFromRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

// FindByDateRange finds sessions within a date range
func (r *SessionRepository) FindByDateRange(start, end time.Time) ([]*domain.Session, error) {
	query := `
		SELECT id, type, phase, start_time, end_time, planned_duration,
			   actual_duration, cycle_id, created_at, updated_at
		FROM sessions
		WHERE start_time >= ? AND start_time < ?
		ORDER BY start_time ASC
	`

	rows, err := r.db.db.Query(query, start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*domain.Session
	for rows.Next() {
		session, err := r.scanSessionFromRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

// Update updates a session
func (r *SessionRepository) Update(session *domain.Session) error {
	query := `
		UPDATE sessions SET
			type = ?, phase = ?, start_time = ?, end_time = ?,
			planned_duration = ?, actual_duration = ?, cycle_id = ?, updated_at = ?
		WHERE id = ?
	`

	var endTime *string
	if session.EndTime != nil {
		endTimeStr := session.EndTime.Format(time.RFC3339)
		endTime = &endTimeStr
	}

	var actualDuration *int64
	if session.ActualDuration != nil {
		duration := int64(session.ActualDuration.Seconds())
		actualDuration = &duration
	}

	_, err := r.db.db.Exec(query,
		session.Type,
		session.Phase,
		session.StartTime.Format(time.RFC3339),
		endTime,
		int64(session.PlannedDuration.Seconds()),
		actualDuration,
		session.CycleID,
		time.Now().Format(time.RFC3339),
		session.ID,
	)

	return err
}

// Delete deletes a session
func (r *SessionRepository) Delete(id string) error {
	query := `DELETE FROM sessions WHERE id = ?`
	_, err := r.db.db.Exec(query, id)
	return err
}

// Helper methods for session scanning
func (r *SessionRepository) scanSession(row *sql.Row) (*domain.Session, error) {
	var session domain.Session
	var endTime sql.NullString
	var plannedDurationSeconds, actualDurationSeconds sql.NullInt64
	var startTimeStr, createdAtStr, updatedAtStr string

	err := row.Scan(
		&session.ID,
		&session.Type,
		&session.Phase,
		&startTimeStr,
		&endTime,
		&plannedDurationSeconds,
		&actualDurationSeconds,
		&session.CycleID,
		&createdAtStr,
		&updatedAtStr,
	)

	if err != nil {
		return nil, err
	}

	return r.populateSessionTimes(&session, startTimeStr, endTime, plannedDurationSeconds, actualDurationSeconds, createdAtStr, updatedAtStr)
}

func (r *SessionRepository) scanSessionFromRows(rows *sql.Rows) (*domain.Session, error) {
	var session domain.Session
	var endTime sql.NullString
	var plannedDurationSeconds, actualDurationSeconds sql.NullInt64
	var startTimeStr, createdAtStr, updatedAtStr string

	err := rows.Scan(
		&session.ID,
		&session.Type,
		&session.Phase,
		&startTimeStr,
		&endTime,
		&plannedDurationSeconds,
		&actualDurationSeconds,
		&session.CycleID,
		&createdAtStr,
		&updatedAtStr,
	)

	if err != nil {
		return nil, err
	}

	return r.populateSessionTimes(&session, startTimeStr, endTime, plannedDurationSeconds, actualDurationSeconds, createdAtStr, updatedAtStr)
}

func (r *SessionRepository) populateSessionTimes(
	session *domain.Session,
	startTimeStr string,
	endTime sql.NullString,
	plannedDurationSeconds sql.NullInt64,
	actualDurationSeconds sql.NullInt64,
	createdAtStr, updatedAtStr string,
) (*domain.Session, error) {
	var err error

	session.StartTime, err = time.Parse(time.RFC3339, startTimeStr)
	if err != nil {
		return nil, err
	}

	if endTime.Valid {
		endTimeParsed, err := time.Parse(time.RFC3339, endTime.String)
		if err != nil {
			return nil, err
		}
		session.EndTime = &endTimeParsed
	}

	if plannedDurationSeconds.Valid {
		session.PlannedDuration = time.Duration(plannedDurationSeconds.Int64) * time.Second
	}

	if actualDurationSeconds.Valid {
		duration := time.Duration(actualDurationSeconds.Int64) * time.Second
		session.ActualDuration = &duration
	}

	session.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		return nil, err
	}

	session.UpdatedAt, err = time.Parse(time.RFC3339, updatedAtStr)
	if err != nil {
		return nil, err
	}

	return session, nil
}

// Helper function to ensure directory exists
func ensureDirectoryExists(dir string) error {
	return os.MkdirAll(dir, 0755)
}