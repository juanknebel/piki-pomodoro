package infrastructure

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// XDGDirs represents XDG Base Directory Specification paths
type XDGDirs struct {
	DataHome   string
	ConfigHome string
	StateHome  string
	CacheHome  string
}

// GetXDGDirs returns the XDG directory paths for the application
func GetXDGDirs() (*XDGDirs, error) {
	appName := "piki-pomodoro"
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	dirs := &XDGDirs{}

	// XDG_DATA_HOME: ~/.local/share/piki-pomodoro
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		dirs.DataHome = filepath.Join(dataHome, appName)
	} else {
		dirs.DataHome = filepath.Join(homeDir, ".local", "share", appName)
	}

	// XDG_CONFIG_HOME: ~/.config/piki-pomodoro
	if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
		dirs.ConfigHome = filepath.Join(configHome, appName)
	} else {
		dirs.ConfigHome = filepath.Join(homeDir, ".config", appName)
	}

	// XDG_STATE_HOME: ~/.local/state/piki-pomodoro
	if stateHome := os.Getenv("XDG_STATE_HOME"); stateHome != "" {
		dirs.StateHome = filepath.Join(stateHome, appName)
	} else {
		dirs.StateHome = filepath.Join(homeDir, ".local", "state", appName)
	}

	// XDG_CACHE_HOME: ~/.cache/piki-pomodoro
	if cacheHome := os.Getenv("XDG_CACHE_HOME"); cacheHome != "" {
		dirs.CacheHome = filepath.Join(cacheHome, appName)
	} else {
		dirs.CacheHome = filepath.Join(homeDir, ".cache", appName)
	}

	return dirs, nil
}

// CreateAllDirs creates all XDG directories
func (xdg *XDGDirs) CreateAllDirs() error {
	dirs := []string{
		xdg.DataHome,
		xdg.ConfigHome,
		xdg.StateHome,
		xdg.CacheHome,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// GetDatabasePath returns the path to the database file
func (xdg *XDGDirs) GetDatabasePath() string {
	return filepath.Join(xdg.DataHome, "piki-pomodoro.db")
}

// GetPIDFilePath returns the path to the PID file
func (xdg *XDGDirs) GetPIDFilePath() string {
	return filepath.Join(xdg.StateHome, "piki-pomodoro.pid")
}

// GetLockFilePath returns the path to the lock file
func (xdg *XDGDirs) GetLockFilePath() string {
	return filepath.Join(xdg.StateHome, "piki-pomodoro.lock")
}

// GetLogFilePath returns the path to the log file
func (xdg *XDGDirs) GetLogFilePath() string {
	return filepath.Join(xdg.StateHome, "piki-pomodoro.log")
}

// GetConfigFilePath returns the path to the config file
func (xdg *XDGDirs) GetConfigFilePath() string {
	return filepath.Join(xdg.ConfigHome, "config.json")
}

// GetBackupDirPath returns the path to the backup directory
func (xdg *XDGDirs) GetBackupDirPath() string {
	return filepath.Join(xdg.DataHome, "backups")
}

// FileManager manages file operations for the application
type FileManager struct {
	xdgDirs *XDGDirs
}

// NewFileManager creates a new file manager
func NewFileManager() (*FileManager, error) {
	xdgDirs, err := GetXDGDirs()
	if err != nil {
		return nil, err
	}

	return &FileManager{
		xdgDirs: xdgDirs,
	}, nil
}

// Initialize creates all necessary directories
func (fm *FileManager) Initialize() error {
	return fm.xdgDirs.CreateAllDirs()
}

// GetXDGDirs returns the XDG directories
func (fm *FileManager) GetXDGDirs() *XDGDirs {
	return fm.xdgDirs
}

// GetDatabasePath returns the database file path
func (fm *FileManager) GetDatabasePath() string {
	return fm.xdgDirs.GetDatabasePath()
}

// GetPIDFilePath returns the PID file path
func (fm *FileManager) GetPIDFilePath() string {
	return fm.xdgDirs.GetPIDFilePath()
}

// GetLockFilePath returns the lock file path
func (fm *FileManager) GetLockFilePath() string {
	return fm.xdgDirs.GetLockFilePath()
}

// GetLogFilePath returns the log file path
func (fm *FileManager) GetLogFilePath() string {
	return fm.xdgDirs.GetLogFilePath()
}

// GetConfigDir returns the config directory path
func (fm *FileManager) GetConfigDir() string {
	return fm.xdgDirs.ConfigHome
}

// LockFile manages file-based process locking
type LockFile struct {
	filePath string
	file     *os.File
}

// NewLockFile creates a new lock file manager
func NewLockFile(filePath string) *LockFile {
	return &LockFile{
		filePath: filePath,
	}
}

// Lock acquires the lock
func (lf *LockFile) Lock() error {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(lf.filePath), 0755); err != nil {
		return fmt.Errorf("failed to create lock file directory: %w", err)
	}

	// Try to create the lock file exclusively
	file, err := os.OpenFile(lf.filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("lock file already exists: %s", lf.filePath)
		}
		return fmt.Errorf("failed to create lock file: %w", err)
	}

	// Write current PID to lock file
	pid := os.Getpid()
	if _, err := fmt.Fprintf(file, "%d\n", pid); err != nil {
		file.Close()
		os.Remove(lf.filePath)
		return fmt.Errorf("failed to write PID to lock file: %w", err)
	}

	lf.file = file
	return nil
}

