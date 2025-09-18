package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
	"piki-pomodoro/internal/domain"
)

// ConfigRepository handles configuration persistence
type ConfigRepository struct {
	fileManager *FileManager
	configPath  string
}

// NewConfigRepository creates a new configuration repository
func NewConfigRepository(fileManager *FileManager) *ConfigRepository {
	configPath := filepath.Join(fileManager.GetConfigDir(), "config.yaml")
	return &ConfigRepository{
		fileManager: fileManager,
		configPath:  configPath,
	}
}

// Load loads configuration from file
func (r *ConfigRepository) Load() (*domain.Config, error) {
	// Start with default configuration
	config := domain.NewDefaultConfig()

	// Check if config file exists
	if _, err := os.Stat(r.configPath); os.IsNotExist(err) {
		// No config file exists, return default config
		return config, nil
	}

	// Read config file
	data, err := os.ReadFile(r.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var fileConfig domain.Config
	if err := yaml.Unmarshal(data, &fileConfig); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Merge file config with defaults
	config.Merge(&fileConfig)

	// Validate merged configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// Save saves configuration to file
func (r *ConfigRepository) Save(config *domain.Config) error {
	// Validate configuration before saving
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Ensure config directory exists
	configDir := filepath.Dir(r.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal to YAML
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to file
	if err := os.WriteFile(r.configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// LoadFromJSON loads configuration from JSON string (for CLI overrides)
func (r *ConfigRepository) LoadFromJSON(jsonStr string) (*domain.Config, error) {
	var config domain.Config
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, fmt.Errorf("failed to parse JSON config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid JSON configuration: %w", err)
	}

	return &config, nil
}

// GetConfigPath returns the path to the configuration file
func (r *ConfigRepository) GetConfigPath() string {
	return r.configPath
}

// Exists checks if the configuration file exists
func (r *ConfigRepository) Exists() bool {
	_, err := os.Stat(r.configPath)
	return !os.IsNotExist(err)
}

// Backup creates a backup of the current configuration file
func (r *ConfigRepository) Backup() error {
	if !r.Exists() {
		return fmt.Errorf("no configuration file to backup")
	}

	backupPath := r.configPath + ".backup"
	data, err := os.ReadFile(r.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config for backup: %w", err)
	}

	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write backup file: %w", err)
	}

	return nil
}

// Reset removes the configuration file, forcing defaults on next load
func (r *ConfigRepository) Reset() error {
	if !r.Exists() {
		return nil // Nothing to reset
	}

	if err := os.Remove(r.configPath); err != nil {
		return fmt.Errorf("failed to remove config file: %w", err)
	}

	return nil
}