package infrastructure

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

// LogLevel represents the logging level
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
	LogLevelFatal LogLevel = "fatal"
	LogLevelPanic LogLevel = "panic"
)

// LogFormat represents the log output format
type LogFormat string

const (
	LogFormatText LogFormat = "text"
	LogFormatJSON LogFormat = "json"
)

// LogConfig holds the logging configuration
type LogConfig struct {
	Level      LogLevel
	Format     LogFormat
	OutputFile string
	MaxSize    int64
	EnableFile bool
	EnableStdout bool
}

// DefaultLogConfig returns the default logging configuration
func DefaultLogConfig() *LogConfig {
	return &LogConfig{
		Level:        LogLevelInfo,
		Format:       LogFormatText,
		OutputFile:   "",
		MaxSize:      10 * 1024 * 1024, // 10MB
		EnableFile:   true,
		EnableStdout: true,
	}
}

// Logger wraps logrus logger with application-specific functionality
type Logger struct {
	logger   *logrus.Logger
	config   *LogConfig
	logFile  *os.File
	fm       *FileManager
}

// NewLogger creates a new logger instance
func NewLogger(config *LogConfig, fm *FileManager) (*Logger, error) {
	if config == nil {
		config = DefaultLogConfig()
	}

	logger := logrus.New()

	l := &Logger{
		logger: logger,
		config: config,
		fm:     fm,
	}

	if err := l.configure(); err != nil {
		return nil, fmt.Errorf("failed to configure logger: %w", err)
	}

	return l, nil
}

// configure sets up the logger based on configuration
func (l *Logger) configure() error {
	// Set log level
	level, err := logrus.ParseLevel(string(l.config.Level))
	if err != nil {
		return fmt.Errorf("invalid log level %s: %w", l.config.Level, err)
	}
	l.logger.SetLevel(level)

	// Set log format
	switch l.config.Format {
	case LogFormatJSON:
		l.logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	case LogFormatText:
		l.logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	default:
		return fmt.Errorf("unsupported log format: %s", l.config.Format)
	}

	// Configure output
	var writers []io.Writer

	// Add stdout if enabled
	if l.config.EnableStdout {
		writers = append(writers, os.Stdout)
	}

	// Add file output if enabled
	if l.config.EnableFile {
		logFilePath := l.config.OutputFile
		if logFilePath == "" && l.fm != nil {
			logFilePath = l.fm.GetLogFilePath()
		}

		if logFilePath != "" {
			if err := l.setupFileOutput(logFilePath); err != nil {
				return fmt.Errorf("failed to setup file output: %w", err)
			}
			writers = append(writers, l.logFile)
		}
	}

	if len(writers) == 0 {
		writers = append(writers, os.Stdout)
	}

	if len(writers) == 1 {
		l.logger.SetOutput(writers[0])
	} else {
		l.logger.SetOutput(io.MultiWriter(writers...))
	}

	return nil
}

// setupFileOutput configures file-based logging
func (l *Logger) setupFileOutput(logFilePath string) error {
	// Ensure log directory exists
	logDir := filepath.Dir(logFilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	// Check if log file exists and its size
	if info, err := os.Stat(logFilePath); err == nil {
		if info.Size() > l.config.MaxSize {
			if err := l.rotateLogFile(logFilePath); err != nil {
				return fmt.Errorf("failed to rotate log file: %w", err)
			}
		}
	}

	// Open log file
	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	l.logFile = file
	return nil
}

// rotateLogFile rotates the log file when it exceeds max size
func (l *Logger) rotateLogFile(logFilePath string) error {
	timestamp := time.Now().Format("20060102-150405")
	rotatedPath := fmt.Sprintf("%s.%s", logFilePath, timestamp)

	if err := os.Rename(logFilePath, rotatedPath); err != nil {
		return fmt.Errorf("failed to rotate log file: %w", err)
	}

	return nil
}

// Close closes the logger and any open file handles
func (l *Logger) Close() error {
	if l.logFile != nil {
		return l.logFile.Close()
	}
	return nil
}

// Debug logs a debug message
func (l *Logger) Debug(args ...interface{}) {
	l.logger.Debug(args...)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.logger.Debugf(format, args...)
}

// Info logs an info message
func (l *Logger) Info(args ...interface{}) {
	l.logger.Info(args...)
}

// Infof logs a formatted info message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.logger.Infof(format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(args ...interface{}) {
	l.logger.Warn(args...)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.logger.Warnf(format, args...)
}

// Error logs an error message
func (l *Logger) Error(args ...interface{}) {
	l.logger.Error(args...)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.logger.Errorf(format, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(args ...interface{}) {
	l.logger.Fatal(args...)
}

// Fatalf logs a formatted fatal message and exits
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.logger.Fatalf(format, args...)
}

// Panic logs a panic message and panics
func (l *Logger) Panic(args ...interface{}) {
	l.logger.Panic(args...)
}

// Panicf logs a formatted panic message and panics
func (l *Logger) Panicf(format string, args ...interface{}) {
	l.logger.Panicf(format, args...)
}

// WithField adds a field to the logger
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.logger.WithField(key, value)
}

// WithFields adds multiple fields to the logger
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.logger.WithFields(fields)
}

// WithError adds an error field to the logger
func (l *Logger) WithError(err error) *logrus.Entry {
	return l.logger.WithError(err)
}

