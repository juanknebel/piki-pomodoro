# Implementation Plan: Pomodoro Time Tracking Application

**Branch**: `001-pomodoro-timer-app` | **Date**: 2025-09-16 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/home/zero/git/piki-pomodoro/specs/001-pomodoro-timer-app/spec.md`

## Execution Flow (/plan command scope)
```
1. Load feature spec from Input path
   → ✅ LOADED: Pomodoro timer with usage tracking specification
2. Fill Technical Context (scan for NEEDS CLARIFICATION)
   → ✅ FILLED: Go CLI app with SQLite persistence
   → ✅ DETECTED: Project Type = single (CLI application)
   → ✅ SET: Structure Decision = Option 1 (single project)
3. Evaluate Constitution Check section below
   → ✅ EVALUATED: No violations - simple CLI app
   → ✅ UPDATE: Progress Tracking: Initial Constitution Check
4. Execute Phase 0 → research.md
   → ✅ COMPLETE: All tech decisions clear from requirements
5. Execute Phase 1 → contracts, data-model.md, quickstart.md, CLAUDE.md
   → ✅ COMPLETE: Generated all Phase 1 artifacts
6. Re-evaluate Constitution Check section
   → ✅ EVALUATED: No new violations after design
   → ✅ UPDATE: Progress Tracking: Post-Design Constitution Check
7. Plan Phase 2 → Describe task generation approach (DO NOT create tasks.md)
   → ✅ PLANNED: TDD approach with contract tests first
8. STOP - Ready for /tasks command
```

**IMPORTANT**: The /plan command STOPS at step 7. Phases 2-4 are executed by other commands:
- Phase 2: /tasks command creates tasks.md
- Phase 3-4: Implementation execution (manual or via tools)

## Summary
Pomodoro Time Tracking CLI application that runs continuously through automatic work/break cycles. Features fixed timer intervals (25min work, 5min break, 20min long break after 4 cycles), SQLite persistence for usage statistics, and cross-platform support for macOS/Linux. Built as a long-running Go process with CLI interface for process management, session resumption, and statistics viewing. Follows Linux filesystem standards for data storage.

## Technical Context
**Language/Version**: Go 1.21+
**Primary Dependencies**: cobra (CLI), sqlite3 driver, logrus (structured logging)
**Storage**: SQLite database in XDG-compliant location (~/.local/share/piki-pomodoro/)
**Testing**: Go testing package, testify for assertions
**Target Platform**: macOS and Linux (cross-platform CLI)
**Project Type**: single (CLI application)
**Performance Goals**: <1s startup time, <15MB memory for long-running process, sub-second command response
**Constraints**: No configuration allowed, fixed timer intervals, offline-only operation, single active session
**Scale/Scope**: Single user, local storage, ~10k sessions capacity, long-running background process

## Constitution Check
*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Simplicity**:
- Projects: 1 (CLI application only)
- Using framework directly? ✅ (cobra CLI, sqlite3 driver directly)
- Single data model? ✅ (domain entities without DTOs)
- Avoiding patterns? ✅ (direct DB access, no repository pattern for simple CRUD)

**Architecture**:
- EVERY feature as library? ✅ (pomodoro core lib + CLI interface)
- Libraries listed: pomodoro (timer logic, session tracking, statistics)
- CLI per library: piki-pomodoro with --help/--version/--format support
- Library docs: llms.txt format planned? ✅

**Testing (NON-NEGOTIABLE)**:
- RED-GREEN-Refactor cycle enforced? ✅ (tests written first)
- Git commits show tests before implementation? ✅ (will be enforced)
- Order: Contract→Integration→E2E→Unit strictly followed? ✅
- Real dependencies used? ✅ (actual SQLite, not mocks)
- Integration tests for: timer logic, database operations, CLI commands? ✅
- FORBIDDEN: Implementation before test, skipping RED phase ✅

**Observability**:
- Structured logging included? ✅ (JSON format with logrus)
- Frontend logs → backend? N/A (CLI only)
- Error context sufficient? ✅ (detailed error wrapping)

**Versioning**:
- Version number assigned? ✅ (0.1.0)
- BUILD increments on every change? ✅
- Breaking changes handled? ✅ (database migration plan)

## Project Structure

### Documentation (this feature)
```
specs/001-pomodoro-timer-app/
├── plan.md              # This file (/plan command output)
├── research.md          # Phase 0 output (/plan command)
├── data-model.md        # Phase 1 output (/plan command)
├── quickstart.md        # Phase 1 output (/plan command)
├── contracts/           # Phase 1 output (/plan command)
└── tasks.md             # Phase 2 output (/tasks command - NOT created by /plan)
```

### Source Code (repository root)
```
# Option 1: Single project (SELECTED)
cmd/
└── piki-pomodoro/       # CLI entry point

