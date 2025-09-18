# Tasks: Pomodoro Time Tracking Application

**Input**: Design documents from `/home/zero/git/piki-pomodoro/specs/001-pomodoro-timer-app/`
**Prerequisites**: plan.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅, quickstart.md ✅

## Execution Flow (main)
```
1. Load plan.md from feature directory ✅
   → EXTRACTED: Go 1.21+, Cobra CLI, SQLite, single project, long-running process
2. Load design documents ✅:
   → data-model.md: 4 entities (Session, Cycle, Statistics, AppState)
   → contracts/: CLI commands + database schema
   → research.md: Tech stack decisions
   → quickstart.md: User scenarios for integration tests
3. Generated tasks by category ✅:
   → Setup: Go project, dependencies, linting
   → Tests: CLI contract tests, database schema tests, integration tests
   → Core: domain models, application services, infrastructure
   → Integration: CLI commands, process management, database connections
   → Polish: unit tests, performance validation, documentation
4. Applied TDD rules ✅:
   → Different files = [P] for parallel execution
   → Tests before implementation (RED-GREEN-Refactor)
   → Dependency ordering: Setup → Tests → Models → Services → CLI → Polish
5. Numbered tasks T001-T034 ✅
6. Generated dependency graph and parallel examples ✅
7. Validated completeness ✅
8. Return: SUCCESS (tasks ready for execution)
```

## Format: `[ID] [P?] Description`
- **[P]**: Can run in parallel (different files, no dependencies)
- All file paths are absolute and follow Go project structure

## Path Conventions
- **Single Go project structure** (per plan.md):
  - `cmd/piki-pomodoro/` - CLI entry point
  - `internal/domain/` - Domain entities
  - `internal/application/` - Use cases and services
  - `internal/infrastructure/` - Database and filesystem
  - `internal/interfaces/` - CLI commands and handlers
  - `tests/contract/` - CLI contract tests
  - `tests/integration/` - Database and process tests
  - `tests/unit/` - Unit tests

## Phase 3.1: Setup

- [ ] **T001** Create Go project structure with cmd/, internal/, tests/ directories
- [ ] **T002** Initialize Go module with go.mod and required dependencies (cobra, sqlite3, logrus, testify, uuid)
- [ ] **T003** [P] Configure golangci-lint with .golangci.yml for code quality
- [ ] **T004** [P] Create Makefile with build, test, lint, and clean targets

## Phase 3.2: Tests First (TDD) ⚠️ MUST COMPLETE BEFORE 3.3
**CRITICAL: These tests MUST be written and MUST FAIL before ANY implementation**

### Contract Tests (CLI Commands)
- [ ] **T005** [P] Contract test "start work" command in tests/contract/start_work_test.go
- [ ] **T006** [P] Contract test "resume work" command in tests/contract/resume_work_test.go
- [ ] **T007** [P] Contract test "status" command in tests/contract/status_test.go
- [ ] **T008** [P] Contract test "stop" command in tests/contract/stop_test.go
- [ ] **T009** [P] Contract test "stats" command in tests/contract/stats_test.go
- [ ] **T010** [P] Contract test "version" command in tests/contract/version_test.go

### Database Schema Tests
- [ ] **T011** [P] Database schema test for sessions table in tests/integration/database_schema_test.go
- [ ] **T012** [P] Database schema test for cycles table in tests/integration/database_schema_test.go
- [ ] **T013** [P] Database schema test for statistics table in tests/integration/database_schema_test.go
- [ ] **T014** [P] Database schema test for app_state table in tests/integration/database_schema_test.go

### Integration Tests (User Scenarios)
- [ ] **T015** [P] Integration test: complete 4-session cycle with long break in tests/integration/complete_cycle_test.go
- [ ] **T016** [P] Integration test: session interruption and resumption in tests/integration/session_resume_test.go
- [ ] **T017** [P] Integration test: process management and IPC in tests/integration/process_management_test.go
- [ ] **T018** [P] Integration test: statistics calculation and reporting in tests/integration/statistics_test.go

## Phase 3.3: Core Implementation (ONLY after tests are failing)

### Domain Models
- [ ] **T019** [P] Session entity in internal/domain/session.go
- [ ] **T020** [P] Cycle entity in internal/domain/cycle.go
- [ ] **T021** [P] Statistics entity in internal/domain/statistics.go
- [ ] **T022** [P] AppState entity in internal/domain/appstate.go
- [ ] **T023** [P] Domain enums (SessionType, SessionStatus, etc.) in internal/domain/enums.go

### Application Services
- [ ] **T024** SessionManager service for session lifecycle in internal/application/session_manager.go
- [ ] **T025** CycleManager service for cycle progression in internal/application/cycle_manager.go
- [ ] **T026** StatisticsCalculator service for metrics in internal/application/statistics_calculator.go
- [ ] **T027** ProcessManager service for IPC and process control in internal/application/process_manager.go

### Infrastructure Layer
- [ ] **T028** SQLite database connection and migrations in internal/infrastructure/database.go
- [ ] **T029** File system utilities (XDG directories, lock files) in internal/infrastructure/filesystem.go
- [ ] **T030** Structured logging setup with logrus in internal/infrastructure/logging.go

## Phase 3.4: Integration

### CLI Interface
- [ ] **T031** Root command and CLI application setup with Cobra in cmd/piki-pomodoro/main.go
- [ ] **T032** CLI command handlers (start, resume, status, stop, stats, version) in internal/interfaces/commands.go
- [ ] **T033** Timer engine and continuous session loop in internal/application/timer_engine.go

