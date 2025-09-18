package domain

import (
	"fmt"
	"time"
)

// Config represents the application configuration
type Config struct {
	// Session Configuration
	WorkDuration       time.Duration `yaml:"work_duration" json:"work_duration"`
	ShortBreakDuration time.Duration `yaml:"short_break_duration" json:"short_break_duration"`
	LongBreakDuration  time.Duration `yaml:"long_break_duration" json:"long_break_duration"`
	CycleLength        int           `yaml:"cycle_length" json:"cycle_length"`

	// Display Configuration
	ShowProgressBar    bool `yaml:"show_progress_bar" json:"show_progress_bar"`
	ShowTimeRemaining  bool `yaml:"show_time_remaining" json:"show_time_remaining"`
	EnableNotifications bool `yaml:"enable_notifications" json:"enable_notifications"`
	EnableSound        bool `yaml:"enable_sound" json:"enable_sound"`

	// Application Configuration
	AutoStart         bool   `yaml:"auto_start" json:"auto_start"`
	DatabasePath      string `yaml:"database_path" json:"database_path"`
	LogLevel          string `yaml:"log_level" json:"log_level"`
	LogFormat         string `yaml:"log_format" json:"log_format"`
	EnableVerboseMode bool   `yaml:"enable_verbose_mode" json:"enable_verbose_mode"`

	// Theme Configuration
	Theme       string `yaml:"theme" json:"theme"`
	ColorScheme string `yaml:"color_scheme" json:"color_scheme"`
}

// NewDefaultConfig creates a new configuration with default values
func NewDefaultConfig() *Config {
	return &Config{
		// Default Pomodoro timings
		WorkDuration:       25 * time.Minute,
		ShortBreakDuration: 5 * time.Minute,
		LongBreakDuration:  15 * time.Minute,
		CycleLength:        4,

		// Default display settings
		ShowProgressBar:    true,
		ShowTimeRemaining:  true,
		EnableNotifications: true,
		EnableSound:        false,

		// Default application settings
		AutoStart:         false,
		DatabasePath:      "", // Will use XDG default
		LogLevel:          "info",
		LogFormat:         "text",
		EnableVerboseMode: false,

		// Default theme
		Theme:       "classic",
		ColorScheme: "default",
	}
}

// Validate validates the configuration values
func (c *Config) Validate() error {
	if c.WorkDuration <= 0 {
		return fmt.Errorf("work duration must be positive")
	}
	if c.ShortBreakDuration <= 0 {
		return fmt.Errorf("short break duration must be positive")
	}
	if c.LongBreakDuration <= 0 {
		return fmt.Errorf("long break duration must be positive")
	}
	if c.CycleLength <= 0 {
		return fmt.Errorf("cycle length must be positive")
	}
	if c.LogLevel == "" {
		return fmt.Errorf("log level cannot be empty")
	}
	if c.LogFormat == "" {
		return fmt.Errorf("log format cannot be empty")
	}
	return nil
}

// GetDurationForSessionType returns the configured duration for a session type
func (c *Config) GetDurationForSessionType(sessionType SessionType) time.Duration {
	switch sessionType {
	case SessionTypeWork:
		return c.WorkDuration
	case SessionTypeShortBreak:
		return c.ShortBreakDuration
	case SessionTypeLongBreak:
		return c.LongBreakDuration
	default:
		return c.WorkDuration
	}
}

// Clone creates a deep copy of the configuration
func (c *Config) Clone() *Config {
	clone := *c
	return &clone
}

// Merge merges another configuration into this one, overriding existing values
func (c *Config) Merge(other *Config) {
	if other.WorkDuration > 0 {
		c.WorkDuration = other.WorkDuration
	}
	if other.ShortBreakDuration > 0 {
		c.ShortBreakDuration = other.ShortBreakDuration
	}
	if other.LongBreakDuration > 0 {
		c.LongBreakDuration = other.LongBreakDuration
	}
	if other.CycleLength > 0 {
		c.CycleLength = other.CycleLength
	}
	if other.DatabasePath != "" {
		c.DatabasePath = other.DatabasePath
	}
	if other.LogLevel != "" {
		c.LogLevel = other.LogLevel
	}
	if other.LogFormat != "" {
		c.LogFormat = other.LogFormat
	}
	if other.Theme != "" {
		c.Theme = other.Theme
	}
	if other.ColorScheme != "" {
		c.ColorScheme = other.ColorScheme
	}

	// Boolean values are always merged since we can't distinguish between false and unset
	c.ShowProgressBar = other.ShowProgressBar
	c.ShowTimeRemaining = other.ShowTimeRemaining
	c.EnableNotifications = other.EnableNotifications
	c.EnableSound = other.EnableSound
	c.AutoStart = other.AutoStart
	c.EnableVerboseMode = other.EnableVerboseMode
}