// Unlock releases the lock
func (lf *LockFile) Unlock() error {
	if lf.file != nil {
		lf.file.Close()
		lf.file = nil
	}

	if err := os.Remove(lf.filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove lock file: %w", err)
	}

	return nil
}

// IsLocked checks if the lock file exists
func (lf *LockFile) IsLocked() bool {
	_, err := os.Stat(lf.filePath)
	return err == nil
}

// GetLockPID returns the PID from the lock file
func (lf *LockFile) GetLockPID() (int, error) {
	data, err := os.ReadFile(lf.filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to read lock file: %w", err)
	}

	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		return 0, fmt.Errorf("failed to parse PID from lock file: %w", err)
	}

	return pid, nil
}

// PIDFile manages PID file operations
type PIDFile struct {
	filePath string
}

// NewPIDFile creates a new PID file manager
func NewPIDFile(filePath string) *PIDFile {
	return &PIDFile{
		filePath: filePath,
	}
}

// Write writes the current process PID to the file
func (pf *PIDFile) Write() error {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(pf.filePath), 0755); err != nil {
		return fmt.Errorf("failed to create PID file directory: %w", err)
	}

	pid := os.Getpid()
	content := fmt.Sprintf("%d\n", pid)

	if err := os.WriteFile(pf.filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	return nil
}

// Read reads the PID from the file
func (pf *PIDFile) Read() (int, error) {
	data, err := os.ReadFile(pf.filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to read PID file: %w", err)
	}

	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		return 0, fmt.Errorf("failed to parse PID: %w", err)
	}

	return pid, nil
}

// Remove removes the PID file
func (pf *PIDFile) Remove() error {
	if err := os.Remove(pf.filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove PID file: %w", err)
	}
	return nil
}

// Exists checks if the PID file exists
func (pf *PIDFile) Exists() bool {
	_, err := os.Stat(pf.filePath)
	return err == nil
}

// FilePermissions manages file and directory permissions
type FilePermissions struct{}

// NewFilePermissions creates a new file permissions manager
func NewFilePermissions() *FilePermissions {
	return &FilePermissions{}
}

// SetSecurePermissions sets secure permissions for sensitive files
func (fp *FilePermissions) SetSecurePermissions(filePath string) error {
	// Set file permissions to read/write for owner only
	if err := os.Chmod(filePath, 0600); err != nil {
		return fmt.Errorf("failed to set secure permissions for %s: %w", filePath, err)
	}
	return nil
}

// SetDirPermissions sets appropriate permissions for directories
func (fp *FilePermissions) SetDirPermissions(dirPath string) error {
	// Set directory permissions to read/write/execute for owner, read/execute for group and others
	if err := os.Chmod(dirPath, 0755); err != nil {
		return fmt.Errorf("failed to set directory permissions for %s: %w", dirPath, err)
	}
	return nil
}

