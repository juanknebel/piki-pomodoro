# Data Model: Pomodoro Time Tracking Application

## Domain Entities

### Session
Represents an individual timer session (work or break).

**Fields**:
- `ID` (string): Unique session identifier (UUID)
- `Type` (enum): SESSION_WORK, SESSION_SHORT_BREAK, SESSION_LONG_BREAK
- `StartTime` (time.Time): When the session began
- `EndTime` (*time.Time): When the session ended (nil if active)
- `PlannedDuration` (time.Duration): Expected session length
- `ActualDuration` (*time.Duration): Actual time spent (nil if active)
- `RemainingDuration` (*time.Duration): Time left when interrupted (for resumption)
- `Status` (enum): ACTIVE, COMPLETED, INTERRUPTED
- `CycleID` (string): Reference to parent cycle
- `Phase` (string): Descriptive phase name (e.g., "Work Session 2", "Short Break")

**Validation Rules**:
- ID must be valid UUID format
- Type must be one of the defined enum values
- StartTime cannot be in the future
- EndTime must be after StartTime (when set)
- PlannedDuration must match type constraints:
  - WORK: exactly 25 minutes
  - SHORT_BREAK: exactly 5 minutes
  - LONG_BREAK: exactly 20 minutes
- RemainingDuration must be ≤ PlannedDuration (when set)
- Status must be valid enum value
- CycleID must reference existing cycle
- Phase must be descriptive and match session type and cycle position

**State Transitions**:
```
CREATED → ACTIVE (on start)
ACTIVE → COMPLETED (on natural completion)
ACTIVE → INTERRUPTED (on user stop/app close)
```

### Cycle
Represents a group of work sessions leading to a break.

**Fields**:
- `ID` (string): Unique cycle identifier (UUID)
- `Number` (int): Sequential cycle number (1-4, resets after long break)
- `StartTime` (time.Time): When the cycle began
- `EndTime` (*time.Time): When the cycle completed (nil if active)
- `Status` (enum): ACTIVE, COMPLETED, INTERRUPTED
- `WorkSessionsCompleted` (int): Number of completed work sessions (0-4)
- `NextBreakType` (enum): SHORT_BREAK, LONG_BREAK

**Validation Rules**:
- ID must be valid UUID format
- Number must be between 1 and 4
- StartTime cannot be in the future
- EndTime must be after StartTime (when set)
- WorkSessionsCompleted must be between 0 and 4
- NextBreakType determined by Number:
  - Numbers 1-3: SHORT_BREAK
  - Number 4: LONG_BREAK

**State Transitions**:
```
CREATED → ACTIVE (on first work session start)
ACTIVE → COMPLETED (on break completion)
ACTIVE → INTERRUPTED (on user stop/app close)
```

**Business Rules**:
- Cycle completes when break session finishes
- After 4th cycle completion, next cycle starts at Number 1
- Only one cycle can be ACTIVE at a time

### Statistics
Aggregated data for reporting and analytics.

**Fields**:
- `ID` (string): Unique statistics identifier (UUID)
- `Period` (enum): DAILY, WEEKLY, MONTHLY, ALL_TIME
- `Date` (time.Time): Start date of the period
- `TotalWorkTime` (time.Duration): Sum of completed work sessions
- `TotalBreakTime` (time.Duration): Sum of completed break sessions
- `WorkSessionsCompleted` (int): Count of completed work sessions
- `BreakSessionsCompleted` (int): Count of completed break sessions
- `CyclesCompleted` (int): Count of completed full cycles
- `AverageSessionDuration` (time.Duration): Mean work session length
- `LongestStreak` (int): Maximum consecutive completed sessions
- `LastUpdated` (time.Time): When statistics were calculated

**Validation Rules**:
- ID must be valid UUID format
- Period must be valid enum value
- Date cannot be in the future
- All duration fields must be non-negative
- All count fields must be non-negative
- AverageSessionDuration calculated from actual session data
- LastUpdated must be set on every update

**Calculation Rules**:
- Statistics recalculated on session completion
- Daily stats: midnight to midnight in user timezone
- Weekly stats: Monday to Sunday
- Monthly stats: 1st to last day of month
- All-time stats: cumulative since first session

### AppState
Current application state and active session tracking.

**Fields**:
- `CurrentSessionID` (*string): ID of active session (nil if none)
- `CurrentCycleID` (*string): ID of active cycle (nil if none)
- `ProcessID` (*int): PID of running session process (nil if none)
- `ProcessStartTime` (*time.Time): When the current process started
- `LastActivityTime` (time.Time): When app was last used
- `TotalSessionsEver` (int): Lifetime session counter
- `TotalCyclesEver` (int): Lifetime cycle counter
- `LastInterruptedSessionID` (*string): ID of last interrupted session for resumption