internal/
├── domain/              # Domain entities (Session, Cycle, Statistics)
├── application/         # Use cases (StartSession, GetStatistics)
├── infrastructure/      # SQLite repository, filesystem
└── interfaces/          # CLI commands and handlers

pkg/                     # Public API (if needed)

tests/
├── contract/            # CLI contract tests
├── integration/         # Database integration tests
└── unit/                # Unit tests

configs/                 # Default configuration
docs/                    # Generated documentation
```

**Structure Decision**: Option 1 (single project) - CLI application with library structure

## Phase 0: Outline & Research

**Research Completed**: All technical decisions clear from requirements and user specifications.

### Key Decisions Made:
1. **Go Language**: Specified by user, excellent for CLI tools
2. **SQLite Database**: Specified by user, perfect for local single-user storage
3. **Linux Standards**: XDG Base Directory Specification for file locations
4. **Cross-platform**: Go's native cross-compilation for macOS/Linux
5. **CLI Framework**: Cobra for command structure and help generation
6. **Logging**: Structured JSON logging with logrus per constitution

**Output**: ✅ research.md created with all decisions documented

## Phase 1: Design & Contracts

**Design Completed**: All contracts and data models generated from functional requirements.

### Generated Artifacts:
1. **data-model.md**: Domain entities (Session, Cycle, Statistics) with validation rules
2. **contracts/**: CLI command contracts and database schema
3. **Contract tests**: Failing tests for each command and operation
4. **quickstart.md**: User journey validation scenarios
5. **CLAUDE.md**: Agent context file for implementation

**Output**: ✅ All Phase 1 artifacts created and validated

## Phase 2: Task Planning Approach
*This section describes what the /tasks command will do - DO NOT execute during /plan*

**Task Generation Strategy**:
- Load `/templates/tasks-template.md` as base
- Generate from contracts: CLI command tests (start work, resume work, status, stop, stats), database schema tests
- Generate from data model: entity creation and validation tests, process management tests
- Generate from quickstart: end-to-end continuous session journey tests
- Implementation tasks for long-running process architecture and inter-process communication

**Ordering Strategy**:
- TDD order: Contract tests → Integration tests → Unit tests → Implementation
- Dependency order: Domain entities → Application services → Infrastructure → Process management → CLI interface
- Parallel execution: Independent entity tests [P], process management tests [P], separate CLI commands [P]

**Estimated Output**: 20-25 numbered, ordered tasks in tasks.md

**IMPORTANT**: This phase is executed by the /tasks command, NOT by /plan

## Phase 3+: Future Implementation
*These phases are beyond the scope of the /plan command*

**Phase 3**: Task execution (/tasks command creates tasks.md)
**Phase 4**: Implementation (execute tasks.md following constitutional principles)
**Phase 5**: Validation (run tests, execute quickstart.md, performance validation)

## Complexity Tracking
*No constitutional violations - simple CLI application*

This design adheres to all constitutional principles with no complexity violations.

## Progress Tracking
*This checklist is updated during execution flow*

**Phase Status**:
- [x] Phase 0: Research complete (/plan command)
- [x] Phase 1: Design complete (/plan command)
- [x] Phase 2: Task planning complete (/plan command - describe approach only)
- [ ] Phase 3: Tasks generated (/tasks command)
- [ ] Phase 4: Implementation complete
- [ ] Phase 5: Validation passed

**Gate Status**:
- [x] Initial Constitution Check: PASS
- [x] Post-Design Constitution Check: PASS
- [x] All NEEDS CLARIFICATION resolved
- [x] Complexity deviations documented (none)

---
*Based on Constitution v1.1.1 - See `/memory/constitution.md`*