// BackupManager manages backup operations
type BackupManager struct {
	backupDir string
	fm        *FileManager
}

// NewBackupManager creates a new backup manager
func NewBackupManager(fm *FileManager) *BackupManager {
	return &BackupManager{
		backupDir: fm.GetXDGDirs().GetBackupDirPath(),
		fm:        fm,
	}
}

// Initialize creates the backup directory
func (bm *BackupManager) Initialize() error {
	return os.MkdirAll(bm.backupDir, 0755)
}

// BackupDatabase creates a backup of the database
func (bm *BackupManager) BackupDatabase() (string, error) {
	if err := bm.Initialize(); err != nil {
		return "", err
	}

	dbPath := bm.fm.GetDatabasePath()

	// Check if database exists
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return "", fmt.Errorf("database file does not exist: %s", dbPath)
	}

	// Create backup filename with timestamp
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	backupName := fmt.Sprintf("piki-pomodoro-backup-%s.db", timestamp)
	backupPath := filepath.Join(bm.backupDir, backupName)

	// Copy database file
	if err := copyFile(dbPath, backupPath); err != nil {
		return "", fmt.Errorf("failed to backup database: %w", err)
	}

	return backupPath, nil
}

// RestoreDatabase restores the database from a backup
func (bm *BackupManager) RestoreDatabase(backupPath string) error {
	dbPath := bm.fm.GetDatabasePath()

	// Check if backup exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file does not exist: %s", backupPath)
	}

	// Copy backup to database location
	if err := copyFile(backupPath, dbPath); err != nil {
		return fmt.Errorf("failed to restore database: %w", err)
	}

	return nil
}

// ListBackups returns a list of available backups
func (bm *BackupManager) ListBackups() ([]string, error) {
	files, err := os.ReadDir(bm.backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read backup directory: %w", err)
	}

	var backups []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".db" {
			backups = append(backups, filepath.Join(bm.backupDir, file.Name()))
		}
	}

	return backups, nil
}

// CleanupOldBackups removes backups older than the specified number of days
func (bm *BackupManager) CleanupOldBackups(maxAgeDays int) error {
	files, err := os.ReadDir(bm.backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read backup directory: %w", err)
	}

	cutoffTime := time.Now().AddDate(0, 0, -maxAgeDays)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filePath := filepath.Join(bm.backupDir, file.Name())
		info, err := file.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoffTime) {
			if err := os.Remove(filePath); err != nil {
				return fmt.Errorf("failed to remove old backup %s: %w", filePath, err)
			}
		}
	}

	return nil
}

// Utility functions

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// Copy file contents
	buffer := make([]byte, 64*1024) // 64KB buffer
	for {
		n, err := sourceFile.Read(buffer)
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 {
			break
		}

		if _, err := destFile.Write(buffer[:n]); err != nil {
			return err
		}
	}

	// Copy file permissions
	sourceInfo, err := sourceFile.Stat()
	if err != nil {
		return err
	}

	return os.Chmod(dst, sourceInfo.Mode())
}

// GetSystemInfo returns information about the system
func GetSystemInfo() map[string]string {
	return map[string]string{
		"os":           runtime.GOOS,
		"arch":         runtime.GOARCH,
		"go_version":   runtime.Version(),
		"num_cpu":      fmt.Sprintf("%d", runtime.NumCPU()),
		"num_goroutine": fmt.Sprintf("%d", runtime.NumGoroutine()),
	}
}

// IsDirectoryWritable checks if a directory is writable
func IsDirectoryWritable(dirPath string) bool {
	testFile := filepath.Join(dirPath, ".write_test")

	// Try to create a test file
	file, err := os.Create(testFile)
	if err != nil {
		return false
	}
	file.Close()

	// Remove the test file
	os.Remove(testFile)
	return true
}

// GetDiskSpace returns available disk space for a path
func GetDiskSpace(path string) (uint64, error) {
	// This is a simplified version - real implementation would use syscalls
	// to get actual disk space information
	return 0, fmt.Errorf("disk space checking not implemented for %s", runtime.GOOS)
}