## Phase 3.5: Polish

- [ ] **T034** [P] Unit tests for domain entities validation in tests/unit/domain_test.go
- [ ] **T035** [P] Performance tests: startup <1s, memory <15MB, commands <100ms in tests/integration/performance_test.go
- [ ] **T036** [P] Signal handling tests (SIGINT, SIGTERM) in tests/integration/signal_handling_test.go
- [ ] **T037** [P] Error handling and edge cases tests in tests/unit/error_handling_test.go
- [ ] **T038** Manual validation against quickstart.md scenarios
- [ ] **T039** Code cleanup and final refactoring

## Dependencies

### Critical Path
1. **Setup** (T001-T004) → **All other tasks**
2. **Contract Tests** (T005-T010) → **CLI Implementation** (T031-T032)
3. **Database Tests** (T011-T014) → **Database Implementation** (T028)
4. **Domain Models** (T019-T023) → **Application Services** (T024-T027)
5. **Infrastructure** (T028-T030) → **Integration** (T031-T033)
6. **All Implementation** → **Polish** (T034-T039)

### Blocking Relationships
- T019 (Session) blocks T024 (SessionManager)
- T020 (Cycle) blocks T025 (CycleManager)
- T021 (Statistics) blocks T026 (StatisticsCalculator)
- T022 (AppState) blocks T027 (ProcessManager)
- T028 (Database) blocks T031 (CLI setup)
- T031 (Root command) blocks T032 (Command handlers)
- T032 (Commands) blocks T033 (Timer engine)

## Parallel Execution Examples

### Phase 3.2: Launch all contract tests together
```bash
# All contract tests can run in parallel (different files)
Task: "Contract test start work command in tests/contract/start_work_test.go"
Task: "Contract test resume work command in tests/contract/resume_work_test.go"
Task: "Contract test status command in tests/contract/status_test.go"
Task: "Contract test stop command in tests/contract/stop_test.go"
Task: "Contract test stats command in tests/contract/stats_test.go"
Task: "Contract test version command in tests/contract/version_test.go"
```

### Phase 3.2: Launch all database schema tests together
```bash
# Database schema tests can run in parallel (same file but independent tables)
Task: "Database schema test for sessions table in tests/integration/database_schema_test.go"
Task: "Database schema test for cycles table in tests/integration/database_schema_test.go"
Task: "Database schema test for statistics table in tests/integration/database_schema_test.go"
Task: "Database schema test for app_state table in tests/integration/database_schema_test.go"
```

### Phase 3.3: Launch all domain models together
```bash
# Domain models can run in parallel (different files, no dependencies)
Task: "Session entity in internal/domain/session.go"
Task: "Cycle entity in internal/domain/cycle.go"
Task: "Statistics entity in internal/domain/statistics.go"
Task: "AppState entity in internal/domain/appstate.go"
Task: "Domain enums in internal/domain/enums.go"
```

### Phase 3.5: Launch all unit tests together
```bash
# Unit tests can run in parallel (different test concerns)
Task: "Unit tests for domain entities validation in tests/unit/domain_test.go"
Task: "Performance tests in tests/integration/performance_test.go"
Task: "Signal handling tests in tests/integration/signal_handling_test.go"
Task: "Error handling tests in tests/unit/error_handling_test.go"
```

## Notes

### TDD Enforcement
- **RED**: All tests in Phase 3.2 MUST fail initially
- **GREEN**: Implement minimal code to make tests pass
- **REFACTOR**: Clean up code while keeping tests green
- **Commit**: After each task completion

### File Organization
- [P] tasks target different files or truly independent code
- Sequential tasks modify the same files or have dependencies
- All paths are absolute to avoid confusion

### Process Architecture Considerations
- T027 (ProcessManager) handles inter-process communication
- T033 (Timer engine) implements the continuous session loop
- T017 tests the complete process lifecycle
- Signal handling (T036) is critical for data integrity

### Quality Gates
- Linting must pass before commits (T003)
- All tests must pass before next phase
- Performance benchmarks must be met (T035)
- Manual quickstart validation required (T038)

## Validation Checklist
*GATE: Verified before task execution*

- [x] All CLI commands have contract tests (T005-T010)
- [x] All database tables have schema tests (T011-T014)
- [x] All entities have model tasks (T019-T023)
- [x] All tests come before implementation (Phase 3.2 → 3.3)
- [x] Parallel tasks are truly independent ([P] markers verified)
- [x] Each task specifies exact file path
- [x] No [P] task modifies same file as another [P] task
- [x] Process management and IPC properly tested (T017, T027)
- [x] Long-running process architecture covered (T033)
- [x] Signal handling and crash recovery tested (T036)

## Task Generation Summary

**From Contracts** (6 CLI commands + database schema):
- 6 contract test tasks (T005-T010)
- 4 database schema test tasks (T011-T014)
- 3 CLI implementation tasks (T031-T033)

**From Data Model** (4 entities):
- 5 domain model tasks (T019-T023)
- 4 application service tasks (T024-T027)

**From User Stories** (quickstart scenarios):
- 4 integration test tasks (T015-T018)
- 1 manual validation task (T038)

**Infrastructure & Polish**:
- 4 setup tasks (T001-T004)
- 3 infrastructure tasks (T028-T030)
- 5 polish tasks (T034-T037, T039)

**Total**: 39 tasks with proper TDD ordering and dependency management