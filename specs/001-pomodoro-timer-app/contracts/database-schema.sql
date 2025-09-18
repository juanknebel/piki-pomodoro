-- Database Schema for Piki Pomodoro
-- SQLite database schema with all tables, indexes, and constraints

-- Enable foreign key constraints
PRAGMA foreign_keys = ON;

-- Sessions table: Individual timer sessions (work/break)
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    type INTEGER NOT NULL, -- 0=work, 1=short_break, 2=long_break
    start_time INTEGER NOT NULL, -- Unix timestamp
    end_time INTEGER, -- Unix timestamp, NULL if active
    planned_duration INTEGER NOT NULL, -- Duration in seconds
    actual_duration INTEGER, -- Actual duration in seconds, NULL if active
    remaining_duration INTEGER, -- Time left when interrupted (for resumption)
    status INTEGER NOT NULL, -- 0=active, 1=completed, 2=interrupted
    cycle_id TEXT NOT NULL,
    phase TEXT NOT NULL, -- Descriptive phase name
    created_at INTEGER NOT NULL, -- Unix timestamp
    updated_at INTEGER NOT NULL, -- Unix timestamp
    FOREIGN KEY (cycle_id) REFERENCES cycles(id) ON DELETE CASCADE,
    CHECK (type IN (0, 1, 2)),
    CHECK (status IN (0, 1, 2)),
    CHECK (start_time > 0),
    CHECK (end_time IS NULL OR end_time > start_time),
    CHECK (planned_duration > 0),
    CHECK (actual_duration IS NULL OR actual_duration >= 0),
    CHECK (remaining_duration IS NULL OR remaining_duration >= 0),
    CHECK (remaining_duration IS NULL OR remaining_duration <= planned_duration),
    CHECK (created_at > 0),
    CHECK (updated_at >= created_at)
);

-- Cycles table: Groups of work sessions leading to breaks
CREATE TABLE cycles (
    id TEXT PRIMARY KEY,
    number INTEGER NOT NULL, -- 1-4, cycle number in sequence
    start_time INTEGER NOT NULL, -- Unix timestamp
    end_time INTEGER, -- Unix timestamp, NULL if active
    status INTEGER NOT NULL, -- 0=active, 1=completed, 2=interrupted
    work_sessions_completed INTEGER NOT NULL DEFAULT 0, -- 0-4
    next_break_type INTEGER NOT NULL, -- 1=short_break, 2=long_break
    created_at INTEGER NOT NULL, -- Unix timestamp
    updated_at INTEGER NOT NULL, -- Unix timestamp
    CHECK (number BETWEEN 1 AND 4),
    CHECK (status IN (0, 1, 2)),
    CHECK (work_sessions_completed BETWEEN 0 AND 4),
    CHECK (next_break_type IN (1, 2)),
    CHECK (start_time > 0),
    CHECK (end_time IS NULL OR end_time > start_time),
    CHECK (created_at > 0),
    CHECK (updated_at >= created_at),
    -- Business rule: cycles 1-3 have short breaks, cycle 4 has long break
    CHECK (
        (number BETWEEN 1 AND 3 AND next_break_type = 1) OR
        (number = 4 AND next_break_type = 2)
    )
);

-- Statistics table: Aggregated data for reporting
CREATE TABLE statistics (
    id TEXT PRIMARY KEY,
    period INTEGER NOT NULL, -- 0=daily, 1=weekly, 2=monthly, 3=all_time
    date INTEGER NOT NULL, -- Unix timestamp (start of period)
    total_work_time INTEGER NOT NULL DEFAULT 0, -- Total work seconds
    total_break_time INTEGER NOT NULL DEFAULT 0, -- Total break seconds
    work_sessions_completed INTEGER NOT NULL DEFAULT 0,
    break_sessions_completed INTEGER NOT NULL DEFAULT 0,
    cycles_completed INTEGER NOT NULL DEFAULT 0,
    average_session_duration INTEGER NOT NULL DEFAULT 0, -- Average work session in seconds
    longest_streak INTEGER NOT NULL DEFAULT 0, -- Longest consecutive completed sessions
    last_updated INTEGER NOT NULL, -- Unix timestamp
    CHECK (period IN (0, 1, 2, 3)),
    CHECK (date > 0),
    CHECK (total_work_time >= 0),
    CHECK (total_break_time >= 0),
    CHECK (work_sessions_completed >= 0),
    CHECK (break_sessions_completed >= 0),
    CHECK (cycles_completed >= 0),
    CHECK (average_session_duration >= 0),
    CHECK (longest_streak >= 0),
    CHECK (last_updated > 0),
    UNIQUE(period, date)
);