// GetLevel returns the current log level
func (l *Logger) GetLevel() LogLevel {
	return LogLevel(l.logger.GetLevel().String())
}

// SetLevel sets the log level
func (l *Logger) SetLevel(level LogLevel) error {
	logrusLevel, err := logrus.ParseLevel(string(level))
	if err != nil {
		return fmt.Errorf("invalid log level %s: %w", level, err)
	}
	l.logger.SetLevel(logrusLevel)
	l.config.Level = level
	return nil
}

// LogManager manages multiple loggers for different components
type LogManager struct {
	loggers map[string]*Logger
	config  *LogConfig
	fm      *FileManager
}

// NewLogManager creates a new log manager
func NewLogManager(config *LogConfig, fm *FileManager) *LogManager {
	if config == nil {
		config = DefaultLogConfig()
	}

	return &LogManager{
		loggers: make(map[string]*Logger),
		config:  config,
		fm:      fm,
	}
}

// GetLogger returns a logger for the specified component
func (lm *LogManager) GetLogger(component string) (*Logger, error) {
	if logger, exists := lm.loggers[component]; exists {
		return logger, nil
	}

	// Create component-specific config
	componentConfig := *lm.config
	if componentConfig.OutputFile == "" && lm.fm != nil {
		// Use component-specific log file
		logDir := filepath.Dir(lm.fm.GetLogFilePath())
		componentConfig.OutputFile = filepath.Join(logDir, fmt.Sprintf("%s.log", component))
	}

	logger, err := NewLogger(&componentConfig, lm.fm)
	if err != nil {
		return nil, fmt.Errorf("failed to create logger for %s: %w", component, err)
	}

	lm.loggers[component] = logger
	return logger, nil
}

// GetDefaultLogger returns the default application logger
func (lm *LogManager) GetDefaultLogger() (*Logger, error) {
	return lm.GetLogger("app")
}

// Close closes all managed loggers
func (lm *LogManager) Close() error {
	var lastErr error
	for _, logger := range lm.loggers {
		if err := logger.Close(); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// SetGlobalLevel sets the log level for all managed loggers
func (lm *LogManager) SetGlobalLevel(level LogLevel) error {
	lm.config.Level = level
	for _, logger := range lm.loggers {
		if err := logger.SetLevel(level); err != nil {
			return err
		}
	}
	return nil
}

// ApplicationLogger provides application-wide logging functionality
type ApplicationLogger struct {
	manager *LogManager
	logger  *Logger
}

// NewApplicationLogger creates a new application logger
func NewApplicationLogger(fm *FileManager) (*ApplicationLogger, error) {
	config := DefaultLogConfig()
	manager := NewLogManager(config, fm)

	logger, err := manager.GetDefaultLogger()
	if err != nil {
		return nil, err
	}

	return &ApplicationLogger{
		manager: manager,
		logger:  logger,
	}, nil
}

// GetComponentLogger returns a logger for a specific component
func (al *ApplicationLogger) GetComponentLogger(component string) (*Logger, error) {
	return al.manager.GetLogger(component)
}

// Debug logs a debug message
func (al *ApplicationLogger) Debug(args ...interface{}) {
	al.logger.Debug(args...)
}

// Debugf logs a formatted debug message
func (al *ApplicationLogger) Debugf(format string, args ...interface{}) {
	al.logger.Debugf(format, args...)
}

// Info logs an info message
func (al *ApplicationLogger) Info(args ...interface{}) {
	al.logger.Info(args...)
}

// Infof logs a formatted info message
func (al *ApplicationLogger) Infof(format string, args ...interface{}) {
	al.logger.Infof(format, args...)
}

// Warn logs a warning message
func (al *ApplicationLogger) Warn(args ...interface{}) {
	al.logger.Warn(args...)
}

// Warnf logs a formatted warning message
func (al *ApplicationLogger) Warnf(format string, args ...interface{}) {
	al.logger.Warnf(format, args...)
}

// Error logs an error message
func (al *ApplicationLogger) Error(args ...interface{}) {
	al.logger.Error(args...)
}

// Errorf logs a formatted error message
func (al *ApplicationLogger) Errorf(format string, args ...interface{}) {
	al.logger.Errorf(format, args...)
}

// Fatal logs a fatal message and exits
func (al *ApplicationLogger) Fatal(args ...interface{}) {
	al.logger.Fatal(args...)
}

// Fatalf logs a formatted fatal message and exits
func (al *ApplicationLogger) Fatalf(format string, args ...interface{}) {
	al.logger.Fatalf(format, args...)
}

// WithField adds a field to the logger
func (al *ApplicationLogger) WithField(key string, value interface{}) *logrus.Entry {
	return al.logger.WithField(key, value)
}

// WithFields adds multiple fields to the logger
func (al *ApplicationLogger) WithFields(fields logrus.Fields) *logrus.Entry {
	return al.logger.WithFields(fields)
}

// WithError adds an error field to the logger
func (al *ApplicationLogger) WithError(err error) *logrus.Entry {
	return al.logger.WithError(err)
}

// SetLevel sets the application log level
func (al *ApplicationLogger) SetLevel(level LogLevel) error {
	return al.manager.SetGlobalLevel(level)
}

// Close closes the application logger
func (al *ApplicationLogger) Close() error {
	return al.manager.Close()
}