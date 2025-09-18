# Quickstart Guide: Piki Pomodoro

## Installation & Setup

### Install from source
```bash
git clone https://github.com/user/piki-pomodoro.git
cd piki-pomodoro
go build -o piki-pomodoro cmd/piki-pomodoro/main.go
sudo mv piki-pomodoro /usr/local/bin/
```

### Verify installation
```bash
piki-pomodoro version
# Output: piki-pomodoro v0.1.0
```

### Initial setup
No configuration required! The app creates its data directory automatically:
- **Linux**: `~/.local/share/piki-pomodoro/`
- **macOS**: `~/.local/share/piki-pomodoro/`

## Basic Usage Walkthrough

### 1. Start your first pomodoro session
```bash
piki-pomodoro start work
```

**Expected output (continuous session)**:
```
🍅 Starting Pomodoro Session
Cycle: 1 of 4

=== Work Session 1 (25:00) ===
⏰ 24:59
⏰ 24:58
⏰ 24:57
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
⏰ 24:59
⏰ 24:58
...
```

**The app continues running automatically through all phases:**
- Work Session 1 (25min) → Short Break (5min)
- Work Session 2 (25min) → Short Break (5min)
- Work Session 3 (25min) → Short Break (5min)
- Work Session 4 (25min) → **Long Break (20min)** 🎉
- Cycle 2 begins automatically...

### 2. Check status from another terminal
While your pomodoro is running, open a new terminal:

```bash
piki-pomodoro status
```

**Expected output**:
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

### 3. Stop your session (saves progress)
```bash
# Press Ctrl+C in the running session, or from another terminal:
piki-pomodoro stop
```

**Expected output**:
```
🛑 Stopping Pomodoro Session...

Work session interrupted after 12:34
Session state saved for resumption.
Total progress today: 1h 45m

Use 'piki-pomodoro resume work' to continue where you left off.
Use 'piki-pomodoro start work' to begin a fresh session.
```

### 4. Resume your interrupted session
```bash
piki-pomodoro resume work
```

**Expected output**:
```
🔄 Resuming Pomodoro Session
Cycle: 2 of 4

=== Work Session 2 (12:26 remaining) ===
⏰ 12:25
⏰ 12:24
...
[Continues from where you left off]
```

### 5. View your statistics
```bash
piki-pomodoro stats today
```

**Expected output**:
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

## Complete Cycle Walkthrough

### Experience a full 4-session cycle:

1. **Start the session**:
   ```bash
   piki-pomodoro start work
   ```

2. **Let it run through the complete cycle**:
   ```
   Cycle 1:
   Work 1 (25min) → Break (5min) →
   Work 2 (25min) → Break (5min) →
   Work 3 (25min) → Break (5min) →
   Work 4 (25min) → Long Break (20min) 🎉

   Cycle 2:
   Work 1 (25min) → Break (5min) →
   [Continues indefinitely...]
   ```

3. **Experience the long break celebration**:
   ```
   ✅ Work session completed! You've earned a long break! 🎉

   === Long Break (20:00) ===
   ⏰ 19:59
   ...
   ⏰ 00:00

   🏆 Long break completed! Starting fresh cycle...

   === Cycle 2, Work Session 1 (25:00) ===
   ```

## Advanced Usage

### Process Management

#### Check if a session is running
```bash
piki-pomodoro status
```

#### Stop without saving (discards progress)
```bash
piki-pomodoro stop --discard
```

#### Stop with explicit save (default behavior)
```bash
piki-pomodoro stop --save
```

### Statistics and Analytics

#### Different time periods
```bash
# Today's stats (includes live session)
piki-pomodoro stats today

# This week's stats
piki-pomodoro stats week

# This month's stats
piki-pomodoro stats month

# All-time stats
piki-pomodoro stats all
```

#### JSON format for scripting
```bash
piki-pomodoro stats today --format=json
```

**JSON output example**:
```json
{
  "period": "today",
  "date": "2025-09-16",
  "work_time": "2h15m",
  "break_time": "45m",
  "work_sessions_completed": 5,
  "work_sessions_in_progress": 1,
  "cycles_completed": 1,
  "current_cycle_progress": "2 of 4",
  "completion_rate": 0.90,
  "current_streak": 5,
  "live_session": {
    "type": "work",
    "time_remaining": "18:32"
  }
}
```

## Common Workflows

### Daily deep work routine
```bash
# Morning: Check yesterday's progress
piki-pomodoro stats yesterday

# Start focused work session
piki-pomodoro start work

# Let it run for hours with automatic breaks
# The app handles work/break transitions automatically

# Mid-day: Check progress from another terminal
piki-pomodoro status
piki-pomodoro stats today

# End of day: Stop and review
piki-pomodoro stop
piki-pomodoro stats today
```

### Interrupted workflow recovery
```bash
# Check what happened if app was stopped
piki-pomodoro status

# Resume exactly where you left off
piki-pomodoro resume work

# Or start fresh if you prefer
piki-pomodoro start work
```

### Multi-day project tracking
```bash
# Monday: Start project
piki-pomodoro start work

# Throughout week: Resume daily
piki-pomodoro resume work  # Continues any interruptions
piki-pomodoro start work   # Or start fresh each day

# Friday: Review week's progress
piki-pomodoro stats week
```