-- App state table: Current application state (singleton)
CREATE TABLE app_state (
    id TEXT PRIMARY KEY DEFAULT 'singleton',
    current_session_id TEXT,
    current_cycle_id TEXT,
    process_id INTEGER, -- PID of running session process
    process_start_time INTEGER, -- When current process started
    last_activity_time INTEGER NOT NULL, -- Unix timestamp
    total_sessions_ever INTEGER NOT NULL DEFAULT 0,
    total_cycles_ever INTEGER NOT NULL DEFAULT 0,
    last_interrupted_session_id TEXT, -- For resumption
    updated_at INTEGER NOT NULL, -- Unix timestamp
    CHECK (id = 'singleton'), -- Enforce singleton pattern
    CHECK (process_id IS NULL OR process_id > 0),
    CHECK (process_start_time IS NULL OR process_id IS NOT NULL),
    CHECK (last_activity_time > 0),
    CHECK (total_sessions_ever >= 0),
    CHECK (total_cycles_ever >= 0),
    CHECK (updated_at > 0),
    FOREIGN KEY (current_session_id) REFERENCES sessions(id) ON DELETE SET NULL,
    FOREIGN KEY (current_cycle_id) REFERENCES cycles(id) ON DELETE SET NULL,
    FOREIGN KEY (last_interrupted_session_id) REFERENCES sessions(id) ON DELETE SET NULL
);

-- Performance indexes
CREATE INDEX idx_sessions_type ON sessions(type);
CREATE INDEX idx_sessions_start_time ON sessions(start_time);
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_sessions_cycle_id ON sessions(cycle_id);
CREATE INDEX idx_sessions_phase ON sessions(phase);
CREATE INDEX idx_sessions_created_at ON sessions(created_at);

CREATE INDEX idx_cycles_number ON cycles(number);
CREATE INDEX idx_cycles_start_time ON cycles(start_time);
CREATE INDEX idx_cycles_status ON cycles(status);
CREATE INDEX idx_cycles_created_at ON cycles(created_at);

CREATE INDEX idx_statistics_period ON statistics(period);
CREATE INDEX idx_statistics_date ON statistics(date);
CREATE INDEX idx_statistics_last_updated ON statistics(last_updated);

-- Insert default app state record
INSERT OR IGNORE INTO app_state (
    id,
    last_activity_time,
    total_sessions_ever,
    total_cycles_ever,
    updated_at
) VALUES (
    'singleton',
    strftime('%s', 'now'),
    0,
    0,
    strftime('%s', 'now')
);

-- Views for common queries
CREATE VIEW active_session AS
SELECT s.*, c.number as cycle_number
FROM sessions s
JOIN cycles c ON s.cycle_id = c.id
WHERE s.status = 0; -- active status

CREATE VIEW current_cycle AS
SELECT *
FROM cycles
WHERE status = 0 -- active status
LIMIT 1;

CREATE VIEW daily_stats AS
SELECT
    date(start_time, 'unixepoch') as day,
    COUNT(CASE WHEN type = 0 AND status = 1 THEN 1 END) as work_sessions,
    COUNT(CASE WHEN type IN (1,2) AND status = 1 THEN 1 END) as break_sessions,
    SUM(CASE WHEN type = 0 AND status = 1 THEN actual_duration ELSE 0 END) as total_work_time,
    SUM(CASE WHEN type IN (1,2) AND status = 1 THEN actual_duration ELSE 0 END) as total_break_time
FROM sessions
WHERE status = 1 -- completed only
GROUP BY date(start_time, 'unixepoch')
ORDER BY day DESC;

-- Triggers for data consistency
CREATE TRIGGER update_session_timestamp
AFTER UPDATE ON sessions
BEGIN
    UPDATE sessions SET updated_at = strftime('%s', 'now') WHERE id = NEW.id;
END;

CREATE TRIGGER update_cycle_timestamp
AFTER UPDATE ON cycles
BEGIN
    UPDATE cycles SET updated_at = strftime('%s', 'now') WHERE id = NEW.id;
END;

CREATE TRIGGER update_app_state_timestamp
AFTER UPDATE ON app_state
BEGIN
    UPDATE app_state SET updated_at = strftime('%s', 'now') WHERE id = NEW.id;
END;

-- Trigger to update cycle work session count
CREATE TRIGGER update_cycle_sessions
AFTER UPDATE OF status ON sessions
WHEN NEW.status = 1 AND NEW.type = 0 -- completed work session
BEGIN
    UPDATE cycles
    SET work_sessions_completed = (
        SELECT COUNT(*)
        FROM sessions
        WHERE cycle_id = NEW.cycle_id
        AND type = 0
        AND status = 1
    )
    WHERE id = NEW.cycle_id;
END;

-- Trigger to prevent multiple active sessions
CREATE TRIGGER prevent_multiple_active_sessions
BEFORE INSERT ON sessions
WHEN NEW.status = 0 -- trying to insert active session
BEGIN
    SELECT CASE
        WHEN (SELECT COUNT(*) FROM sessions WHERE status = 0) > 0
        THEN RAISE(ABORT, 'Only one active session allowed')
    END;
END;

-- Trigger to prevent multiple active cycles
CREATE TRIGGER prevent_multiple_active_cycles
BEFORE INSERT ON cycles
WHEN NEW.status = 0 -- trying to insert active cycle
BEGIN
    SELECT CASE
        WHEN (SELECT COUNT(*) FROM cycles WHERE status = 0) > 0
        THEN RAISE(ABORT, 'Only one active cycle allowed')
    END;
END;