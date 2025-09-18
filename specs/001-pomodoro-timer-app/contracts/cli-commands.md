# CLI Command Contracts

## Command: `piki-pomodoro start work`
Start a new pomodoro session that runs continuously through work/break cycles.

**Usage**: `piki-pomodoro start work`

**Behavior**:
- Creates new pomodoro session starting with work phase
- Runs continuously, automatically transitioning between work and break phases
- Handles complete cycles: work → break → work → break → work → break → work → long break → repeat
- Displays real-time countdown for each phase
- Remains running until manually stopped or interrupted
- Saves state continuously for recovery

**Success Response Flow**:
```
🍅 Starting Pomodoro Session
Cycle: 1 of 4

=== Work Session 1 (25:00) ===
⏰ 24:59
⏰ 24:58
...
⏰ 00:01
⏰ 00:00

✅ Work session completed! Take a 5-minute break.

=== Short Break (05:00) ===
⏰ 04:59
⏰ 04:58
...
⏰ 00:01
⏰ 00:00

✅ Break completed! Starting next work session.

=== Work Session 2 (25:00) ===
[Continues through all 4 work sessions...]

=== Work Session 4 (25:00) ===
⏰ 00:00

✅ Work session completed! You've earned a long break! 🎉

=== Long Break (20:00) ===
⏰ 19:59
...
⏰ 00:00

🏆 Long break completed! Starting fresh cycle...

=== Cycle 2, Work Session 1 (25:00) ===
[Continues indefinitely...]

Press Ctrl+C to stop and save progress.
```

**Error Conditions**:
- Active session exists: "Pomodoro session already running (PID: 1234). Use 'piki-pomodoro stop' first."
- Database error: "Failed to start session: [error details]"
- Invalid state: "Cannot start new session in current state"

**Exit Codes**:
- 0: Success (clean shutdown)
- 1: User interrupted (Ctrl+C)
- 2: Error condition

---

## Command: `piki-pomodoro resume work`
Resume the last interrupted pomodoro session.

**Usage**: `piki-pomodoro resume work`

**Behavior**:
- Resumes from the last interrupted session state
- Continues from where the session was stopped
- If work session was interrupted, resumes with remaining time
- If break was interrupted, resumes with remaining break time
- Maintains cycle progression and statistics

**Success Response (Resume Work)**:
```
🔄 Resuming Pomodoro Session
Cycle: 2 of 4

=== Work Session 2 (12:34 remaining) ===
⏰ 12:33
⏰ 12:32
...
[Continues normal flow]
```

**Success Response (Resume Break)**:
```
🔄 Resuming Pomodoro Session
Cycle: 3 of 4

=== Short Break (02:15 remaining) ===
⏰ 02:14
⏰ 02:13
...
[Continues normal flow]
```

**Success Response (No Session to Resume)**:
```
No interrupted session found.
Use 'piki-pomodoro start work' to begin a new session.
```

**Error Conditions**:
- Active session exists: "Pomodoro session already running (PID: 1234). Use 'piki-pomodoro stop' first."
- Database error: "Failed to resume session: [error details]"
- Corrupted session state: "Cannot resume corrupted session. Starting fresh session."

**Exit Codes**:
- 0: Success (resumed successfully or no session to resume)
- 1: User interrupted (Ctrl+C)
- 2: Error condition

---

## Command: `piki-pomodoro status`
Display current session and cycle status (works with running session).

**Usage**: `piki-pomodoro status [--format=json|table]`

**Behavior**:
- Shows active session info if pomodoro is running
- Shows current cycle progress and phase
- Shows time remaining in current phase
- Non-blocking operation that queries running process

**Success Response (Active Session)**:
```
📍 Current Status
Session: Work (active)
Time Remaining: 18:32
Cycle: 2 of 4
Current Phase: Work Session 2
Next: Short break

Process ID: 1234
Started: 2025-09-16 14:30:00
Total Time Today: 1h 15m
```

**Success Response (Break Phase)**:
```
📍 Current Status
Session: Break (active)
Time Remaining: 03:45
Cycle: 2 of 4
Current Phase: Short Break
Next: Work Session 3

Process ID: 1234
Break Started: 2025-09-16 15:25:00
```

**Success Response (No Active Session)**:
```
📍 Current Status
Session: None
Last Session: Interrupted 2025-09-16 14:55:00
Cycle Progress: 2 of 4 (work session 2 was interrupted)

Available Actions:
- piki-pomodoro start work (new session)
- piki-pomodoro resume work (continue interrupted session)
```

**JSON Format** (`--format=json`):
```json
{
  "status": "active",
  "process_id": 1234,
  "session": {
    "id": "abc123...",
    "type": "work",
    "phase": "Work Session 2",
    "start_time": "2025-09-16T14:30:00Z",
    "time_remaining": "18:32",
    "planned_duration": "25:00"
  },
  "cycle": {
    "id": "def456...",
    "number": 2,
    "total": 4,
    "work_sessions_completed": 1,
    "next_phase": "short_break"
  },
  "total_time_today": "1h15m"
}
```

**Exit Codes**:
- 0: Success
- 2: Error condition

---

## Command: `piki-pomodoro stop`
Stop the running pomodoro session.

**Usage**: `piki-pomodoro stop [--save|--discard]`

**Behavior**:
- Gracefully stops the running pomodoro process
- Default: saves current progress and allows resumption
- `--save`: explicitly save session state for resumption
- `--discard`: remove session without saving (fresh start next time)
- Sends termination signal to running process

