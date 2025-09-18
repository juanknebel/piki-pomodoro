package application

import (
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// ConfigRepository interface for configuration persistence
type ConfigRepository interface {
	Load() (*domain.Config, error)
	Save(config *domain.Config) error
	LoadFromJSON(jsonStr string) (*domain.Config, error)
	GetConfigPath() string
	Exists() bool
	Backup() error
	Reset() error
}

// ConfigManager manages application configuration
type ConfigManager struct {
	repo          ConfigRepository
	currentConfig *domain.Config
	appState      *domain.AppStateManager
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(repo ConfigRepository, appState *domain.AppStateManager) *ConfigManager {
	return &ConfigManager{
		repo:     repo,
		appState: appState,
	}
}

// LoadConfig loads configuration from persistence
func (cm *ConfigManager) LoadConfig() (*domain.Config, error) {
	config, err := cm.repo.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	cm.currentConfig = config
	return config, nil
}

// SaveConfig saves configuration to persistence
func (cm *ConfigManager) SaveConfig(config *domain.Config) error {
	if err := cm.repo.Save(config); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	cm.currentConfig = config
	return nil
}

// GetCurrentConfig returns the current configuration
func (cm *ConfigManager) GetCurrentConfig() *domain.Config {
	if cm.currentConfig == nil {
		// Try to load default config
		config, err := cm.LoadConfig()
		if err != nil {
			// Fallback to default
			return domain.NewDefaultConfig()
		}
		return config
	}
	return cm.currentConfig.Clone()
}

// UpdateConfig updates specific configuration values
func (cm *ConfigManager) UpdateConfig(updates map[string]interface{}) error {
	config := cm.GetCurrentConfig()

	for key, value := range updates {
		if err := cm.updateConfigField(config, key, value); err != nil {
			return fmt.Errorf("failed to update config field %s: %w", key, err)
		}
	}

	return cm.SaveConfig(config)
}

// updateConfigField updates a specific configuration field
func (cm *ConfigManager) updateConfigField(config *domain.Config, key string, value interface{}) error {
	switch key {
	case "work_duration":
		if d, ok := value.(time.Duration); ok {
			config.WorkDuration = d
		} else if s, ok := value.(string); ok {
			d, err := time.ParseDuration(s)
			if err != nil {
				return fmt.Errorf("invalid duration format: %s", s)
			}
			config.WorkDuration = d
		} else {
			return fmt.Errorf("invalid type for work_duration")
		}
	case "short_break_duration":
		if d, ok := value.(time.Duration); ok {
			config.ShortBreakDuration = d
		} else if s, ok := value.(string); ok {
			d, err := time.ParseDuration(s)
			if err != nil {
				return fmt.Errorf("invalid duration format: %s", s)
			}
			config.ShortBreakDuration = d
		} else {
			return fmt.Errorf("invalid type for short_break_duration")
		}
	case "long_break_duration":
		if d, ok := value.(time.Duration); ok {
			config.LongBreakDuration = d
		} else if s, ok := value.(string); ok {
			d, err := time.ParseDuration(s)
			if err != nil {
				return fmt.Errorf("invalid duration format: %s", s)
			}
			config.LongBreakDuration = d
		} else {
			return fmt.Errorf("invalid type for long_break_duration")
		}
	case "cycle_length":
		if i, ok := value.(int); ok {
			config.CycleLength = i
		} else {
			return fmt.Errorf("invalid type for cycle_length")
		}
	case "show_progress_bar":
		if b, ok := value.(bool); ok {
			config.ShowProgressBar = b
		} else {
			return fmt.Errorf("invalid type for show_progress_bar")
		}
	case "show_time_remaining":
		if b, ok := value.(bool); ok {
			config.ShowTimeRemaining = b
		} else {
			return fmt.Errorf("invalid type for show_time_remaining")
		}
	case "enable_notifications":
		if b, ok := value.(bool); ok {
			config.EnableNotifications = b
		} else {
			return fmt.Errorf("invalid type for enable_notifications")
		}
	case "enable_sound":
		if b, ok := value.(bool); ok {
			config.EnableSound = b
		} else {
			return fmt.Errorf("invalid type for enable_sound")
		}
	case "auto_start":
		if b, ok := value.(bool); ok {
			config.AutoStart = b
		} else {
			return fmt.Errorf("invalid type for auto_start")
		}
	case "database_path":
		if s, ok := value.(string); ok {
			config.DatabasePath = s
		} else {
			return fmt.Errorf("invalid type for database_path")
		}
	case "log_level":
		if s, ok := value.(string); ok {
			config.LogLevel = s
		} else {
			return fmt.Errorf("invalid type for log_level")
		}
	case "log_format":
		if s, ok := value.(string); ok {
			config.LogFormat = s
		} else {
			return fmt.Errorf("invalid type for log_format")
		}
	case "enable_verbose_mode":
		if b, ok := value.(bool); ok {
			config.EnableVerboseMode = b
		} else {
			return fmt.Errorf("invalid type for enable_verbose_mode")
		}
	case "theme":
		if s, ok := value.(string); ok {
			config.Theme = s
		} else {
			return fmt.Errorf("invalid type for theme")
		}
	case "color_scheme":
		if s, ok := value.(string); ok {
			config.ColorScheme = s
		} else {
			return fmt.Errorf("invalid type for color_scheme")
		}
	default:
		return fmt.Errorf("unknown configuration field: %s", key)
	}

	return nil
}

// ResetConfig resets configuration to defaults
func (cm *ConfigManager) ResetConfig() error {
	if err := cm.repo.Reset(); err != nil {
		return fmt.Errorf("failed to reset configuration: %w", err)
	}

	cm.currentConfig = domain.NewDefaultConfig()
	return nil
}

// BackupConfig creates a backup of current configuration
func (cm *ConfigManager) BackupConfig() error {
	return cm.repo.Backup()
}

// GetConfigPath returns the path to the configuration file
func (cm *ConfigManager) GetConfigPath() string {
	return cm.repo.GetConfigPath()
}

// ConfigExists checks if configuration file exists
func (cm *ConfigManager) ConfigExists() bool {
	return cm.repo.Exists()
}

// GetDurationForSessionType returns configured duration for session type
func (cm *ConfigManager) GetDurationForSessionType(sessionType domain.SessionType) time.Duration {
	config := cm.GetCurrentConfig()
	return config.GetDurationForSessionType(sessionType)
}

// IsNotificationsEnabled returns whether notifications are enabled
func (cm *ConfigManager) IsNotificationsEnabled() bool {
	config := cm.GetCurrentConfig()
	return config.EnableNotifications
}

// IsSoundEnabled returns whether sound is enabled
func (cm *ConfigManager) IsSoundEnabled() bool {
	config := cm.GetCurrentConfig()
	return config.EnableSound
}

// IsProgressBarEnabled returns whether progress bar should be shown
func (cm *ConfigManager) IsProgressBarEnabled() bool {
	config := cm.GetCurrentConfig()
	return config.ShowProgressBar
}

// IsTimeRemainingEnabled returns whether time remaining should be shown
func (cm *ConfigManager) IsTimeRemainingEnabled() bool {
	config := cm.GetCurrentConfig()
	return config.ShowTimeRemaining
}