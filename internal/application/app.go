package application

import (
	"fmt"

	"piki-pomodoro/internal/domain"
	"piki-pomodoro/internal/infrastructure"
)

// Application represents the main application container
type Application struct {
	// Infrastructure
	database      *infrastructure.Database
	fileManager   *infrastructure.FileManager
	logger        *infrastructure.ApplicationLogger

	// Repositories
	sessionRepo     SessionRepository
	cycleRepo       CycleRepository
	statisticsRepo  StatisticsRepository
	appStateRepo    AppStateRepository
	configRepo      ConfigRepository

	// Services
	sessionManager      *SessionManager
	cycleManager        *CycleManager
	statisticsCalculator *StatisticsCalculator
	processManager      *ProcessManager
	appStateManager     *domain.AppStateManager
	configManager       *ConfigManager
}

// ApplicationConfig holds configuration for the application
type ApplicationConfig struct {
	DatabasePath string
	LogLevel     infrastructure.LogLevel
	LogFormat    infrastructure.LogFormat
	EnableVerbose bool
}

// NewApplication creates a new application instance
func NewApplication(config *ApplicationConfig) (*Application, error) {
	// Initialize file manager
	fileManager, err := infrastructure.NewFileManager()
	if err != nil {
		return nil, fmt.Errorf("failed to create file manager: %w", err)
	}

	// Initialize directories
	if err := fileManager.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize directories: %w", err)
	}

	// Initialize logger

	logger, err := infrastructure.NewApplicationLogger(fileManager)
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}

	if err := logger.SetLevel(config.LogLevel); err != nil {
		return nil, fmt.Errorf("failed to set log level: %w", err)
	}

	// Initialize database
	dbPath := config.DatabasePath
	if dbPath == "" {
		dbPath = fileManager.GetDatabasePath()
	}

	database, err := infrastructure.NewDatabase(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	// Run migrations
	migrator := infrastructure.NewMigrator(database.GetDB())
	if err := migrator.Migrate(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create repositories
	sessionRepo := infrastructure.NewSessionRepository(database)
	cycleRepo := infrastructure.NewCycleRepository(database)
	appStateRepo := infrastructure.NewAppStateRepository(database)
	configRepo := infrastructure.NewConfigRepository(fileManager)

	// Create app state manager
	appStateManager := domain.NewAppStateManager()

	// Create dummy statistics for now (will be implemented later)
	statisticsRepo := &DummyStatisticsRepository{}

	// Create services
	configManager := NewConfigManager(configRepo, appStateManager)
	cycleManager := NewCycleManager(cycleRepo, appStateManager)
	sessionManager := NewSessionManager(sessionRepo, cycleManager, appStateManager)
	statisticsCalculator := NewStatisticsCalculator(statisticsRepo, sessionManager, cycleManager, appStateManager)

	// Create process manager
	processManager := NewProcessManager(
		appStateManager,
		fileManager.GetPIDFilePath(),
		fileManager.GetLockFilePath(),
	)

	app := &Application{
		// Infrastructure
		database:    database,
		fileManager: fileManager,
		logger:      logger,

		// Repositories
		sessionRepo:    sessionRepo,
		cycleRepo:      cycleRepo,
		statisticsRepo: statisticsRepo,
		appStateRepo:   appStateRepo,
		configRepo:     configRepo,

		// Services
		sessionManager:       sessionManager,
		cycleManager:         cycleManager,
		statisticsCalculator: statisticsCalculator,
		processManager:       processManager,
		appStateManager:      appStateManager,
		configManager:        configManager,
	}

	// Clean up any orphaned sessions from previous runs
	if err := sessionManager.CleanupOrphanedSessions(); err != nil {
		logger.Warn(fmt.Sprintf("Failed to cleanup orphaned sessions: %v", err))
		// Don't fail initialization for this, just log a warning
	}

	logger.Info("Application initialized successfully")

	return app, nil
}

// GetSessionManager returns the session manager
func (app *Application) GetSessionManager() *SessionManager {
	return app.sessionManager
}

// GetCycleManager returns the cycle manager
func (app *Application) GetCycleManager() *CycleManager {
	return app.cycleManager
}

// GetStatisticsCalculator returns the statistics calculator
func (app *Application) GetStatisticsCalculator() *StatisticsCalculator {
	return app.statisticsCalculator
}

// GetProcessManager returns the process manager
func (app *Application) GetProcessManager() *ProcessManager {
	return app.processManager
}

// GetAppStateManager returns the app state manager
func (app *Application) GetAppStateManager() *domain.AppStateManager {
	return app.appStateManager
}

// GetConfigManager returns the configuration manager
func (app *Application) GetConfigManager() *ConfigManager {
	return app.configManager
}

// GetLogger returns the application logger
func (app *Application) GetLogger() *infrastructure.ApplicationLogger {
	return app.logger
}

// GetDatabase returns the database instance
func (app *Application) GetDatabase() *infrastructure.Database {
	return app.database
}

// GetFileManager returns the file manager
func (app *Application) GetFileManager() *infrastructure.FileManager {
	return app.fileManager
}

// IsInitialized checks if the application is properly initialized
func (app *Application) IsInitialized() bool {
	return app.database != nil &&
		app.fileManager != nil &&
		app.logger != nil &&
		app.sessionManager != nil &&
		app.cycleManager != nil &&
		app.statisticsCalculator != nil &&
		app.processManager != nil &&
		app.appStateManager != nil
}

// HealthCheck performs a health check of all components
func (app *Application) HealthCheck() error {
	// Check database connectivity by attempting a simple query
	if err := app.database.GetDB().Ping(); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	// Check file system access
	xdgDirs := app.fileManager.GetXDGDirs()
	if xdgDirs == nil {
		return fmt.Errorf("file manager not properly initialized")
	}

	// Check if we can write to required directories
	if !infrastructure.IsDirectoryWritable(xdgDirs.DataHome) {
		return fmt.Errorf("data directory not writable: %s", xdgDirs.DataHome)
	}

	if !infrastructure.IsDirectoryWritable(xdgDirs.StateHome) {
		return fmt.Errorf("state directory not writable: %s", xdgDirs.StateHome)
	}

	app.logger.Debug("Application health check passed")
	return nil
}

// Close gracefully shuts down the application
func (app *Application) Close() error {
	app.logger.Info("Shutting down application")

	var lastErr error

	// Close database
	if app.database != nil {
		if err := app.database.Close(); err != nil {
			app.logger.WithError(err).Error("Failed to close database")
			lastErr = err
		}
	}

	// Close logger (this should be last)
	if app.logger != nil {
		if err := app.logger.Close(); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// LoadAppState loads the application state from persistence
func (app *Application) LoadAppState() error {
	app.logger.Debug("Loading application state")

	// Load current session ID
	if sessionID := app.appStateManager.GetCurrentSessionID(); sessionID != "" {
		// Verify session exists and is valid
		if session, err := app.sessionManager.GetSessionByID(sessionID); err == nil && session != nil {
			if session.IsActive() {
				app.logger.WithField("session_id", sessionID).Info("Restored active session")
			} else {
				// Clear invalid session
				app.appStateManager.SetCurrentSessionID("")
			}
		} else {
			// Clear non-existent session
			app.appStateManager.SetCurrentSessionID("")
		}
	}

	// Load current cycle ID
	if cycleID := app.appStateManager.GetCurrentCycleID(); cycleID != "" {
		// Verify cycle exists and is valid
		if cycle, err := app.cycleManager.GetCycleByID(cycleID); err == nil && cycle != nil {
			if cycle.IsActive() {
				app.logger.WithField("cycle_id", cycleID).Info("Restored active cycle")
			} else {
				// Clear invalid cycle
				app.appStateManager.SetCurrentCycleID("")
			}
		} else {
			// Clear non-existent cycle
			app.appStateManager.SetCurrentCycleID("")
		}
	}

	app.logger.Debug("Application state loaded successfully")
	return nil
}

// SaveAppState saves the current application state
func (app *Application) SaveAppState() error {
	app.logger.Debug("Saving application state")

	// Save current session
	if activeSession, err := app.sessionManager.GetActiveSession(); err == nil && activeSession != nil {
		app.appStateManager.SetCurrentSessionID(activeSession.ID)
	}

	// Save current cycle
	if activeCycle, err := app.cycleManager.GetActiveCycle(); err == nil && activeCycle != nil {
		app.appStateManager.SetCurrentCycleID(activeCycle.ID)
	}

	app.logger.Debug("Application state saved successfully")
	return nil
}

// DefaultApplicationConfig returns the default application configuration
func DefaultApplicationConfig() *ApplicationConfig {
	return &ApplicationConfig{
		DatabasePath:  "", // Will use default XDG path
		LogLevel:      infrastructure.LogLevelInfo,
		LogFormat:     infrastructure.LogFormatText,
		EnableVerbose: false,
	}
}