## Process Lifecycle

### Understanding the background process
```bash
# Start creates a persistent background process
piki-pomodoro start work
# → Creates process PID 1234, runs continuously

# Status queries the running process
piki-pomodoro status
# → Queries PID 1234, exits immediately

# Stop terminates the background process
piki-pomodoro stop
# → Sends signal to PID 1234, saves state, process exits
```

### Process files location
- **Database**: `~/.local/share/piki-pomodoro/sessions.db`
- **Process ID**: `~/.local/share/piki-pomodoro/session.pid`
- **Lock file**: `~/.local/share/piki-pomodoro/session.lock`

## Troubleshooting

### Session won't start
```bash
# Check if session already running
piki-pomodoro status

# If stuck, force stop existing session
kill $(cat ~/.local/share/piki-pomodoro/session.pid)

# Clean start
piki-pomodoro start work
```

### Database issues
```bash
# Check database exists
ls ~/.local/share/piki-pomodoro/sessions.db

# If corrupted, reset (WARNING: loses data)
rm -rf ~/.local/share/piki-pomodoro/
piki-pomodoro start work  # Recreates database
```

### Process management issues
```bash
# Check running processes
ps aux | grep piki-pomodoro

# Kill stuck process
pkill piki-pomodoro

# Clean up lock files
rm ~/.local/share/piki-pomodoro/session.pid
rm ~/.local/share/piki-pomodoro/session.lock
```

### Recovery from crashes
```bash
# If app crashed unexpectedly
piki-pomodoro status
# Output: "Session was interrupted unexpectedly"

# Resume from last saved state
piki-pomodoro resume work

# Or start fresh
piki-pomodoro start work
```

## Integration Examples

### Shell aliases
```bash
# Add to ~/.bashrc or ~/.zshrc
alias pomo='piki-pomodoro'
alias pomo-start='piki-pomodoro start work'
alias pomo-resume='piki-pomodoro resume work'
alias pomo-stop='piki-pomodoro stop'
alias pomo-status='piki-pomodoro status'
alias pomo-stats='piki-pomodoro stats today'
```

### Daily productivity script
```bash
#!/bin/bash
# daily-pomo.sh

echo "🍅 Daily Pomodoro Session Starting"
echo "Press Ctrl+C anytime to stop and save progress"
echo ""

# Show yesterday's stats for motivation
echo "Yesterday's progress:"
piki-pomodoro stats yesterday

echo ""
echo "Starting today's session..."

# Start continuous pomodoro session
piki-pomodoro start work
```

### Status bar integration
```bash
#!/bin/bash
# status-bar.sh - for tmux/screen status bars

STATUS=$(piki-pomodoro status --format=json 2>/dev/null)
if [[ $? -eq 0 ]]; then
    TYPE=$(echo $STATUS | jq -r '.session.type // "none"')
    TIME=$(echo $STATUS | jq -r '.session.time_remaining // ""')

    if [[ "$TYPE" != "none" ]]; then
        echo "🍅 $TYPE: $TIME"
    else
        echo "🍅 ready"
    fi
else
    echo "🍅 offline"
fi
```

### System notifications (Linux)
```bash
# Add to your window manager startup
# Monitors pomodoro completion and shows notifications

#!/bin/bash
# pomo-notify.sh

while true; do
    # Check if session just completed
    STATUS=$(piki-pomodoro status --format=json 2>/dev/null)
    if [[ $? -eq 0 ]]; then
        PHASE=$(echo $STATUS | jq -r '.session.phase // ""')
        case $PHASE in
            *"Break"*)
                notify-send "Pomodoro" "Work session completed! Enjoy your break." --icon=clock
                ;;
            *"Work"*)
                notify-send "Pomodoro" "Break over! Time to focus." --icon=work
                ;;
        esac
    fi
    sleep 60
done
```

## Performance Expectations

- **Startup time**: <1 second
- **Memory usage**: <15MB for long-running session
- **Command response**: <100ms for status/stats
- **Timer accuracy**: ±1 second over 25 minutes
- **Recovery time**: <2 seconds after crash

## Best Practices

### Productivity tips
1. **Let it run**: Don't stop/start frequently - the automatic transitions are designed to maintain flow
2. **Use breaks**: Trust the Pomodoro timing - breaks are essential for sustained focus
3. **Resume vs restart**: Use `resume` to maintain momentum, `start` for fresh energy
4. **Regular review**: Check `stats week` to understand your productivity patterns

### Technical tips
1. **One session**: Only run one pomodoro session at a time
2. **Clean stops**: Use `piki-pomodoro stop` instead of killing the process
3. **Check status**: Use `status` command to monitor progress without interrupting
4. **Backup data**: Occasionally backup `~/.local/share/piki-pomodoro/sessions.db`

## Next Steps

1. **Build the habit**: Start with `piki-pomodoro start work` each work day
2. **Find your rhythm**: Let the app run for full cycles to experience natural break timing
3. **Track progress**: Use weekly stats to see productivity trends
4. **Customize workflow**: Integrate with your development environment and tools

The key to Pomodoro success is consistency and trusting the process. Let the app manage the timing while you focus on the work! 🍅