**Validation Rules**:
- Session and Cycle IDs must reference valid entities (when set)
- ProcessID must be valid system PID (when set)
- ProcessStartTime must be set when ProcessID is set
- LastActivityTime updated on every operation
- Counters only increment, never decrease
- LastInterruptedSessionID must reference valid interrupted session (when set)

## Database Schema

### sessions table
```sql
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    type INTEGER NOT NULL,
    start_time INTEGER NOT NULL,
    end_time INTEGER,
    planned_duration INTEGER NOT NULL,
    actual_duration INTEGER,
    remaining_duration INTEGER, -- For session resumption
    status INTEGER NOT NULL,
    cycle_id TEXT NOT NULL,
    phase TEXT NOT NULL, -- Descriptive phase name
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    FOREIGN KEY (cycle_id) REFERENCES cycles(id)
);

CREATE INDEX idx_sessions_type ON sessions(type);
CREATE INDEX idx_sessions_start_time ON sessions(start_time);
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_sessions_cycle_id ON sessions(cycle_id);
CREATE INDEX idx_sessions_phase ON sessions(phase);
```

### cycles table
```sql
CREATE TABLE cycles (
    id TEXT PRIMARY KEY,
    number INTEGER NOT NULL,
    start_time INTEGER NOT NULL,
    end_time INTEGER,
    status INTEGER NOT NULL,
    work_sessions_completed INTEGER NOT NULL DEFAULT 0,
    next_break_type INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE INDEX idx_cycles_number ON cycles(number);
CREATE INDEX idx_cycles_start_time ON cycles(start_time);
CREATE INDEX idx_cycles_status ON cycles(status);
```

### statistics table
```sql
CREATE TABLE statistics (
    id TEXT PRIMARY KEY,
    period INTEGER NOT NULL,
    date INTEGER NOT NULL,
    total_work_time INTEGER NOT NULL DEFAULT 0,
    total_break_time INTEGER NOT NULL DEFAULT 0,
    work_sessions_completed INTEGER NOT NULL DEFAULT 0,
    break_sessions_completed INTEGER NOT NULL DEFAULT 0,
    cycles_completed INTEGER NOT NULL DEFAULT 0,
    average_session_duration INTEGER NOT NULL DEFAULT 0,
    longest_streak INTEGER NOT NULL DEFAULT 0,
    last_updated INTEGER NOT NULL,
    UNIQUE(period, date)
);

CREATE INDEX idx_statistics_period ON statistics(period);
CREATE INDEX idx_statistics_date ON statistics(date);
```

### app_state table
```sql
CREATE TABLE app_state (
    id TEXT PRIMARY KEY DEFAULT 'singleton',
    current_session_id TEXT,
    current_cycle_id TEXT,
    process_id INTEGER, -- PID of running session process
    process_start_time INTEGER, -- When current process started
    last_activity_time INTEGER NOT NULL,
    total_sessions_ever INTEGER NOT NULL DEFAULT 0,
    total_cycles_ever INTEGER NOT NULL DEFAULT 0,
    last_interrupted_session_id TEXT, -- For resumption
    updated_at INTEGER NOT NULL,
    CHECK (id = 'singleton'), -- Enforce singleton pattern
    CHECK (process_id IS NULL OR process_id > 0),
    CHECK (process_start_time IS NULL OR process_id IS NOT NULL),
    FOREIGN KEY (current_session_id) REFERENCES sessions(id) ON DELETE SET NULL,
    FOREIGN KEY (current_cycle_id) REFERENCES cycles(id) ON DELETE SET NULL,
    FOREIGN KEY (last_interrupted_session_id) REFERENCES sessions(id) ON DELETE SET NULL
);
```

## Enum Definitions

### SessionType
```go
type SessionType int

const (
    SessionWork SessionType = iota
    SessionShortBreak
    SessionLongBreak
)
```

### SessionStatus
```go
type SessionStatus int

const (
    StatusActive SessionStatus = iota
    StatusCompleted
    StatusInterrupted
)
```

### CycleStatus
```go
type CycleStatus int

const (
    CycleActive CycleStatus = iota
    CycleCompleted
    CycleInterrupted
)
```

### StatisticsPeriod
```go
type StatisticsPeriod int

const (
    PeriodDaily StatisticsPeriod = iota
    PeriodWeekly
    PeriodMonthly
    PeriodAllTime
)
```

## Domain Rules Summary

1. **Timer Constraints**: Work=25min, Short Break=5min, Long Break=20min (non-configurable)
2. **Cycle Logic**: 4 work sessions → long break, then cycle resets
3. **Single Active Session**: Only one session can be active at any time
4. **State Persistence**: All state survives application restarts
5. **Statistics Accuracy**: Real-time calculation from session data
6. **Data Integrity**: Foreign key constraints and validation rules enforced
7. **Audit Trail**: All entities track creation and update timestamps