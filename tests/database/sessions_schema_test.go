package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "github.com/mattn/go-sqlite3"
)

// TestSessionsTableSchema tests the sessions table schema contract
// This test MUST FAIL initially - we haven't created the schema yet
func TestSessionsTableSchema(t *testing.T) {
	// Create temporary database for testing
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_sessions.db")

	// This will fail initially because we haven't implemented database initialization
	db, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err, "Should be able to open database")
	defer db.Close()

	// This query will fail because the table doesn't exist yet
	// When implemented, the sessions table should have this exact schema
	expectedSchema := `
	CREATE TABLE sessions (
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
	)`

	// Try to query the schema - this will fail initially
	var schemaSQL string
	err = db.QueryRow("SELECT sql FROM sqlite_master WHERE type='table' AND name='sessions'").Scan(&schemaSQL)
	require.NoError(t, err, "Sessions table should exist")

	// Verify required columns exist with correct types and constraints
	tests := []struct {
		name     string
		query    string
		expected interface{}
	}{
		{
			name:     "id column is primary key text",
			query:    "PRAGMA table_info(sessions)",
			expected: "should contain id column",
		},
		{
			name:     "type column has check constraint",
			query:    "SELECT sql FROM sqlite_master WHERE name='sessions'",
			expected: "CHECK(type IN ('work', 'short_break', 'long_break'))",
		},
		{
			name:     "phase column has check constraint",
			query:    "SELECT sql FROM sqlite_master WHERE name='sessions'",
			expected: "CHECK(phase IN ('active', 'completed', 'interrupted'))",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// These will fail initially - correct for TDD
			switch tt.name {
			case "id column is primary key text":
				rows, err := db.Query(tt.query)
				require.NoError(t, err)
				defer rows.Close()

				found := false
				for rows.Next() {
					var cid int
					var name, dtype string
					var notnull, pk int
					var dfltValue sql.NullString

					err := rows.Scan(&cid, &name, &dtype, &notnull, &dfltValue, &pk)
					require.NoError(t, err)

					if name == "id" && dtype == "TEXT" && pk == 1 {
						found = true
						break
					}
				}
				assert.True(t, found, "Should have id column as TEXT PRIMARY KEY")

			default:
				rows, err := db.Query(tt.query)
				require.NoError(t, err)
				defer rows.Close()

				if rows.Next() {
					var sql string
					err := rows.Scan(&sql)
					require.NoError(t, err)
					assert.Contains(t, sql, tt.expected.(string))
				}
			}
		})
	}
}

// TestSessionsTableIndexes tests required indexes for performance
func TestSessionsTableIndexes(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_sessions_indexes.db")

	db, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer db.Close()

	// Test required indexes exist - will fail initially
	expectedIndexes := []struct {
		name    string
		table   string
		columns string
	}{
		{
			name:    "idx_sessions_cycle_id",
			table:   "sessions",
			columns: "cycle_id",
		},
		{
			name:    "idx_sessions_start_time",
			table:   "sessions",
			columns: "start_time",
		},
		{
			name:    "idx_sessions_type_phase",
			table:   "sessions",
			columns: "type,phase",
		},
	}

	for _, idx := range expectedIndexes {
		t.Run("index_"+idx.name, func(t *testing.T) {
			var indexSQL string
			err := db.QueryRow("SELECT sql FROM sqlite_master WHERE type='index' AND name=?", idx.name).Scan(&indexSQL)
			require.NoError(t, err, "Index %s should exist", idx.name)
			assert.Contains(t, indexSQL, idx.table, "Index should be on correct table")
			assert.Contains(t, indexSQL, idx.columns, "Index should cover correct columns")
		})
	}
}

// TestSessionsTableConstraints tests foreign key and check constraints
func TestSessionsTableConstraints(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_sessions_constraints.db")

	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	require.NoError(t, err)
	defer db.Close()

	t.Run("foreign key constraint to cycles table", func(t *testing.T) {
		// This will fail initially - test structure is correct
		_, err := db.Exec(`
			INSERT INTO sessions (id, type, phase, start_time, planned_duration, cycle_id)
			VALUES ('test-id', 'work', 'active', datetime('now'), 1500, 'non-existent-cycle')
		`)
		assert.Error(t, err, "Should fail with foreign key constraint violation")
		assert.Contains(t, err.Error(), "FOREIGN KEY constraint failed")
	})

	t.Run("type check constraint", func(t *testing.T) {
		// Should fail with invalid type
		_, err := db.Exec(`
			INSERT INTO sessions (id, type, phase, start_time, planned_duration, cycle_id)
			VALUES ('test-id', 'invalid_type', 'active', datetime('now'), 1500, 'cycle-id')
		`)
		assert.Error(t, err, "Should fail with check constraint violation")
		assert.Contains(t, err.Error(), "CHECK constraint failed")
	})

	t.Run("phase check constraint", func(t *testing.T) {
		// Should fail with invalid phase
		_, err := db.Exec(`
			INSERT INTO sessions (id, type, phase, start_time, planned_duration, cycle_id)
			VALUES ('test-id', 'work', 'invalid_phase', datetime('now'), 1500, 'cycle-id')
		`)
		assert.Error(t, err, "Should fail with check constraint violation")
		assert.Contains(t, err.Error(), "CHECK constraint failed")
	})
}

// TestSessionsTableMigration tests schema migration and versioning
func TestSessionsTableMigration(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_sessions_migration.db")

	// This will fail initially - migration system not implemented
	db, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer db.Close()

	t.Run("schema version tracking", func(t *testing.T) {
		// Should have schema_version table to track migrations
		var version int
		err := db.QueryRow("SELECT version FROM schema_version WHERE table_name='sessions'").Scan(&version)
		require.NoError(t, err, "Should track schema version")
		assert.Greater(t, version, 0, "Version should be positive")
	})

	t.Run("migration creates table idempotently", func(t *testing.T) {
		// Running migration multiple times should not error
		// This tests the "CREATE TABLE IF NOT EXISTS" behavior
		// Will fail initially - no migration system
		t.Skip("Skipping until migration system is implemented")
	})
}

// TestSessionsTableDataIntegrity tests data validation and integrity
func TestSessionsTableDataIntegrity(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_sessions_integrity.db")

	db, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer db.Close()

	t.Run("required fields are not null", func(t *testing.T) {
		// Test NOT NULL constraints
		requiredFields := []string{"id", "type", "phase", "start_time", "planned_duration", "cycle_id"}

		for _, field := range requiredFields {
			t.Run("field_"+field, func(t *testing.T) {
				// This will fail initially - table doesn't exist
				query := `INSERT INTO sessions (id, type, phase, start_time, planned_duration, cycle_id) VALUES (?, ?, ?, ?, ?, ?)`
				values := []interface{}{"test-id", "work", "active", "2023-01-01 10:00:00", 1500, "cycle-id"}

				// Set the field being tested to NULL
				for i, f := range []string{"id", "type", "phase", "start_time", "planned_duration", "cycle_id"} {
					if f == field {
						values[i] = nil
						break
					}
				}

				_, err := db.Exec(query, values...)
				assert.Error(t, err, "Should fail when %s is NULL", field)
				assert.Contains(t, err.Error(), "NOT NULL constraint failed")
			})
		}
	})

	t.Run("timestamps are valid", func(t *testing.T) {
		// created_at and updated_at should default to CURRENT_TIMESTAMP
		// Will fail initially - correct test structure
		t.Skip("Skipping until table is created")
	})
}

// Helper function to clean up test database
func cleanupTestDB(dbPath string) {
	os.Remove(dbPath)
}