**Success Response (Work Phase)**:
```
🛑 Stopping Pomodoro Session...

Work session interrupted after 12:34
Session state saved for resumption.
Total progress today: 1h 45m

Use 'piki-pomodoro resume work' to continue where you left off.
Use 'piki-pomodoro start work' to begin a fresh session.
```

**Success Response (Break Phase)**:
```
🛑 Stopping Pomodoro Session...

Break interrupted after 02:15
Session state saved for resumption.

Use 'piki-pomodoro resume work' to continue your break.
```

**Success Response (--discard)**:
```
🛑 Stopping Pomodoro Session...

Session discarded. No progress saved.
Starting fresh next time.

Use 'piki-pomodoro start work' to begin a new session.
```

**Error Conditions**:
- No active session: "No pomodoro session is currently running"
- Process not responding: "Failed to stop session gracefully. Use 'kill [PID]' if needed."
- Database error: "Failed to save session state: [error details]"

**Exit Codes**:
- 0: Success
- 2: Error condition

---

## Command: `piki-pomodoro stats`
Display usage statistics and analytics.

**Usage**: `piki-pomodoro stats [period] [--format=json|table]`

**Parameters**:
- `period`: today, week, month, all (default: today)

**Behavior**:
- Calculates statistics for specified period
- Includes data from currently running session
- Shows work/break time breakdown and completion rates
- Non-blocking operation

**Success Response**:
```
📊 Statistics - Today
Work Time: 2h 15m (5 sessions, 1 in progress)
Break Time: 45m (4 sessions)
Cycles Completed: 1
Current Cycle: 2 of 4 (in progress)
Completion Rate: 90%
Current Streak: 5 sessions

Session Details:
- Average work session: 24m 30s
- Longest streak: 8 sessions (2025-09-15)
- Total sessions ever: 47

🔄 Live session: Work (18:32 remaining)
```

**JSON Format** (`--format=json`):
```json
{
  "period": "today",
  "date": "2025-09-16",
  "work_time": "2h15m",
  "break_time": "45m",
  "work_sessions_completed": 5,
  "work_sessions_in_progress": 1,
  "break_sessions_completed": 4,
  "cycles_completed": 1,
  "current_cycle_progress": "2 of 4",
  "completion_rate": 0.90,
  "current_streak": 5,
  "average_session_duration": "24m30s",
  "total_sessions_ever": 47,
  "live_session": {
    "type": "work",
    "time_remaining": "18:32"
  }
}
```

**Exit Codes**:
- 0: Success
- 2: Error condition

---

## Command: `piki-pomodoro version`
Display version information.

**Usage**: `piki-pomodoro version [--format=json]`

**Success Response**:
```
piki-pomodoro v0.1.0
Go version: go1.21.3
Build date: 2025-09-16T12:00:00Z
Platform: linux/amd64
```

**JSON Format**:
```json
{
  "version": "0.1.0",
  "go_version": "go1.21.3",
  "build_date": "2025-09-16T12:00:00Z",
  "platform": "linux/amd64"
}
```

**Exit Codes**:
- 0: Success

---

## Global Flags

### `--help, -h`
Show help information for any command.

### `--format`
Output format for data commands.
- Values: `json`, `table`
- Default: `table`

### `--quiet, -q`
Suppress non-essential output (affects running session display).

### `--verbose, -v`
Enable verbose logging output.

---

## Process Management

### Long-Running Session Process
- `start work` and `resume work` create a persistent background process
- Process ID (PID) is tracked for inter-process communication
- Session state is continuously saved to database for crash recovery
- Process responds to status queries and stop commands

### Inter-Process Communication
- Status and stats commands query the running session process
- Stop command sends graceful shutdown signal
- Process isolation ensures stability and recovery

### Process Lifecycle
```
piki-pomodoro start work
├── Creates background process (PID: 1234)
├── Runs continuous work/break cycles
├── Saves state every phase transition
├── Responds to status/stats queries
└── Exits on stop command or interruption

piki-pomodoro status
├── Queries running process (PID: 1234)
├── Returns current state
└── Exits immediately

piki-pomodoro stop
├── Sends shutdown signal to process (PID: 1234)
├── Waits for graceful cleanup
├── Confirms session state saved
└── Process terminates
```

---

## Signal Handling

### SIGINT (Ctrl+C)
**During session process**:
- Gracefully stop current phase
- Save session state for resumption
- Display interruption summary
- Exit code: 1 (interrupted)

**During status/stats commands**:
- Immediate clean exit
- Exit code: 1 (interrupted)

### SIGTERM
**During session process**:
- Graceful shutdown with complete state preservation
- Save current phase progress and cycle state
- Clean process termination
- Exit code: 0 (clean shutdown)

### SIGHUP
**During session process**:
- Reload configuration (if any future config support)
- Continue running without interruption
- Log reload event

---

## Configuration

**No configuration files supported** (per requirements).
All timer durations are hardcoded:
- Work sessions: 25 minutes
- Short breaks: 5 minutes
- Long breaks: 20 minutes
- Cycle length: 4 work sessions

### Process Persistence
- Session state stored in: `~/.local/share/piki-pomodoro/sessions.db`
- Process PID tracked in: `~/.local/share/piki-pomodoro/session.pid`
- Lock file prevents multiple concurrent sessions
- Automatic cleanup on normal termination

---

## Error Recovery

### Crash Recovery
If the pomodoro process crashes unexpectedly:
```bash
piki-pomodoro status
# Output: "Session was interrupted unexpectedly"
# Available: resume work, start work

piki-pomodoro resume work
# Continues from last saved state
```

### Database Recovery
If database corruption is detected:
```bash
piki-pomodoro start work
# Output: "Database corruption detected. Creating fresh database."
# Loses historical data but allows fresh start
```